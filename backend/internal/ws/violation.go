package ws

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"exam-backend/internal/grading"

	"github.com/labstack/echo/v4"
)

const maxStrikes = 3

// Leaving the exam counts as a strike; everything else is only logged.
var violations = map[string]string{
	"tab_hidden":             "Siswa meninggalkan halaman ujian (ganti tab atau aplikasi)",
	"window_blur":            "Siswa memindahkan fokus dari jendela ujian",
	"fullscreen_exit":        "Siswa keluar dari layar penuh",
	"still_away":             "Siswa masih di luar halaman ujian lebih dari 20 detik",
	"clipboard_paste":        "Siswa mencoba menempelkan teks",
	"devtools_open":          "Siswa mencoba membuka developer tools",
	"screenshot":             "Siswa menekan tombol Print Screen",
	"multi_screen":           "Perangkat siswa memakai lebih dari satu layar",
	"fullscreen_unavailable": "Browser siswa menolak layar penuh; ujian dilanjutkan tanpa layar penuh",
}

var strikes = map[string]bool{"tab_hidden": true, "window_blur": true, "fullscreen_exit": true, "still_away": true}

// POST /api/v1/exams/:id/violation
// HTTP, not the socket: the client queues reports and retries, and id makes retries count once.
func (h *Hub) Violation(c echo.Context) error {
	var req struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}
	if err := c.Bind(&req); err != nil || violations[req.Type] == "" || req.ID == "" || len(req.ID) > 64 {
		return echo.NewHTTPError(http.StatusBadRequest, "data pelanggaran tidak valid")
	}
	ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
	defer cancel()
	examID, userID := c.Param("id"), c.Get("user_id").(string)
	fail := func(err error) error { return echo.NewHTTPError(http.StatusInternalServerError, err.Error()) }

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)

	var status, name string
	var count int
	var cheated, lockdown bool
	if err := tx.QueryRow(ctx, `SELECT p.status, u.name, p.cheat_count, p.cheated, e.lockdown
		FROM exam_participants p JOIN exams e ON e.id = p.exam_id JOIN users u ON u.id = p.user_id
		WHERE p.exam_id::text = $1 AND p.user_id::text = $2 FOR UPDATE OF p`, examID, userID).Scan(&status, &name, &count, &cheated, &lockdown); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "sesi ujian tidak ditemukan")
	}
	reply := func() error {
		return c.JSON(http.StatusOK, map[string]any{"count": count, "max": maxStrikes, "lockdown": lockdown, "strike": strikes[req.Type], "terminated": cheated})
	}
	if status != "started" {
		return reply()
	}

	message := violations[req.Type]
	tag, err := tx.Exec(ctx, `INSERT INTO audit_logs (exam_id, user_id, event_type, event_data, client_id)
		VALUES ($1, $2, $3, jsonb_build_object('message', $4::text), $5) ON CONFLICT DO NOTHING`, examID, userID, req.Type, message, req.ID)
	if err != nil {
		return fail(err)
	}
	if tag.RowsAffected() == 0 {
		return reply()
	}
	if strikes[req.Type] {
		count++
		cheated = lockdown && count >= maxStrikes
		if _, err := tx.Exec(ctx, "UPDATE exam_participants SET cheat_count = $3, cheated = $4 WHERE exam_id = $1 AND user_id = $2", examID, userID, count, cheated); err != nil {
			return fail(err)
		}
		if cheated {
			if _, err := grading.Finalize(ctx, tx, examID, userID); err != nil {
				return fail(err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO audit_logs (exam_id, user_id, event_type, event_data)
				VALUES ($1, $2, 'auto_terminated', jsonb_build_object('message', 'Ujian ditutup otomatis: ditandai curang'))`, examID, userID); err != nil {
				return fail(err)
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}

	payload, _ := json.Marshal(map[string]any{
		"user_id": userID, "exam_id": examID, "email": c.Get("email"), "name": name,
		"time": time.Now().Format("15:04:05"), "event": message, "type": "warning", "kind": req.Type,
		"count": count, "max": maxStrikes, "strike": strikes[req.Type], "terminated": cheated,
	})
	h.BroadcastExam(ctx, examID, Message{Type: "cheat_warning", Payload: payload})
	return reply()
}
