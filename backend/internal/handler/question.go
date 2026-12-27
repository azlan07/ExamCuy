package handler

import (
	"context"
	"net/http"
	"strings"

	"exam-backend/internal/sanitize"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type QuestionOptionRequest struct {
	Label     string `json:"label"`
	Text      string `json:"text"`
	IsCorrect bool   `json:"isCorrect"`
}

type QuestionPairRequest struct {
	LeftText  string `json:"leftText"`
	RightText string `json:"rightText"`
}

type CreateQuestionRequest struct {
	ID          string                  `json:"id"`
	Type        string                  `json:"type"`
	Content     string                  `json:"content"`
	Points      int                     `json:"points"`
	Explanation string                  `json:"explanation"`
	Tags        []string                `json:"tags"`
	CategoryID  *string                 `json:"category_id"`
	Options     []QuestionOptionRequest `json:"options"`
	Pairs       []QuestionPairRequest   `json:"pairs"`
}

type QuestionHandler struct {
	db *pgxpool.Pool
}

func NewQuestionHandler(db *pgxpool.Pool) *QuestionHandler {
	return &QuestionHandler{db: db}
}

// Helper: check if string is a valid UUID
func isValidUUID(uuid string) bool {
	return len(uuid) == 36
}

// Helper: check if question is locked because of exam publish status
func (h *QuestionHandler) isQuestionLocked(ctx context.Context, id string) (bool, error) {
	if !isValidUUID(id) {
		return false, nil
	}
	var isLocked bool
	err := h.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM exam_questions eq
			JOIN exams e ON e.id = eq.exam_id
			WHERE eq.question_id = $1 AND e.status IN ('published', 'closed')
		)
	`, id).Scan(&isLocked)
	return isLocked, err
}

// POST /api/v1/questions
func (h *QuestionHandler) Create(c echo.Context) error {
	var req CreateQuestionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload request")
	}

	return h.save(c, req)
}

var questionTypes = map[string]bool{"multiple_choice": true, "multiple_response": true, "true_false": true, "essay": true, "matching": true, "short_answer": true}

func validateQuestion(req *CreateQuestionRequest) error {
	bad := func(msg string) error { return echo.NewHTTPError(http.StatusBadRequest, msg) }
	if req.Type == "multiple-choice" {
		req.Type = "multiple_choice"
	}
	if !questionTypes[req.Type] {
		return bad("tipe soal tidak dikenal")
	}
	if strings.TrimSpace(req.Content) == "" {
		return bad("isi soal wajib diisi")
	}
	if req.Points < 1 || req.Points > 1000 {
		return bad("bobot soal harus 1 sampai 1000")
	}
	filled, correct := 0, 0
	for _, o := range req.Options {
		if strings.TrimSpace(o.Text) != "" {
			filled++
			if o.IsCorrect {
				correct++
			}
		}
	}
	pairs := 0
	for _, pr := range req.Pairs {
		if strings.TrimSpace(pr.LeftText) != "" && strings.TrimSpace(pr.RightText) != "" {
			pairs++
		}
	}
	switch {
	case req.Type == "multiple_choice" && (filled < 2 || correct != 1):
		return bad("pilihan ganda butuh minimal 2 opsi dan tepat 1 kunci")
	case req.Type == "multiple_response" && (filled < 2 || correct < 1):
		return bad("pilihan ganda kompleks butuh minimal 2 opsi dan minimal 1 kunci")
	case req.Type == "true_false" && filled < 1:
		return bad("soal benar salah butuh minimal 1 pernyataan")
	case req.Type == "short_answer" && correct < 1:
		return bad("isian singkat butuh kunci jawaban")
	case req.Type == "matching" && pairs < 2:
		return bad("soal menjodohkan butuh minimal 2 pasangan")
	}
	return nil
}

func (h *QuestionHandler) save(c echo.Context, req CreateQuestionRequest) error {
	if err := validateQuestion(&req); err != nil {
		return err
	}
	ctx := c.Request().Context()

	// If the question ID already exists, make sure it is not locked before upserting
	if owner := ownerFilter(c); owner != "" {
		var foreign bool
		if err := h.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM question_bank WHERE id::text = $1 AND created_by::text <> $3)
			OR EXISTS(SELECT 1 FROM question_categories WHERE id::text = $2 AND created_by::text <> $3)`, req.ID, req.CategoryID, owner).Scan(&foreign); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if foreign {
			return echo.NewHTTPError(http.StatusNotFound, "data tidak ditemukan")
		}
	}
	if isValidUUID(req.ID) {
		locked, err := h.isQuestionLocked(ctx, req.ID)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if locked {
			return echo.NewHTTPError(http.StatusForbidden, "soal ini terkunci karena sedang aktif di ujian")
		}
	}

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	userID, _ := c.Get("user_id").(string)
	sanitizedContent := sanitize.HTML(req.Content)

	// Safe category ID mapping: treat empty string or invalid UUID as nil/NULL
	var catID *string
	if req.CategoryID != nil && *req.CategoryID != "" && isValidUUID(*req.CategoryID) {
		catID = req.CategoryID
	}

	// Insert question into question_bank table
	var questionID string
	if isValidUUID(req.ID) {
		questionID = req.ID
		tags := req.Tags
		if tags == nil {
			tags = []string{}
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO question_bank (id, created_by, type, content, default_points, tags, category_id) 
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (id) DO UPDATE SET type = $3, content = $4, default_points = $5, tags = $6, category_id = $7, updated_at = NOW()
		`, questionID, userID, req.Type, sanitizedContent, req.Points, tags, catID)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	} else {
		tags := req.Tags
		if tags == nil {
			tags = []string{}
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO question_bank (created_by, type, content, default_points, tags, category_id) 
			VALUES ($1, $2, $3, $4, $5, $6) 
			RETURNING id
		`, userID, req.Type, sanitizedContent, req.Points, tags, catID).Scan(&questionID)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}

	// Batch delete and insert options / match pairs
	_, err = tx.Exec(ctx, "DELETE FROM options WHERE question_id = $1", questionID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	_, err = tx.Exec(ctx, "DELETE FROM match_pairs WHERE question_id = $1", questionID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if _, err := tx.Exec(ctx, "UPDATE question_bank SET explanation = $2 WHERE id = $1", questionID, sanitize.HTML(req.Explanation)); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	switch req.Type {
	case "multiple_choice", "multiple_response", "true_false", "short_answer":
		for i, opt := range req.Options {
			if strings.TrimSpace(opt.Text) == "" {
				continue
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO options (question_id, label, text, is_correct, sort_order) 
				VALUES ($1, $2, $3, $4, $5)
			`, questionID, opt.Label, optionText(req.Type, opt.Text), opt.IsCorrect, i)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
			}
		}
	case "matching":
		for i, pair := range req.Pairs {
			if strings.TrimSpace(pair.LeftText) == "" || strings.TrimSpace(pair.RightText) == "" {
				continue
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO match_pairs (question_id, left_text, right_text, sort_order) 
				VALUES ($1, $2, $3, $4)
			`, questionID, sanitize.HTML(pair.LeftText), sanitize.HTML(pair.RightText), i)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]any{
		"id":     questionID,
		"status": "success",
	})
}

// PUT /api/v1/questions/:id
func (h *QuestionHandler) Update(c echo.Context) error {
	id := c.Param("id")
	if !isValidUUID(id) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid question ID format")
	}

	ctx := c.Request().Context()
	locked, err := h.isQuestionLocked(ctx, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if locked {
		return echo.NewHTTPError(http.StatusForbidden, "soal ini terkunci karena sedang aktif di ujian")
	}

	var req CreateQuestionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payload request")
	}
	req.ID = id // Bind param ID to request

	return h.save(c, req)
}

// DELETE /api/v1/questions/:id
func (h *QuestionHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if !isValidUUID(id) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid question ID format")
	}

	ctx := c.Request().Context()
	locked, err := h.isQuestionLocked(ctx, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if locked {
		return echo.NewHTTPError(http.StatusForbidden, "soal ini tidak dapat dihapus karena sedang digunakan di ujian")
	}

	_, err = h.db.Exec(ctx, "UPDATE question_bank SET is_active = FALSE, updated_at = NOW() WHERE id = $1", id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{
		"id":     id,
		"status": "success",
	})
}

// GET /api/v1/questions
func (h *QuestionHandler) List(c echo.Context) error {
	categoryID := c.QueryParam("category_id")

	ctx := c.Request().Context()
	var rows pgx.Rows
	var err error

	if categoryID != "" && isValidUUID(categoryID) {
		rows, err = h.db.Query(ctx, `
			SELECT q.id, q.type, q.content, q.default_points, q.created_by, q.tags,
				COALESCE(e_count.count, 0) AS exam_count,
				COALESCE(e_locked.is_locked, false) AS is_locked,
				q.category_id, q.explanation
			FROM question_bank q
			LEFT JOIN (
				SELECT question_id, COUNT(*) AS count 
				FROM exam_questions 
				GROUP BY question_id
			) e_count ON e_count.question_id = q.id
			LEFT JOIN (
				SELECT eq.question_id, TRUE AS is_locked 
				FROM exam_questions eq
				JOIN exams e ON e.id = eq.exam_id
				WHERE e.status IN ('published', 'closed')
				GROUP BY eq.question_id
			) e_locked ON e_locked.question_id = q.id
			WHERE q.is_active = TRUE AND q.category_id = $1 AND ($2 = '' OR q.created_by::text = $2)
			ORDER BY q.created_at DESC, q.id
		`, categoryID, ownerFilter(c))
	} else {
		rows, err = h.db.Query(ctx, `
			SELECT q.id, q.type, q.content, q.default_points, q.created_by, q.tags,
				COALESCE(e_count.count, 0) AS exam_count,
				COALESCE(e_locked.is_locked, false) AS is_locked,
				q.category_id, q.explanation
			FROM question_bank q
			LEFT JOIN (
				SELECT question_id, COUNT(*) AS count 
				FROM exam_questions 
				GROUP BY question_id
			) e_count ON e_count.question_id = q.id
			LEFT JOIN (
				SELECT eq.question_id, TRUE AS is_locked 
				FROM exam_questions eq
				JOIN exams e ON e.id = eq.exam_id
				WHERE e.status IN ('published', 'closed')
				GROUP BY eq.question_id
			) e_locked ON e_locked.question_id = q.id
			WHERE q.is_active = TRUE AND ($1 = '' OR q.created_by::text = $1)
			ORDER BY q.created_at DESC, q.id
		`, ownerFilter(c))
	}
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	type OptionResp struct {
		ID        string `json:"id"`
		Label     string `json:"label"`
		Text      string `json:"text"`
		IsCorrect bool   `json:"isCorrect"`
	}

	type PairResp struct {
		ID        string `json:"id"`
		LeftText  string `json:"leftText"`
		RightText string `json:"rightText"`
	}

	type QuestionResp struct {
		ID          string       `json:"id"`
		CreatedBy   string       `json:"created_by"`
		Type        string       `json:"type"`
		Content     string       `json:"content"`
		Points      int          `json:"points"` // kept for frontend JSON mapping compatibility
		Tags        []string     `json:"tags"`
		ExamCount   int          `json:"exam_count"`
		IsLocked    bool         `json:"is_locked"`
		CategoryID  *string      `json:"category_id"`
		Explanation string       `json:"explanation"`
		Options     []OptionResp `json:"options,omitempty"`
		Pairs       []PairResp   `json:"pairs,omitempty"`
	}

	var resp []QuestionResp = []QuestionResp{}

	for rows.Next() {
		var q QuestionResp
		err = rows.Scan(&q.ID, &q.Type, &q.Content, &q.Points, &q.CreatedBy, &q.Tags, &q.ExamCount, &q.IsLocked, &q.CategoryID, &q.Explanation)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if q.Tags == nil {
			q.Tags = []string{}
		}

		q.Content = sanitize.HTML(q.Content)
		resp = append(resp, q)
	}
	if err := rows.Err(); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	rows.Close()

	// Two queries for all options and pairs instead of one per question.
	ids := make([]string, len(resp))
	byID := make(map[string]*QuestionResp, len(resp))
	for i := range resp {
		ids[i] = resp[i].ID
		byID[resp[i].ID] = &resp[i]
	}
	optRows, err := h.db.Query(ctx, "SELECT question_id, id, label, text, is_correct FROM options WHERE question_id = ANY($1::uuid[]) ORDER BY sort_order, id", ids)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer optRows.Close()
	for optRows.Next() {
		var qID string
		var opt OptionResp
		if err := optRows.Scan(&qID, &opt.ID, &opt.Label, &opt.Text, &opt.IsCorrect); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if q := byID[qID]; q != nil {
			opt.Text = optionText(q.Type, opt.Text)
			q.Options = append(q.Options, opt)
		}
	}
	pairRows, err := h.db.Query(ctx, "SELECT question_id, id, left_text, right_text FROM match_pairs WHERE question_id = ANY($1::uuid[]) ORDER BY sort_order, id", ids)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer pairRows.Close()
	for pairRows.Next() {
		var qID string
		var pr PairResp
		if err := pairRows.Scan(&qID, &pr.ID, &pr.LeftText, &pr.RightText); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if q := byID[qID]; q != nil {
			pr.LeftText, pr.RightText = sanitize.HTML(pr.LeftText), sanitize.HTML(pr.RightText)
			q.Pairs = append(q.Pairs, pr)
		}
	}

	return c.JSON(http.StatusOK, resp)
}

// optionText sanitizes rendered options; a short answer key is compared, not rendered as HTML.
func optionText(kind, text string) string {
	if kind == "short_answer" {
		return text
	}
	return sanitize.HTML(text)
}
