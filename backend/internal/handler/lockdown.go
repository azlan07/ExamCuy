package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// POST /api/v1/exams/:id/participants/:user_id/reopen
// Undoes a submission that should not have happened (e.g. a false cheating verdict):
// answers stay and the student gets back the time that was left, or "minutes" when that is more.
func (h *ExamHandler) Reopen(c echo.Context) error {
	ctx := c.Request().Context()
	id, userID := c.Param("id"), c.Param("user_id")
	fail := func(err error) error { return echo.NewHTTPError(http.StatusInternalServerError, err.Error()) }
	var req struct {
		Minutes int `json:"minutes"`
	}
	if err := c.Bind(&req); err != nil || req.Minutes < 0 || req.Minutes > 600 {
		return echo.NewHTTPError(http.StatusBadRequest, "waktu harus 0 sampai 600 menit")
	}

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `UPDATE exam_participants SET status = 'started', cheated = FALSE, cheat_count = 0,
		started_at = started_at + (NOW() - submitted_at), submitted_at = NULL
		WHERE exam_id::text = $1 AND user_id::text = $2 AND status IN ('submitted', 'graded') AND submitted_at IS NOT NULL`, id, userID)
	if err != nil {
		return fail(err)
	}
	if tag.RowsAffected() == 0 {
		return echo.NewHTTPError(http.StatusConflict, "siswa ini belum mengumpulkan ujian")
	}
	if req.Minutes > 0 {
		if _, err := tx.Exec(ctx, `UPDATE exam_participants p SET extra_minutes = p.extra_minutes +
			GREATEST(0, CEIL(EXTRACT(EPOCH FROM NOW() + make_interval(mins => $3) - `+DeadlineSQL+`) / 60)::int)
			FROM exams e WHERE e.id = p.exam_id AND p.exam_id::text = $1 AND p.user_id::text = $2`, id, userID, req.Minutes); err != nil {
			return fail(err)
		}
	}
	if _, err := tx.Exec(ctx, "DELETE FROM exam_results WHERE exam_id::text = $1 AND user_id::text = $2", id, userID); err != nil {
		return fail(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO audit_logs (exam_id, user_id, event_type, event_data)
		VALUES ($1, $2, 'reopened', jsonb_build_object('message', 'Ujian dibuka kembali oleh pengawas', 'by', $3::text))`, id, userID, c.Get("user_id")); err != nil {
		return fail(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Ujian dibuka kembali"})
}
