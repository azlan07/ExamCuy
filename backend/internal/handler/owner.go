package handler

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// ownerFilter is the user id a teacher's lists are limited to; "" means no limit.
func ownerFilter(c echo.Context) string {
	if c.Get("role") == "teacher" {
		id, _ := c.Get("user_id").(string)
		return id
	}
	return ""
}

// CanManageExam reports whether this staff member may act on the exam.
func CanManageExam(ctx context.Context, db *pgxpool.Pool, role, userID, examID string) bool {
	if role == "admin" || role == "super_admin" {
		return true
	}
	var mine bool
	err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM exams WHERE id::text = $1 AND created_by::text = $2)", examID, userID).Scan(&mine)
	return role == "teacher" && err == nil && mine
}
