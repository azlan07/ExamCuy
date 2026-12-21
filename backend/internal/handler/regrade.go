package handler

import (
	"net/http"

	"exam-backend/internal/grading"

	"github.com/labstack/echo/v4"
)

// POST /api/v1/exams/:id/regrade recomputes every submitted attempt. Teacher scores are kept.
func (h *ExamHandler) Regrade(c echo.Context) error {
	ctx := c.Request().Context()
	id := c.Param("id")
	fail := func(err error) error { return echo.NewHTTPError(http.StatusInternalServerError, err.Error()) }

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, "SELECT user_id::text FROM exam_participants WHERE exam_id::text = $1 AND status IN ('submitted', 'graded') FOR UPDATE", id)
	if err != nil {
		return fail(err)
	}
	var users []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			rows.Close()
			return fail(err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}
	for _, u := range users {
		if _, err := grading.Grade(ctx, tx, id, u); err != nil {
			return fail(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}
	return c.JSON(http.StatusOK, map[string]int{"regraded": len(users)})
}
