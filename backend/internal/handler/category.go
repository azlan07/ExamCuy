package handler

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type CategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CategoryResponse struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	QuestionCount int    `json:"question_count"`
	IsLocked      bool   `json:"is_locked"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

type CategoryHandler struct {
	db *pgxpool.Pool
}

func NewCategoryHandler(db *pgxpool.Pool) *CategoryHandler {
	return &CategoryHandler{db: db}
}

// GET /api/v1/question-categories
func (h *CategoryHandler) List(c echo.Context) error {
	ctx := c.Request().Context()
	rows, err := h.db.Query(ctx, `
		SELECT c.id, c.name, COALESCE(c.description, ''), c.created_at, c.updated_at,
			COALESCE(q_count.count, 0) AS question_count,
			COALESCE(q_locked.is_locked, false) AS is_locked
		FROM question_categories c
		LEFT JOIN (
			SELECT category_id, COUNT(*) AS count
			FROM question_bank
			WHERE is_active = TRUE
			GROUP BY category_id
		) q_count ON q_count.category_id = c.id
		LEFT JOIN (
			SELECT q.category_id, TRUE AS is_locked
			FROM exam_questions eq
			JOIN exams e ON e.id = eq.exam_id
			JOIN question_bank q ON q.id = eq.question_id
			WHERE e.status IN ('published', 'closed') AND q.is_active = TRUE
			GROUP BY q.category_id
		) q_locked ON q_locked.category_id = c.id
		WHERE $1 = '' OR c.created_by IS NULL OR c.created_by::text = $1
		ORDER BY c.name
	`, ownerFilter(c))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	resp := []CategoryResponse{}
	for rows.Next() {
		var cat CategoryResponse
		var cr, up interface{}
		err := rows.Scan(&cat.ID, &cat.Name, &cat.Description, &cr, &up, &cat.QuestionCount, &cat.IsLocked)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		resp = append(resp, cat)
	}

	return c.JSON(http.StatusOK, resp)
}

// POST /api/v1/question-categories
func (h *CategoryHandler) Create(c echo.Context) error {
	var req CategoryRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload request")
	}

	if req.Name = strings.TrimSpace(req.Name); req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "kategori nama wajib diisi")
	}

	ctx := c.Request().Context()
	var categoryID string
	err := h.db.QueryRow(ctx, `
		INSERT INTO question_categories (name, description, created_by)
		VALUES ($1, $2, $3)
		RETURNING id
	`, req.Name, req.Description, c.Get("user_id")).Scan(&categoryID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]any{
		"id":     categoryID,
		"status": "success",
	})
}

// PUT /api/v1/question-categories/:id
func (h *CategoryHandler) Update(c echo.Context) error {
	id := c.Param("id")
	var req CategoryRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload request")
	}

	if req.Name = strings.TrimSpace(req.Name); req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "kategori nama wajib diisi")
	}

	ctx := c.Request().Context()
	_, err := h.db.Exec(ctx, `
		UPDATE question_categories
		SET name = $1, description = $2, updated_at = NOW()
		WHERE id = $3
	`, req.Name, req.Description, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]any{
		"id":     id,
		"status": "success",
	})
}

// DELETE /api/v1/question-categories/:id
func (h *CategoryHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()

	// Check if category is locked
	var isLocked bool
	err := h.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM exam_questions eq
			JOIN exams e ON e.id = eq.exam_id
			JOIN question_bank q ON q.id = eq.question_id
			WHERE q.category_id = $1 AND e.status IN ('published', 'closed') AND q.is_active = TRUE
		)
	`, id).Scan(&isLocked)
	if err == nil && isLocked {
		return echo.NewHTTPError(http.StatusForbidden, "kategori ini tidak dapat dihapus karena berisikan soal aktif di ujian")
	}

	if owner := ownerFilter(c); owner != "" {
		var others bool
		if err := h.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM question_bank WHERE category_id::text = $1 AND is_active AND created_by::text <> $2)", id, owner).Scan(&others); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if others {
			return echo.NewHTTPError(http.StatusForbidden, "kategori ini berisi soal guru lain")
		}
	}

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	// Soft-delete all questions belonging to this category
	_, err = tx.Exec(ctx, "UPDATE question_bank SET is_active = FALSE, updated_at = NOW() WHERE category_id = $1", id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// Delete the category itself
	_, err = tx.Exec(ctx, "DELETE FROM question_categories WHERE id = $1", id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if err := tx.Commit(ctx); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]any{
		"id":     id,
		"status": "success",
	})
}
