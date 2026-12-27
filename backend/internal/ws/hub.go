package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"time"

	"exam-backend/internal/grading"
	"exam-backend/internal/handler"
	"exam-backend/internal/model"

	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512 * 1024 // 512KB max WS message
)

// sameOrAllowedOrigin accepts non-browser clients, the page's own host and listed origins.
func sameOrAllowedOrigin(allowed []string) func(*http.Request) bool {
	return func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		if u, err := url.Parse(origin); err == nil && u.Host == r.Host {
			return true
		}
		return slices.Contains(allowed, origin)
	}
}

type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	userID string
	examID string
	device string
	name   string
	email  string
	role   string
}

type Hub struct {
	db       *pgxpool.Pool
	upgrader websocket.Upgrader
	mu       sync.RWMutex
	clients  map[*Client]bool
}

func NewHub(db *pgxpool.Pool, allowedOrigins []string) *Hub {
	return &Hub{
		db:       db,
		upgrader: websocket.Upgrader{ReadBufferSize: 1024, WriteBufferSize: 1024, CheckOrigin: sameOrAllowedOrigin(allowedOrigins)},
		clients:  make(map[*Client]bool),
	}
}

func isStaff(role string) bool {
	return role == "teacher" || role == "admin" || role == "super_admin"
}

// Run closes attempts whose deadline has passed. A lost connection alone never
// ends an exam: the student can come back until time is up.
func (h *Hub) Run() {
	log.Println("WebSocket hub started")
	for range time.Tick(15 * time.Second) {
		h.FinalizeExpired()
	}
}

func (h *Hub) FinalizeExpired() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	rows, err := h.db.Query(ctx, `SELECT p.exam_id, p.user_id FROM exam_participants p JOIN exams e ON e.id = p.exam_id
		WHERE p.status = 'started' AND NOW() > `+handler.DeadlineSQL+` + $1::interval`, grading.Grace)
	if err != nil {
		log.Printf("deadline monitor: %v", err)
		return
	}
	var due [][2]string
	for rows.Next() {
		var d [2]string
		if err := rows.Scan(&d[0], &d[1]); err == nil {
			due = append(due, d)
		}
	}
	rows.Close()

	for _, d := range due {
		if _, err := h.finalize(ctx, d[0], d[1]); err != nil {
			log.Printf("deadline monitor: exam=%s user=%s: %v", d[0], d[1], err)
		}
	}
}

func (h *Hub) finalize(ctx context.Context, examID, userID string) (bool, error) {
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	done, err := grading.Finalize(ctx, tx, examID, userID)
	if err != nil {
		return false, err
	}
	return done, tx.Commit(ctx)
}

func (h *Hub) HandleConnection(c echo.Context) error {
	conn, err := h.upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	userID := c.Get("user_id").(string)
	examID := c.QueryParam("exam_id")
	role := c.Get("role").(string)
	email := c.Get("email").(string)
	ip := c.RealIP()
	ua := c.Request().UserAgent()

	// Query student name from DB
	var name string
	err = h.db.QueryRow(c.Request().Context(), "SELECT name FROM users WHERE id = $1", userID).Scan(&name)
	if err != nil {
		name = email
	}

	client := &Client{
		hub:    h,
		conn:   conn,
		send:   make(chan []byte, 256),
		userID: userID,
		examID: examID,
		device: c.QueryParam("device"),
		name:   name,
		email:  email,
		role:   role,
	}

	var otherDevices []*Client
	h.mu.Lock()
	if role == "student" && examID != "" && client.device != "" {
		for other := range h.clients {
			if other.userID == userID && other.examID == examID && other.device != "" && other.device != client.device {
				otherDevices = append(otherDevices, other)
			}
		}
	}
	h.clients[client] = true
	h.mu.Unlock()
	if len(otherDevices) > 0 {
		go h.replaceDevices(client, otherDevices)
	}

	// If the client is a student, register/update their IP, UA, and Heartbeat, then broadcast to proctors
	if role == "student" && examID != "" {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			_, err = h.db.Exec(ctx, `
				UPDATE exam_participants 
				SET ip_address = $1, user_agent = $2, last_heartbeat_at = NOW()
				WHERE exam_id = $3 AND user_id = $4
			`, ip, ua, examID, userID)
			if err != nil {
				log.Printf("Failed to update participant status: %v", err)
			}

			payload, _ := json.Marshal(map[string]any{
				"user_id":   userID,
				"exam_id":   examID,
				"email":     email,
				"name":      name,
				"status":    "active",
				"time":      time.Now().Format("15:04:05"),
				"ipAddress": ip,
				"userAgent": ua,
			})
			h.BroadcastExam(ctx, examID, Message{Type: "student_status", Payload: payload})
			h.sendTime(ctx, examID, userID, 0)
		}()
	}

	go client.writePump()
	go client.readPump()

	return nil
}

// deliver sends to every matching client. Sends never block and happen under the
// read lock, while close() needs the write lock, so no send hits a closed channel.
func (h *Hub) deliver(msg Message, match func(*Client) bool) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	var dead []*Client
	h.mu.RLock()
	for client := range h.clients {
		if match(client) {
			select {
			case client.send <- data:
			default:
				dead = append(dead, client)
			}
		}
	}
	h.mu.RUnlock()
	for _, client := range dead {
		h.unregister(client)
	}
}

// BroadcastExam reaches admins and the teacher who owns the exam.
func (h *Hub) BroadcastExam(ctx context.Context, examID string, msg Message) {
	var owner string
	_ = h.db.QueryRow(ctx, "SELECT created_by::text FROM exams WHERE id::text = $1", examID).Scan(&owner)
	h.deliver(msg, func(c *Client) bool { return isStaff(c.role) && (c.role != "teacher" || c.userID == owner) })
}

func (h *Hub) SendToUser(userID string, msg Message) {
	h.deliver(msg, func(c *Client) bool { return c.userID == userID })
}

// replaceDevices keeps one device per attempt, so nobody can answer along from another room.
// The newest one wins: a student who moves to a working computer must not be locked out.
func (h *Hub) replaceDevices(client *Client, others []*Client) {
	for _, other := range others {
		h.reply(other, "session_replaced", map[string]string{"exam_id": client.examID})
		h.unregister(other)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	const message = "Akun siswa membuka ujian ini di perangkat lain; perangkat lama diputus"
	tag, err := h.db.Exec(ctx, `INSERT INTO audit_logs (exam_id, user_id, event_type, event_data)
		SELECT exam_id, user_id, 'multi_device', jsonb_build_object('message', $3::text) FROM exam_participants
		WHERE exam_id::text = $1 AND user_id::text = $2 AND status = 'started'`, client.examID, client.userID, message)
	if err != nil {
		log.Printf("multi_device: %v", err)
		return
	}
	if tag.RowsAffected() == 0 {
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"user_id": client.userID, "exam_id": client.examID, "email": client.email, "name": client.name,
		"time": time.Now().Format("15:04:05"), "event": message, "type": "warning", "kind": "multi_device",
	})
	h.BroadcastExam(ctx, client.examID, Message{Type: "cheat_warning", Payload: payload})
}

func (h *Hub) reply(c *Client, kind string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.deliver(Message{Type: kind, Payload: data}, func(other *Client) bool { return other == c })
}

func (h *Hub) unregister(client *Client) {
	h.mu.Lock()
	hasClient := h.clients[client]
	if hasClient {
		delete(h.clients, client)
		close(client.send)
	}
	reconnected := false
	for other := range h.clients {
		reconnected = reconnected || other.userID == client.userID && other.examID == client.examID
	}
	h.mu.Unlock()

	if hasClient && !reconnected && client.role == "student" && client.examID != "" {
		payload, _ := json.Marshal(map[string]any{
			"user_id": client.userID,
			"exam_id": client.examID,
			"email":   client.email,
			"name":    client.name,
			"status":  "idle",
			"time":    time.Now().Format("15:04:05"),
		})
		h.BroadcastExam(context.Background(), client.examID, Message{Type: "student_status", Payload: payload})
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "force_submit":
			c.forceSubmit(msg.Payload)
			continue
		case "ping":
			c.hub.reply(c, "pong", map[string]string{"status": "pong"})
			continue
		}

		if c.examID != "" && c.role == "student" {
			switch msg.Type {
			case "heartbeat":
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				_, _ = c.hub.db.Exec(ctx, "UPDATE exam_participants SET last_heartbeat_at = NOW() WHERE exam_id = $1 AND user_id = $2", c.examID, c.userID)
				cancel()

				payload, _ := json.Marshal(map[string]any{
					"user_id": c.userID,
					"exam_id": c.examID,
					"email":   c.email,
					"name":    c.name,
					"status":  "active",
					"time":    time.Now().Format("15:04:05"),
				})
				c.hub.BroadcastExam(context.Background(), c.examID, Message{Type: "student_status", Payload: payload})

			case "sync_answer":
				var payload struct {
					QuestionID       string `json:"q_id"`
					Answer           string `json:"answer"`
					Flagged          bool   `json:"flagged"`
					TimeSpentSeconds int    `json:"time_spent_seconds"`
				}
				if err := json.Unmarshal(msg.Payload, &payload); err != nil {
					continue
				}
				saved, err := c.saveAnswer(payload.QuestionID, model.DetailedStudentAnswer{
					Answer: payload.Answer, Flagged: payload.Flagged, TimeSpentSeconds: payload.TimeSpentSeconds,
				})
				if err != nil {
					log.Printf("[WS] sync_answer: exam=%s user=%s: %v", c.examID, c.userID, err)
				}
				// The client only shows "saved" after this acknowledgement.
				c.hub.reply(c, "answer_ack", map[string]any{"q_id": payload.QuestionID, "saved": saved})
				if saved {
					c.sendProgress()
				}
			}
		}
	}
}

// saveAnswer writes only while the attempt is running and inside its deadline.
func (c *Client) saveAnswer(questionID string, d model.DetailedStudentAnswer) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := c.hub.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var open bool
	err = tx.QueryRow(ctx, `SELECT p.status = 'started' AND NOW() <= `+handler.DeadlineSQL+` + $3::interval
		FROM exam_participants p JOIN exams e ON e.id = p.exam_id
		WHERE p.exam_id = $1 AND p.user_id = $2 FOR UPDATE OF p`, c.examID, c.userID, grading.Grace).Scan(&open)
	if err != nil || !open {
		return false, err
	}
	if err := handler.SaveAnswer(ctx, tx, c.examID, c.userID, questionID, d); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

func (c *Client) forceSubmit(raw json.RawMessage) {
	if !isStaff(c.role) {
		log.Printf("[WS] Unauthorized force_submit attempt from user %s (role=%s)", c.userID, c.role)
		return
	}
	var payload struct {
		TargetUserID string `json:"target_user_id"`
		ExamID       string `json:"exam_id"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil || payload.TargetUserID == "" || payload.ExamID == "" {
		c.hub.reply(c, "force_submit_ack", map[string]any{"ok": false, "message": "data tidak lengkap"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if !handler.CanManageExam(ctx, c.hub.db, c.role, c.userID, payload.ExamID) {
		c.hub.reply(c, "force_submit_ack", map[string]any{"ok": false, "message": "bukan ujian Anda"})
		return
	}
	done, err := c.hub.finalize(ctx, payload.ExamID, payload.TargetUserID)
	if err != nil {
		log.Printf("[WS] force_submit: %v", err)
	}
	if !done {
		c.hub.reply(c, "force_submit_ack", map[string]any{"ok": false, "target_user_id": payload.TargetUserID, "exam_id": payload.ExamID, "message": "siswa tidak sedang mengerjakan ujian ini"})
		return
	}
	logData, _ := json.Marshal(map[string]string{
		"message":    "Pengawas memaksa pengumpulan ujian siswa",
		"by_proctor": c.userID,
	})
	if _, err := c.hub.db.Exec(ctx, "INSERT INTO audit_logs (exam_id, user_id, event_type, event_data) VALUES ($1, $2, 'force_submit', $3)", payload.ExamID, payload.TargetUserID, string(logData)); err != nil {
		log.Printf("[WS] force_submit: audit log: %v", err)
	}
	fs, _ := json.Marshal(map[string]string{"reason": "Pengawas telah mengumpulkan ujian Anda.", "exam_id": payload.ExamID})
	c.hub.SendToUser(payload.TargetUserID, Message{Type: "force_submit", Payload: fs})
	ack, _ := json.Marshal(map[string]any{"ok": true, "target_user_id": payload.TargetUserID, "exam_id": payload.ExamID, "message": "Ujian siswa berhasil dikumpulkan"})
	c.hub.BroadcastExam(ctx, payload.ExamID, Message{Type: "force_submit_ack", Payload: ack})
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			_, _ = w.Write(message)

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
