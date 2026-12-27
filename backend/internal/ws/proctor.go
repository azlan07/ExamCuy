package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"exam-backend/internal/handler"

	"github.com/labstack/echo/v4"
)

const remainingSQL = `GREATEST(0, EXTRACT(EPOCH FROM ` + handler.DeadlineSQL + ` - NOW()))::int`

// sendTime tells a student how long is left. The exam page counts down on its own, so it must
// hear about every change, and again after a lost connection.
func (h *Hub) sendTime(ctx context.Context, examID, userID string, added int) {
	var remaining *int
	err := h.db.QueryRow(ctx, `SELECT `+remainingSQL+` FROM exam_participants p JOIN exams e ON e.id = p.exam_id
		WHERE p.exam_id::text = $1 AND p.user_id::text = $2 AND p.status = 'started'`, examID, userID).Scan(&remaining)
	if err != nil || remaining == nil {
		return
	}
	payload, _ := json.Marshal(map[string]any{"exam_id": examID, "remaining_sec": *remaining, "added_minutes": added})
	h.deliver(Message{Type: "time_sync", Payload: payload}, func(c *Client) bool { return c.userID == userID && c.examID == examID })
}

// POST /api/v1/exams/:id/extra-time adds minutes for some students, or for everyone who has not
// submitted when user_ids is empty.
func (h *Hub) ExtraTime(c echo.Context) error {
	var req struct {
		Minutes int      `json:"minutes"`
		UserIDs []string `json:"user_ids"`
	}
	if err := c.Bind(&req); err != nil || req.Minutes < 1 || req.Minutes > 180 {
		return echo.NewHTTPError(http.StatusBadRequest, "tambahan waktu harus 1 sampai 180 menit")
	}
	ctx, examID := c.Request().Context(), c.Param("id")
	fail := func(err error) error { return echo.NewHTTPError(http.StatusInternalServerError, err.Error()) }

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `UPDATE exam_participants SET extra_minutes = extra_minutes + $2
		WHERE exam_id::text = $1 AND status IN ('registered', 'started') AND (cardinality($3::text[]) = 0 OR user_id::text = ANY($3))
		RETURNING user_id::text`, examID, req.Minutes, append([]string{}, req.UserIDs...))
	if err != nil {
		return fail(err)
	}
	users := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fail(err)
		}
		users = append(users, id)
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}
	if len(users) == 0 {
		return echo.NewHTTPError(http.StatusConflict, "tidak ada siswa yang masih bisa diberi tambahan waktu")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO audit_logs (exam_id, user_id, event_type, event_data)
		SELECT $1, u, 'extra_time', jsonb_build_object('message', 'Waktu ditambah ' || $3::int || ' menit oleh pengawas', 'by', $4::text)
		FROM unnest($2::uuid[]) AS u`, examID, users, req.Minutes, c.Get("user_id")); err != nil {
		return fail(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}
	for _, user := range users {
		h.sendTime(ctx, examID, user, req.Minutes)
	}
	return c.JSON(http.StatusOK, map[string]int{"updated": len(users)})
}

// POST /api/v1/exams/:id/announce shows a message on the screen of every student in the exam now.
func (h *Hub) Announce(c echo.Context) error {
	var req struct {
		Message string `json:"message"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	req.Message = strings.TrimSpace(req.Message)
	if req.Message == "" || utf8.RuneCountInString(req.Message) > 300 {
		return echo.NewHTTPError(http.StatusBadRequest, "pengumuman harus 1 sampai 300 karakter")
	}
	examID := c.Param("id")
	payload, _ := json.Marshal(map[string]string{"exam_id": examID, "message": req.Message, "time": time.Now().Format("15:04")})
	reached := map[string]bool{}
	h.deliver(Message{Type: "announcement", Payload: payload}, func(client *Client) bool {
		match := client.role == "student" && client.examID == examID
		if match {
			reached[client.userID] = true
		}
		return match
	})
	return c.JSON(http.StatusOK, map[string]int{"reached": len(reached)})
}

// sendProgress updates the proctor's list after a saved answer.
func (c *Client) sendProgress() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var answered int
	if err := c.hub.db.QueryRow(ctx, `SELECT COUNT(*) FROM student_answers sa WHERE sa.exam_id::text = $1 AND sa.user_id::text = $2 AND `+handler.AnsweredSQL,
		c.examID, c.userID).Scan(&answered); err != nil {
		log.Printf("progress: %v", err)
		return
	}
	payload, _ := json.Marshal(map[string]any{"user_id": c.userID, "exam_id": c.examID, "email": c.email, "answered": answered})
	c.hub.BroadcastExam(ctx, c.examID, Message{Type: "student_progress", Payload: payload})
}
