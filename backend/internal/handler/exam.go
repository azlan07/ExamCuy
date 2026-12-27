package handler

import (
	"bufio"
	"bytes"
	"context"
	cryptorand "crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"time"

	"exam-backend/internal/grading"
	"exam-backend/internal/model"
	"exam-backend/internal/sanitize"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type ExamHandler struct {
	db *pgxpool.Pool
}

func NewExamHandler(db *pgxpool.Pool) *ExamHandler {
	return &ExamHandler{db: db}
}

type SaveExamRequest struct {
	Title            string               `json:"title"`
	Description      string               `json:"description"`
	Duration         int                  `json:"duration"`
	Token            *string              `json:"token"`
	PassingScore     int                  `json:"passing_score"`
	MaxGrade         int                  `json:"max_grade"`
	Shuffle          bool                 `json:"shuffle"`
	ShuffleOptions   bool                 `json:"shuffle_options"`
	ShowScore        bool                 `json:"show_score"`
	ShowExplanation  bool                 `json:"show_explanation"`
	Lockdown         bool                 `json:"lockdown"`
	StartTime        *time.Time           `json:"start_time"`
	EndTime          *time.Time           `json:"end_time"`
	MaxAttempts      int                  `json:"max_attempts"`
	ShowResultAfter  string               `json:"show_result_after"`
	ResultVisibility string               `json:"result_visibility"`
	Questions        []model.ExamQuestion `json:"questions"`
	Participants     []string             `json:"participants"`
}

const examColumns = `e.id, e.title, e.description, e.duration, e.created_by, e.status, e.token, e.passing_score, e.shuffle, e.shuffle_options, e.show_score, e.show_explanation, e.lockdown, e.start_time, e.end_time, e.created_at, e.updated_at, e.max_attempts, e.show_result_after, e.result_visibility, e.max_grade`

// selectExams hydrates everything in one query. $1 is the current user.
const selectExams = `SELECT ` + examColumns + `,
	ARRAY(SELECT eq.question_id::text FROM exam_questions eq WHERE eq.exam_id = e.id ORDER BY eq.sort_order),
	ARRAY(SELECT eq.points FROM exam_questions eq WHERE eq.exam_id = e.id ORDER BY eq.sort_order),
	ARRAY(SELECT p.user_id::text FROM exam_participants p WHERE p.exam_id = e.id),
	EXISTS(SELECT 1 FROM exam_results r WHERE r.exam_id = e.id AND r.is_published),
	me.status, me.started_at, me.submitted_at, COALESCE(me.attempts_count, 0), COALESCE(me.cheated, FALSE)
	FROM exams e
	LEFT JOIN exam_participants me ON me.exam_id = e.id AND me.user_id = $1`

func scanExam(row pgx.Row, role string) (model.Exam, error) {
	var e model.Exam
	var qIDs, pIDs []string
	var points []*int
	err := row.Scan(&e.ID, &e.Title, &e.Description, &e.Duration, &e.CreatedBy, &e.Status, &e.Token, &e.PassingScore, &e.Shuffle, &e.ShuffleOptions,
		&e.ShowScore, &e.ShowExplanation, &e.Lockdown, &e.StartTime, &e.EndTime, &e.CreatedAt, &e.UpdatedAt,
		&e.MaxAttempts, &e.ShowResultAfter, &e.ResultVisibility, &e.MaxGrade,
		&qIDs, &points, &pIDs, &e.ResultsPublished,
		&e.ParticipantStatus, &e.ParticipantStartedAt, &e.ParticipantSubmittedAt, &e.AttemptsCount, &e.Cheated)
	if err != nil {
		return e, err
	}
	e.IsPublished = e.Status == "published"
	e.HasSubmitted = e.ParticipantStatus != nil && (*e.ParticipantStatus == "submitted" || *e.ParticipantStatus == "graded")
	e.RequiresToken = e.Token != nil && *e.Token != ""
	e.Questions = []model.ExamQuestion{}
	for i, id := range qIDs {
		e.Questions = append(e.Questions, model.ExamQuestion{QuestionID: id, Points: points[i]})
	}
	e.Participants = pIDs
	if role == "student" {
		// Students never see the token, the question ids or who else is enrolled.
		e.Token = nil
		e.Participants = nil
		e.Questions = make([]model.ExamQuestion, len(qIDs))
	}
	return e, nil
}

// GET /api/v1/exams
func (h *ExamHandler) List(c echo.Context) error {
	ctx := c.Request().Context()
	userID, _ := c.Get("user_id").(string)
	role, _ := c.Get("role").(string)

	query, args := selectExams, []any{userID}
	switch role {
	case "student":
		query += " WHERE me.user_id IS NOT NULL AND e.status <> 'draft'"
	case "teacher":
		query += " WHERE e.created_by = $1"
	}
	rows, err := h.db.Query(ctx, query+" ORDER BY e.created_at DESC", args...)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	exams := []model.Exam{}
	for rows.Next() {
		exam, err := scanExam(rows, role)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		exams = append(exams, exam)
	}
	if err := rows.Err(); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, exams)
}

// GET /api/v1/exams/:id
func (h *ExamHandler) Get(c echo.Context) error {
	userID, _ := c.Get("user_id").(string)
	role, _ := c.Get("role").(string)

	query := selectExams + " WHERE e.id = $2"
	if role == "student" {
		query += " AND me.user_id IS NOT NULL AND e.status <> 'draft'"
	}
	if role == "teacher" {
		query += " AND e.created_by = $1"
	}
	exam, err := scanExam(h.db.QueryRow(c.Request().Context(), query, userID, c.Param("id")), role)
	if err == pgx.ErrNoRows {
		return echo.NewHTTPError(http.StatusNotFound, "exam not found")
	}
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, exam)
}

func validateExam(req *SaveExamRequest) error {
	req.Title = strings.TrimSpace(req.Title)
	bad := func(msg string) error { return echo.NewHTTPError(http.StatusBadRequest, msg) }
	switch {
	case req.Title == "":
		return bad("judul ujian wajib diisi")
	case req.Duration < 1 || req.Duration > 600:
		return bad("durasi harus 1 sampai 600 menit")
	case req.PassingScore < 0 || req.PassingScore > 100:
		return bad("KKM harus 0 sampai 100")
	case req.MaxGrade > 1000:
		return bad("maksimal grade tidak boleh lebih dari 1000")
	case req.StartTime != nil && req.EndTime != nil && !req.EndTime.After(*req.StartTime):
		return bad("waktu selesai harus setelah waktu mulai")
	}
	for _, q := range req.Questions {
		if q.Points != nil && *q.Points < 1 {
			return bad("bobot soal harus lebih dari 0")
		}
	}
	return nil
}

func (h *ExamHandler) ownQuestions(c echo.Context, questions []model.ExamQuestion) error {
	owner := ownerFilter(c)
	if owner == "" || len(questions) == 0 {
		return nil
	}
	ids := make([]string, len(questions))
	for i, q := range questions {
		ids[i] = q.QuestionID
	}
	var foreign bool
	if err := h.db.QueryRow(c.Request().Context(), "SELECT EXISTS(SELECT 1 FROM question_bank WHERE id::text = ANY($1) AND created_by::text <> $2)", ids, owner).Scan(&foreign); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if foreign {
		return echo.NewHTTPError(http.StatusForbidden, "soal milik guru lain tidak dapat dipakai")
	}
	return nil
}

// POST /api/v1/exams
func (h *ExamHandler) Create(c echo.Context) error {
	var req SaveExamRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := validateExam(&req); err != nil {
		return err
	}
	if err := h.ownQuestions(c, req.Questions); err != nil {
		return err
	}

	ctx := c.Request().Context()
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	// 1. Insert Exam record
	maxAttempts := req.MaxAttempts
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	showResultAfter := req.ShowResultAfter
	if showResultAfter == "" {
		showResultAfter = "published"
	}
	resultVisibility := req.ResultVisibility
	if resultVisibility == "" {
		resultVisibility = "score_only"
	}

	var token *string
	if req.Token != nil {
		t := strings.TrimSpace(strings.ToUpper(*req.Token))
		if t != "" {
			token = &t
		}
	}

	maxGrade := req.MaxGrade
	if maxGrade <= 0 {
		maxGrade = 100
	}

	var examID string
	err = tx.QueryRow(ctx, `
		INSERT INTO exams (title, description, duration, created_by, status, token, passing_score, shuffle, shuffle_options, show_score, show_explanation, lockdown, start_time, end_time, max_attempts, show_result_after, result_visibility, max_grade)
		VALUES ($1, $2, $3, $4, 'draft', $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id
	`, req.Title, req.Description, req.Duration, userID, token, req.PassingScore, req.Shuffle, req.ShuffleOptions, req.ShowScore, req.ShowExplanation, req.Lockdown, req.StartTime, req.EndTime, maxAttempts, showResultAfter, resultVisibility, maxGrade).Scan(&examID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// 2. Insert Questions links
	for i, q := range req.Questions {
		_, err = tx.Exec(ctx, `
			INSERT INTO exam_questions (exam_id, question_id, sort_order, points)
			VALUES ($1, $2, $3, $4)
		`, examID, q.QuestionID, i, q.Points)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}

	// 3. Insert Participants links
	for _, uID := range req.Participants {
		_, err = tx.Exec(ctx, `
			INSERT INTO exam_participants (exam_id, user_id, status)
			VALUES ($1, $2, 'registered')
		`, examID, uID)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// Retrieve fully hydrated response
	c.SetParamNames("id")
	c.SetParamValues(examID)
	return h.Get(c)
}

// PUT /api/v1/exams/:id
func (h *ExamHandler) Update(c echo.Context) error {
	id := c.Param("id")
	var req SaveExamRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := validateExam(&req); err != nil {
		return err
	}
	if err := h.ownQuestions(c, req.Questions); err != nil {
		return err
	}

	ctx := c.Request().Context()

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	// 1. Check publish status
	var status string
	err = tx.QueryRow(ctx, "SELECT status FROM exams WHERE id = $1", id).Scan(&status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return echo.NewHTTPError(http.StatusNotFound, "exam not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if status == "closed" {
		return echo.NewHTTPError(http.StatusForbidden, "ujian telah ditutup sehingga tidak dapat diubah")
	}

	// 2. Update Exams fields
	maxAttempts := req.MaxAttempts
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	showResultAfter := req.ShowResultAfter
	if showResultAfter == "" {
		showResultAfter = "published"
	}
	resultVisibility := req.ResultVisibility
	if resultVisibility == "" {
		resultVisibility = "score_only"
	}

	var token *string
	if req.Token != nil {
		t := strings.TrimSpace(strings.ToUpper(*req.Token))
		if t != "" {
			token = &t
		}
	}

	maxGrade := req.MaxGrade
	if maxGrade <= 0 {
		maxGrade = 100
	}

	_, err = tx.Exec(ctx, `
		UPDATE exams 
		SET title = $2, description = $3, duration = $4, token = $5, passing_score = $6, shuffle = $7, shuffle_options = $8, show_score = $9, show_explanation = $10, lockdown = $11, start_time = $12, end_time = $13, max_attempts = $14, show_result_after = $15, result_visibility = $16, max_grade = $17, updated_at = NOW()
		WHERE id = $1
	`, id, req.Title, req.Description, req.Duration, token, req.PassingScore, req.Shuffle, req.ShuffleOptions, req.ShowScore, req.ShowExplanation, req.Lockdown, req.StartTime, req.EndTime, maxAttempts, showResultAfter, resultVisibility, maxGrade)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if status == "published" {
		// Questions are frozen once published; late participants may still be added.
		if len(req.Questions) > 0 {
			var same bool
			ids := make([]string, len(req.Questions))
			points := make([]*int, len(req.Questions))
			for i, q := range req.Questions {
				ids[i], points[i] = q.QuestionID, q.Points
			}
			err = tx.QueryRow(ctx, `SELECT
				ARRAY(SELECT question_id::text || ':' || COALESCE(points::text, '') FROM exam_questions WHERE exam_id = $1 ORDER BY 1)
				= ARRAY(SELECT q || ':' || COALESCE(p::text, '') FROM unnest($2::text[], $3::int[]) AS t(q, p) ORDER BY 1)`,
				id, ids, points).Scan(&same)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
			}
			if !same {
				return echo.NewHTTPError(http.StatusConflict, "soal ujian yang sudah dipublish tidak dapat diubah; batalkan publikasi terlebih dahulu")
			}
		}
		if req.Participants != nil {
			var lost int
			if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM exam_participants WHERE exam_id = $1 AND status <> 'registered' AND NOT (user_id::text = ANY($2))`, id, req.Participants).Scan(&lost); err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
			}
			if lost > 0 {
				return echo.NewHTTPError(http.StatusConflict, "peserta yang sudah mengerjakan tidak dapat dikeluarkan")
			}
			if _, err := tx.Exec(ctx, `DELETE FROM exam_participants WHERE exam_id = $1 AND NOT (user_id::text = ANY($2))`, id, req.Participants); err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
			}
			for _, uID := range req.Participants {
				if _, err := tx.Exec(ctx, `INSERT INTO exam_participants (exam_id, user_id, status) VALUES ($1, $2, 'registered') ON CONFLICT DO NOTHING`, id, uID); err != nil {
					return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
				}
			}
		}
	}

	if status == "draft" {
		// 3. Sync Questions (Delete & Re-insert)
		_, err = tx.Exec(ctx, "DELETE FROM exam_questions WHERE exam_id = $1", id)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		for i, q := range req.Questions {
			_, err = tx.Exec(ctx, `
				INSERT INTO exam_questions (exam_id, question_id, sort_order, points)
				VALUES ($1, $2, $3, $4)
			`, id, q.QuestionID, i, q.Points)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
			}
		}

		// 4. Sync Participants (Delete & Re-insert)
		_, err = tx.Exec(ctx, "DELETE FROM exam_participants WHERE exam_id = $1", id)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		for _, uID := range req.Participants {
			_, err = tx.Exec(ctx, `
				INSERT INTO exam_participants (exam_id, user_id, status)
				VALUES ($1, $2, 'registered')
			`, id, uID)
			if err != nil {
				return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return h.Get(c)
}

// DELETE /api/v1/exams/:id
func (h *ExamHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()

	// Check status
	var status string
	err := h.db.QueryRow(ctx, "SELECT status FROM exams WHERE id = $1", id).Scan(&status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return echo.NewHTTPError(http.StatusNotFound, "exam not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if status != "draft" {
		return echo.NewHTTPError(http.StatusForbidden, "tidak dapat menghapus ujian yang telah dipublish atau ditutup")
	}

	_, err = h.db.Exec(ctx, "DELETE FROM exams WHERE id = $1", id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{
		"id":     id,
		"status": "success",
	})
}

func generateToken(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		n, _ := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(len(charset))))
		b[i] = charset[n.Int64()]
	}
	return string(b)
}

// PATCH /api/v1/exams/:id/publish
func (h *ExamHandler) Publish(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()

	// Verify question count and participant count before publishing as required by blueprint validatePublish()
	var qCount, pCount int
	err := h.db.QueryRow(ctx, "SELECT COUNT(*) FROM exam_questions WHERE exam_id = $1", id).Scan(&qCount)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	err = h.db.QueryRow(ctx, "SELECT COUNT(*) FROM exam_participants WHERE exam_id = $1", id).Scan(&pCount)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if qCount == 0 || pCount == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "tidak dapat mempublikasikan ujian tanpa soal atau tanpa peserta")
	}

	// Check if exam already has a valid token set by teacher
	var currentToken *string
	err = h.db.QueryRow(ctx, "SELECT token FROM exams WHERE id = $1", id).Scan(&currentToken)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	token := ""
	if currentToken != nil && strings.TrimSpace(*currentToken) != "" {
		token = strings.TrimSpace(*currentToken)
	} else {
		// Generate 6-char token if not provided
		token = generateToken(6)
	}

	// Update status to 'published' and set token
	tag, err := h.db.Exec(ctx, "UPDATE exams SET status = 'published', token = $1, updated_at = NOW() WHERE id = $2 AND status = 'draft'", token, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if tag.RowsAffected() == 0 {
		var currentStatus string
		err = h.db.QueryRow(ctx, "SELECT status FROM exams WHERE id = $1", id).Scan(&currentStatus)
		if err != nil {
			return echo.NewHTTPError(http.StatusNotFound, "exam not found")
		}
		return echo.NewHTTPError(http.StatusBadRequest, "ujian sudah berada dalam status: "+currentStatus)
	}

	return c.JSON(http.StatusOK, map[string]any{
		"id":           id,
		"status":       "published",
		"token":        token,
		"is_published": true, // Kept for frontend JSON mapping compatibility
	})
}

// POST /api/v1/exams/:id/regenerate-token
func (h *ExamHandler) RegenerateToken(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()

	var body struct {
		Token string `json:"token"`
	}
	_ = c.Bind(&body)

	newToken := strings.TrimSpace(strings.ToUpper(body.Token))
	if newToken == "" {
		newToken = generateToken(6)
	}

	tag, err := h.db.Exec(ctx, "UPDATE exams SET token = $1, updated_at = NOW() WHERE id = $2 AND status != 'closed'", newToken, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if tag.RowsAffected() == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "exam not found or already closed")
	}

	return c.JSON(http.StatusOK, map[string]any{
		"id":      id,
		"token":   newToken,
		"message": "Token ujian berhasil diperbarui",
	})
}

// DeadlineSQL is the only definition of when an attempt ends: whichever comes first, the
// duration or the exam window (LEAST skips NULLs), plus what a proctor added.
const DeadlineSQL = `(LEAST(p.started_at + make_interval(mins => e.duration), e.end_time) + make_interval(mins => p.extra_minutes))`

// AnsweredSQL tells a real answer from a row that only holds a doubt flag or a cleared choice.
const AnsweredSQL = `sa.answer_data NOT IN ('""', '{}', '[]', 'null')`

type savedAnswer struct {
	Answer           string `json:"answer"`
	Flagged          bool   `json:"flagged"`
	TimeSpentSeconds int    `json:"time_spent_seconds"`
}

// hashKey orders matching choices per student without any relation to the answer key.
func hashKey(examID, userID, text string) string {
	sum := sha256.Sum256([]byte(examID + userID + text))
	return string(sum[:])
}

func shuffleRight(pairs []model.StudentMatchPair, examID, userID string) {
	right := make([]string, len(pairs))
	for i := range pairs {
		right[i] = pairs[i].RightText
	}
	sort.Slice(right, func(a, b int) bool { return hashKey(examID, userID, right[a]) < hashKey(examID, userID, right[b]) })
	for i := range pairs {
		pairs[i].RightText = right[i]
	}
}

// POST /api/v1/exams/:id/start
func (h *ExamHandler) Start(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := c.Bind(&body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	fail := func(err error) error { return echo.NewHTTPError(http.StatusInternalServerError, err.Error()) }

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)

	// Lock the participant row so double clicks cannot start two attempts.
	var exam model.Exam
	var status string
	var startedAt, deadline, closesAt *time.Time
	var attempts int
	var now time.Time
	err = tx.QueryRow(ctx, `SELECT e.id, e.title, e.description, e.duration, e.status, e.token, e.shuffle, e.shuffle_options, e.max_attempts, e.lockdown,
			e.start_time, e.end_time, p.status, p.started_at, p.attempts_count, `+DeadlineSQL+`, NOW(), e.end_time + make_interval(mins => p.extra_minutes)
		FROM exams e JOIN exam_participants p ON e.id = p.exam_id
		WHERE e.id = $1 AND p.user_id = $2 FOR UPDATE OF p`, id, userID).Scan(
		&exam.ID, &exam.Title, &exam.Description, &exam.Duration, &exam.Status, &exam.Token, &exam.Shuffle, &exam.ShuffleOptions, &exam.MaxAttempts, &exam.Lockdown,
		&exam.StartTime, &exam.EndTime, &status, &startedAt, &attempts, &deadline, &now, &closesAt)
	if err == pgx.ErrNoRows {
		return echo.NewHTTPError(http.StatusForbidden, "anda tidak terdaftar dalam ujian ini atau ujian tidak ditemukan")
	}
	if err != nil {
		return fail(err)
	}
	if exam.Status != "published" {
		return echo.NewHTTPError(http.StatusForbidden, "ujian belum dipublish atau sudah ditutup")
	}
	if exam.StartTime != nil && now.Before(*exam.StartTime) {
		return echo.NewHTTPError(http.StatusForbidden, "ujian belum dimulai")
	}
	if closesAt != nil && !now.Before(*closesAt) && status != "started" {
		return echo.NewHTTPError(http.StatusForbidden, "waktu ujian sudah berakhir")
	}

	resume := status == "started" && startedAt != nil
	if resume && deadline != nil && !now.Before(*deadline) {
		if _, err := grading.Finalize(ctx, tx, id, userID); err != nil {
			return fail(err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fail(err)
		}
		return echo.NewHTTPError(http.StatusForbidden, "waktu pengerjaan sudah habis, jawaban anda telah dikumpulkan")
	}
	if !resume {
		done := status == "submitted" || status == "graded"
		var cheated bool
		if err := tx.QueryRow(ctx, "SELECT cheated FROM exam_participants WHERE exam_id = $1 AND user_id = $2", id, userID).Scan(&cheated); err != nil {
			return fail(err)
		}
		if cheated {
			return echo.NewHTTPError(http.StatusForbidden, "ujian anda ditutup karena terdeteksi curang, hubungi pengawas")
		}
		if done && attempts >= exam.MaxAttempts {
			return echo.NewHTTPError(http.StatusForbidden, "anda sudah mengumpulkan ujian ini dan telah mencapai batas maksimum percobaan")
		}
		if exam.Token != nil && *exam.Token != "" && !strings.EqualFold(strings.TrimSpace(body.Token), *exam.Token) {
			return echo.NewHTTPError(http.StatusUnauthorized, "TOKEN_REQUIRED")
		}
		if done {
			// A retake starts clean: previous answers and result are replaced.
			if _, err := tx.Exec(ctx, "DELETE FROM student_answers WHERE exam_id = $1 AND user_id = $2", id, userID); err != nil {
				return fail(err)
			}
			if _, err := tx.Exec(ctx, "DELETE FROM exam_results WHERE exam_id = $1 AND user_id = $2", id, userID); err != nil {
				return fail(err)
			}
		}
		// Extra time belongs to the attempt it was given for.
		if _, err := tx.Exec(ctx, `UPDATE exam_participants SET status = 'started', started_at = $3, submitted_at = NULL, attempts_count = attempts_count + 1, cheat_count = 0,
			extra_minutes = CASE WHEN $4 THEN 0 ELSE extra_minutes END
			WHERE exam_id = $1 AND user_id = $2`, id, userID, now, done); err != nil {
			return fail(err)
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE exam_participants SET last_heartbeat_at = NOW(), ip_address = $3, user_agent = $4
		WHERE exam_id = $1 AND user_id = $2`, id, userID, c.RealIP(), c.Request().UserAgent()); err != nil {
		return fail(err)
	}

	var durationSec int
	if err := tx.QueryRow(ctx, `SELECT GREATEST(0, EXTRACT(EPOCH FROM `+DeadlineSQL+` - NOW()))::int
		FROM exam_participants p JOIN exams e ON e.id = p.exam_id WHERE p.exam_id = $1 AND p.user_id = $2`, id, userID).Scan(&durationSec); err != nil {
		return fail(err)
	}

	questions := []model.StudentQuestion{}
	rows, err := tx.Query(ctx, `SELECT q.id, q.type, COALESCE(q.title, ''), q.content, COALESCE(eq.points, q.default_points)
		FROM exam_questions eq JOIN question_bank q ON eq.question_id = q.id WHERE eq.exam_id = $1 ORDER BY eq.sort_order`, id)
	if err != nil {
		return fail(err)
	}
	for rows.Next() {
		sq := model.StudentQuestion{Options: []model.StudentOption{}, MatchPairs: []model.StudentMatchPair{}}
		if err := rows.Scan(&sq.ID, &sq.Type, &sq.Title, &sq.Content, &sq.Points); err != nil {
			rows.Close()
			return fail(err)
		}
		sq.Content = sanitize.HTML(sq.Content)
		questions = append(questions, sq)
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}
	byID := map[string]*model.StudentQuestion{}
	for i := range questions {
		byID[questions[i].ID] = &questions[i]
	}

	rows, err = tx.Query(ctx, `SELECT o.id, o.question_id, o.label, o.text FROM options o
		JOIN exam_questions eq ON o.question_id = eq.question_id WHERE eq.exam_id = $1 ORDER BY o.sort_order`, id)
	if err != nil {
		return fail(err)
	}
	for rows.Next() {
		var opt model.StudentOption
		var qID string
		if err := rows.Scan(&opt.ID, &qID, &opt.Label, &opt.Text); err != nil {
			rows.Close()
			return fail(err)
		}
		// The options of a short answer question are its keys.
		if q := byID[qID]; q != nil && q.Type != model.QuestionTypeShortAnswer {
			opt.Text = sanitize.HTML(opt.Text)
			q.Options = append(q.Options, opt)
		}
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}

	rows, err = tx.Query(ctx, `SELECT m.id, m.question_id, m.left_text, m.right_text FROM match_pairs m
		JOIN exam_questions eq ON m.question_id = eq.question_id WHERE eq.exam_id = $1 ORDER BY m.sort_order`, id)
	if err != nil {
		return fail(err)
	}
	for rows.Next() {
		var mp model.StudentMatchPair
		var qID string
		if err := rows.Scan(&mp.ID, &qID, &mp.LeftText, &mp.RightText); err != nil {
			rows.Close()
			return fail(err)
		}
		if q := byID[qID]; q != nil {
			q.MatchPairs = append(q.MatchPairs, mp)
		}
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}

	answers := map[string]savedAnswer{}
	rows, err = tx.Query(ctx, `SELECT question_id, answer_data::text, COALESCE(flagged, FALSE), COALESCE(time_spent_seconds, 0)
		FROM student_answers WHERE exam_id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fail(err)
	}
	for rows.Next() {
		var qID string
		var a savedAnswer
		if err := rows.Scan(&qID, &a.Answer, &a.Flagged, &a.TimeSpentSeconds); err != nil {
			rows.Close()
			return fail(err)
		}
		answers[qID] = a
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}

	for i := range questions {
		shuffleRight(questions[i].MatchPairs, id, userID)
	}
	seed := int64(binary.BigEndian.Uint64([]byte(hashKey(id, userID, ""))[:8]))
	rng := rand.New(rand.NewSource(seed))
	if exam.Shuffle {
		rng.Shuffle(len(questions), func(i, j int) { questions[i], questions[j] = questions[j], questions[i] })
	}
	if exam.ShuffleOptions {
		for i := range questions {
			opts := questions[i].Options
			rng.Shuffle(len(opts), func(a, b int) { opts[a], opts[b] = opts[b], opts[a] })
			for idx := range opts {
				if idx < 26 {
					opts[idx].Label = string(rune('A' + idx))
				}
			}
		}
	}

	exam.Token = nil
	return c.JSON(http.StatusOK, map[string]any{
		"exam":         exam,
		"questions":    questions,
		"duration_sec": durationSec,
		"answers":      answers,
		"attempt":      attemptNumber(attempts, resume),
		"lockdown":     exam.Lockdown,
	})
}

func attemptNumber(previous int, resume bool) int {
	if resume {
		return previous
	}
	return previous + 1
}

// SaveAnswer upserts one answer. Non-JSON input is stored as a JSON string.
func SaveAnswer(ctx context.Context, tx pgx.Tx, examID, userID, questionID string, d model.DetailedStudentAnswer) error {
	data := d.Answer
	if !json.Valid([]byte(data)) {
		b, err := json.Marshal(data)
		if err != nil {
			return err
		}
		data = string(b)
	}
	_, err := tx.Exec(ctx, `INSERT INTO student_answers (id, exam_id, user_id, question_id, answer_data, flagged, answered_at, time_spent_seconds)
		SELECT uuid_generate_v4(), $1, $2, eq.question_id, $4::jsonb, $5, NOW(), $6 FROM exam_questions eq
		WHERE eq.exam_id = $1 AND eq.question_id::text = $3
		ON CONFLICT (exam_id, user_id, question_id)
		DO UPDATE SET answer_data = EXCLUDED.answer_data, flagged = EXCLUDED.flagged, answered_at = NOW(), time_spent_seconds = EXCLUDED.time_spent_seconds`,
		examID, userID, questionID, data, d.Flagged, d.TimeSpentSeconds)
	return err
}

// POST /api/v1/exams/:id/submit
func (h *ExamHandler) Submit(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}
	var req model.ExamSubmissionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	fail := func(err error) error { return echo.NewHTTPError(http.StatusInternalServerError, err.Error()) }

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)

	var status string
	var late *bool
	err = tx.QueryRow(ctx, `SELECT p.status, NOW() > `+DeadlineSQL+` + $3::interval
		FROM exam_participants p JOIN exams e ON e.id = p.exam_id
		WHERE p.exam_id = $1 AND p.user_id = $2 FOR UPDATE OF p`, id, userID, grading.Grace).Scan(&status, &late)
	if err == pgx.ErrNoRows {
		return echo.NewHTTPError(http.StatusForbidden, "peserta tidak valid")
	}
	if err != nil {
		return fail(err)
	}
	if status == "submitted" || status == "graded" {
		return c.JSON(http.StatusOK, map[string]any{"message": "sudah disubmit sebelumnya", "late": false})
	}
	if status != "started" {
		return echo.NewHTTPError(http.StatusForbidden, "ujian belum dimulai")
	}

	// Past the deadline only what was autosaved in time counts.
	isLate := late != nil && *late
	if !isLate {
		if len(req.DetailedAnswers) > 0 {
			for qID, detail := range req.DetailedAnswers {
				if err := SaveAnswer(ctx, tx, id, userID, qID, detail); err != nil {
					return fail(err)
				}
			}
		} else {
			for qID, ans := range req.Answers {
				if err := SaveAnswer(ctx, tx, id, userID, qID, model.DetailedStudentAnswer{Answer: ans}); err != nil {
					return fail(err)
				}
			}
		}
	}
	if _, err := grading.Finalize(ctx, tx, id, userID); err != nil {
		return fail(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}
	return c.JSON(http.StatusOK, map[string]any{"message": "ujian berhasil disubmit", "late": isLate})
}

// POST /api/v1/exams/:id/import-csv
func (h *ExamHandler) ImportCSV(c echo.Context) error {
	id := c.Param("id")
	// Verify exam exists and is draft
	ctx := c.Request().Context()
	var status string
	err := h.db.QueryRow(ctx, "SELECT status FROM exams WHERE id = $1", id).Scan(&status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return echo.NewHTTPError(http.StatusNotFound, "exam not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if status != "draft" {
		return echo.NewHTTPError(http.StatusForbidden, "tidak dapat import peserta ke ujian yang telah dipublish")
	}

	// Parse multipart form
	file, err := c.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "file csv diperlukan")
	}
	src, err := file.Open()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer src.Close()

	// Excel with Indonesian settings separates with semicolons.
	buffered := bufio.NewReader(src)
	head, _ := buffered.Peek(1024)
	reader := csv.NewReader(buffered)
	reader.FieldsPerRecord = -1
	if bytes.Count(head, []byte{';'}) > bytes.Count(head, []byte{','}) {
		reader.Comma = ';'
	}
	records, err := reader.ReadAll()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "format csv tidak valid")
	}

	cells := []string{}
	for _, row := range records {
		for _, col := range row {
			cells = append(cells, strings.ToLower(strings.TrimSpace(col)))
		}
	}
	rows, err := h.db.Query(ctx, "SELECT id, lower(email), name FROM users WHERE role = 'student' AND is_active AND lower(email) = ANY($1)", cells)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()
	students := map[string]model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Name); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		students[u.Email] = u
	}
	if err := rows.Err(); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	success, notFound, duplicates := matchParticipants(records, students)
	return c.JSON(http.StatusOK, map[string]any{
		"success":   success,
		"not_found": notFound,
		"duplicate": duplicates,
	})
}

// matchParticipants finds the student of every row in any column: the login may be a NIS or an
// email. A row without a match is only reported when it holds something that looks like a login.
func matchParticipants(records [][]string, students map[string]model.User) (success []model.User, notFound, duplicates []string) {
	success, notFound, duplicates = []model.User{}, []string{}, []string{}
	seen := map[string]bool{}
	for _, row := range records {
		login, unknown := "", ""
		for _, col := range row {
			col = strings.ToLower(strings.TrimSpace(col))
			if _, ok := students[col]; ok {
				login = col
				break
			}
			if unknown == "" && len(col) > 2 && (strings.Contains(col, "@") || strings.Trim(col, "0123456789") == "") {
				unknown = col
			}
		}
		switch {
		case login == "" && unknown != "":
			notFound = append(notFound, unknown)
		case login != "" && seen[login]:
			duplicates = append(duplicates, login)
		case login != "":
			seen[login] = true
			success = append(success, students[login])
		}
	}
	return success, notFound, duplicates
}

// PATCH /api/v1/exams/:id/unpublish
func (h *ExamHandler) Unpublish(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()

	var activeParticipants int
	err := h.db.QueryRow(ctx, "SELECT COUNT(*) FROM exam_participants WHERE exam_id = $1 AND status IN ('started', 'submitted', 'graded')", id).Scan(&activeParticipants)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if activeParticipants > 0 {
		return echo.NewHTTPError(http.StatusForbidden, "tidak dapat membatalkan publikasi ujian yang telah dikerjakan oleh peserta")
	}

	tag, err := h.db.Exec(ctx, "UPDATE exams SET status = 'draft', updated_at = NOW() WHERE id = $1 AND status = 'published'", id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if tag.RowsAffected() == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "ujian tidak dalam status published")
	}

	return c.JSON(http.StatusOK, map[string]any{
		"id":           id,
		"status":       "draft",
		"is_published": false,
	})
}

// GET /api/v1/exams/grading/essays
func (h *ExamHandler) ListSubmittedEssays(c echo.Context) error {
	ctx := c.Request().Context()
	examID := c.QueryParam("exam_id")

	var rows pgx.Rows
	var err error

	query := `
		SELECT sa.id, sa.exam_id, sa.user_id, sa.question_id, sa.answer_data, sa.score,
		       u.name as student_name, e.title as exam_title, q.content as question_content,
		       COALESCE(eq.points, q.default_points) as max_points, sa.flagged, sa.answered_at, sa.time_spent_seconds
		FROM student_answers sa
		JOIN users u ON sa.user_id = u.id
		JOIN exams e ON sa.exam_id = e.id
		JOIN question_bank q ON sa.question_id = q.id
		JOIN exam_questions eq ON sa.question_id = eq.question_id AND sa.exam_id = eq.exam_id
		WHERE q.type = 'essay'
		AND ($1 = '' OR sa.exam_id::text = $1) AND ($2 = '' OR e.created_by::text = $2)
	`
	rows, err = h.db.Query(ctx, query, examID, ownerFilter(c))

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	type EssayGradingItem struct {
		ID              string     `json:"answer_id"`
		ExamID          string     `json:"exam_id"`
		UserID          string     `json:"user_id"`
		QuestionID      string     `json:"question_id"`
		AnswerData      string     `json:"answer_text"`
		Score           *int       `json:"current_score"`
		StudentName     string     `json:"student_name"`
		ExamTitle       string     `json:"exam_title"`
		QuestionContent string     `json:"question_content"`
		MaxPoints       int        `json:"max_points"`
		Flagged         bool       `json:"flagged"`
		AnsweredAt      *time.Time `json:"answered_at"`
		TimeSpent       int        `json:"time_spent_seconds"`
	}

	var items []EssayGradingItem = []EssayGradingItem{}
	for rows.Next() {
		var item EssayGradingItem
		err := rows.Scan(
			&item.ID, &item.ExamID, &item.UserID, &item.QuestionID, &item.AnswerData, &item.Score,
			&item.StudentName, &item.ExamTitle, &item.QuestionContent, &item.MaxPoints,
			&item.Flagged, &item.AnsweredAt, &item.TimeSpent,
		)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		var unquoted string
		if err := json.Unmarshal([]byte(item.AnswerData), &unquoted); err == nil {
			item.AnswerData = unquoted
		}
		items = append(items, item)
	}

	return c.JSON(http.StatusOK, items)
}

type SubmitScoreRequest struct {
	AnswerID string `json:"answer_id"`
	Score    int    `json:"score"`
}

// POST /api/v1/exams/grading/submit
func (h *ExamHandler) SubmitScore(c echo.Context) error {
	var req SubmitScoreRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	ctx := c.Request().Context()

	var examID, userID, questionID string
	var maxPoints int
	err := h.db.QueryRow(ctx, `
		SELECT sa.exam_id, sa.user_id, sa.question_id, COALESCE(eq.points, q.default_points)
		FROM student_answers sa
		JOIN exam_questions eq ON sa.question_id = eq.question_id AND sa.exam_id = eq.exam_id
		JOIN question_bank q ON sa.question_id = q.id
		WHERE sa.id = $1
	`, req.AnswerID).Scan(&examID, &userID, &questionID, &maxPoints)
	if err != nil {
		if err == pgx.ErrNoRows {
			return echo.NewHTTPError(http.StatusNotFound, "jawaban tidak ditemukan")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if role, _ := c.Get("role").(string); !CanManageExam(ctx, h.db, role, ownerFilter(c), examID) {
		return echo.NewHTTPError(http.StatusNotFound, "jawaban tidak ditemukan")
	}

	if req.Score < 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "skor tidak boleh bernilai negatif")
	}
	if req.Score > maxPoints {
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("skor (%d) melebihi bobot maksimal butir soal (%d)", req.Score, maxPoints))
	}

	tx, err := h.db.Begin(ctx)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer tx.Rollback(ctx)

	var status string
	if err := tx.QueryRow(ctx, "SELECT status FROM exam_participants WHERE exam_id = $1 AND user_id = $2 FOR UPDATE", examID, userID).Scan(&status); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if status != "submitted" && status != "graded" {
		return echo.NewHTTPError(http.StatusConflict, "siswa belum mengumpulkan ujian")
	}
	if _, err := tx.Exec(ctx, "UPDATE student_answers SET score = $1, is_correct = ($1 > 0), manual = TRUE WHERE id = $2", req.Score, req.AnswerID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	result, err := grading.Grade(ctx, tx, examID, userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if _, err := tx.Exec(ctx, `UPDATE exam_participants SET status = 'graded' WHERE exam_id = $1 AND user_id = $2
		AND NOT EXISTS (SELECT 1 FROM student_answers sa JOIN question_bank q ON q.id = sa.question_id
			WHERE sa.exam_id = $1 AND sa.user_id = $2 AND q.type = 'essay' AND sa.score IS NULL)`, examID, userID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if err := tx.Commit(ctx); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]any{
		"message":     "Skor berhasil disimpan dan total nilai diperbarui",
		"total_score": result.TotalScore,
		"max_grade":   result.MaxGrade,
		"percentage":  result.Percentage,
		"is_passed":   result.IsPassed,
	})
}

// PATCH /api/v1/exams/:id/publish-results
func (h *ExamHandler) PublishResults(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()

	var status string
	err := h.db.QueryRow(ctx, "SELECT status FROM exams WHERE id = $1", id).Scan(&status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return echo.NewHTTPError(http.StatusNotFound, "exam not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if status == "draft" {
		return echo.NewHTTPError(http.StatusForbidden, "ujian belum dipublish, tidak dapat mempublikasi hasil")
	}

	tag, err := h.db.Exec(ctx, `
		UPDATE exam_results 
		SET is_published = TRUE 
		WHERE exam_id = $1
	`, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]any{
		"message":       "Hasil ujian berhasil dipublikasikan",
		"exam_id":       id,
		"rows_affected": tag.RowsAffected(),
	})
}

// GET /api/v1/exams/:id/result
func (h *ExamHandler) GetExamResult(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()
	userID, ok := c.Get("user_id").(string)
	if !ok || userID == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	role, _ := c.Get("role").(string)
	isTeacher := CanManageExam(ctx, h.db, role, userID, id)
	targetUserID := userID
	if isTeacher {
		if studentID := c.QueryParam("student_id"); studentID != "" {
			targetUserID = studentID
		}
	}

	var result model.ExamResult
	err := h.db.QueryRow(ctx, `
		SELECT exam_id, user_id, total_score, percentage, is_passed, is_published
		FROM exam_results
		WHERE exam_id = $1 AND user_id = $2
	`, id, targetUserID).Scan(&result.ExamID, &result.UserID, &result.TotalScore, &result.Percentage, &result.IsPassed, &result.IsPublished)
	if err != nil {
		if err == pgx.ErrNoRows {
			if isTeacher {
				result = model.ExamResult{
					ExamID:      id,
					UserID:      targetUserID,
					TotalScore:  0,
					Percentage:  0,
					IsPassed:    false,
					IsPublished: false,
				}
			} else {
				return echo.NewHTTPError(http.StatusForbidden, "hasil ujian belum tersedia atau anda tidak terdaftar")
			}
		} else {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}

	var examTitle string
	var passingScore, maxGrade int
	var showScore, showExplanation, shuffle, shuffleOptions bool
	var showResultAfter, resultVisibility string
	err = h.db.QueryRow(ctx, "SELECT title, passing_score, show_score, show_explanation, show_result_after, result_visibility, shuffle, shuffle_options, COALESCE(max_grade, 100) FROM exams WHERE id = $1", id).Scan(&examTitle, &passingScore, &showScore, &showExplanation, &showResultAfter, &resultVisibility, &shuffle, &shuffleOptions, &maxGrade)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// Validate timing/status releases
	if !isTeacher {
		var done bool
		if err := h.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM exam_participants WHERE exam_id = $1 AND user_id = $2 AND status IN ('submitted', 'graded'))", id, userID).Scan(&done); err != nil || !done {
			return echo.NewHTTPError(http.StatusForbidden, "ujian belum dikumpulkan")
		}
		if showResultAfter == "never" {
			return echo.NewHTTPError(http.StatusForbidden, "hasil ujian ini ditutup untuk akses siswa")
		} else if showResultAfter == "published" {
			if !result.IsPublished {
				return echo.NewHTTPError(http.StatusForbidden, "hasil ujian belum dipublikasikan")
			}
		} // if "submit", it can be viewed immediately after completion
	}

	type ResultQuestion struct {
		ID               string             `json:"id"`
		Type             model.QuestionType `json:"type"`
		Content          string             `json:"content"`
		Points           int                `json:"points"`
		StudentAnswer    *string            `json:"student_answer"`
		StudentScore     *int               `json:"student_score"`
		StudentCorrect   *bool              `json:"student_is_correct"`
		StudentFlagged   bool               `json:"student_flagged"`
		StudentAnswered  *time.Time         `json:"student_answered_at"`
		StudentTimeSpent int                `json:"student_time_spent_seconds"`
		StudentAnswerID  *string            `json:"student_answer_id"`
		Explanation      string             `json:"explanation,omitempty"`
		Options          []model.Option     `json:"options,omitempty"`
		MatchPairs       []model.MatchPair  `json:"match_pairs,omitempty"`
	}

	effectiveVisibility := resultVisibility
	if isTeacher {
		effectiveVisibility = "full_review"
	}

	var pStatus string
	var pStartedAt, pSubmittedAt *time.Time
	var attemptsCount int
	var pCheated bool
	_ = h.db.QueryRow(ctx, `
		SELECT status, started_at, submitted_at, attempts_count, cheated
		FROM exam_participants 
		WHERE exam_id = $1 AND user_id = $2
	`, id, targetUserID).Scan(&pStatus, &pStartedAt, &pSubmittedAt, &attemptsCount, &pCheated)

	durationSeconds := 0
	if pStartedAt != nil && pSubmittedAt != nil {
		durationSeconds = int(pSubmittedAt.Sub(*pStartedAt).Seconds())
		if durationSeconds < 0 {
			durationSeconds = 0
		}
	}
	participantData := map[string]any{
		"status":           pStatus,
		"started_at":       pStartedAt,
		"submitted_at":     pSubmittedAt,
		"attempts_count":   attemptsCount,
		"cheated":          pCheated,
		"duration_seconds": durationSeconds,
	}

	// If visibility is score only, return with empty questions list immediately
	if effectiveVisibility == "score_only" {
		return c.JSON(http.StatusOK, map[string]any{
			"exam_title":        examTitle,
			"passing_score":     passingScore,
			"max_grade":         maxGrade,
			"show_explanation":  false,
			"result":            result,
			"questions":         []ResultQuestion{},
			"result_visibility": resultVisibility,
			"participant":       participantData,
		})
	}

	qRows, err := h.db.Query(ctx, `
		SELECT q.id, q.type, q.content, COALESCE(eq.points, q.default_points) as points,
		       sa.answer_data, sa.score, sa.is_correct, COALESCE(sa.flagged, FALSE), sa.answered_at, COALESCE(sa.time_spent_seconds, 0),
		       sa.id, q.explanation
		FROM exam_questions eq
		JOIN question_bank q ON eq.question_id = q.id
		LEFT JOIN student_answers sa ON eq.question_id = sa.question_id AND sa.exam_id = eq.exam_id AND sa.user_id = $2
		WHERE eq.exam_id = $1
		ORDER BY eq.sort_order
	`, id, targetUserID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer qRows.Close()

	var questions []ResultQuestion
	qIDMap := make(map[string]*ResultQuestion)

	for qRows.Next() {
		var rq ResultQuestion
		var ansData *string
		if err := qRows.Scan(&rq.ID, &rq.Type, &rq.Content, &rq.Points, &ansData, &rq.StudentScore, &rq.StudentCorrect, &rq.StudentFlagged, &rq.StudentAnswered, &rq.StudentTimeSpent, &rq.StudentAnswerID, &rq.Explanation); err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if ansData != nil {
			var rawAns string
			if err := json.Unmarshal([]byte(*ansData), &rawAns); err == nil {
				rq.StudentAnswer = &rawAns
			} else {
				rq.StudentAnswer = ansData
			}
		}

		rq.Content = sanitize.HTML(rq.Content)
		if effectiveVisibility != "full_review" || (!isTeacher && !showExplanation) {
			rq.Explanation = ""
		}
		// If visibility is answers only, hide scores and correctness markers
		if effectiveVisibility == "answers" {
			rq.StudentScore = nil
			rq.StudentCorrect = nil
		}

		rq.Options = []model.Option{}
		rq.MatchPairs = []model.MatchPair{}
		questions = append(questions, rq)
	}
	qRows.Close()

	for i := range questions {
		qIDMap[questions[i].ID] = &questions[i]
	}

	optRows, err := h.db.Query(ctx, `
		SELECT o.id, o.question_id, o.label, o.text, o.is_correct
		FROM options o
		JOIN exam_questions eq ON o.question_id = eq.question_id
		WHERE eq.exam_id = $1
		ORDER BY o.sort_order
	`, id)
	if err == nil {
		for optRows.Next() {
			var opt model.Option
			if err := optRows.Scan(&opt.ID, &opt.QuestionID, &opt.Label, &opt.Text, &opt.IsCorrect); err == nil {
				// Hide option correctness if visibility is answers only
				if effectiveVisibility == "answers" {
					opt.IsCorrect = false
				}
				if rq, ok := qIDMap[opt.QuestionID]; ok {
					if rq.Type == model.QuestionTypeShortAnswer && effectiveVisibility == "answers" {
						continue
					}
					opt.Text = sanitize.HTML(opt.Text)
					rq.Options = append(rq.Options, opt)
				}
			}
		}
		optRows.Close()
	}

	mpRows, err := h.db.Query(ctx, `
		SELECT m.id, m.question_id, m.left_text, m.right_text
		FROM match_pairs m
		JOIN exam_questions eq ON m.question_id = eq.question_id
		WHERE eq.exam_id = $1
		ORDER BY m.sort_order
	`, id)
	if err == nil {
		for mpRows.Next() {
			var mp model.MatchPair
			if err := mpRows.Scan(&mp.ID, &mp.QuestionID, &mp.LeftText, &mp.RightText); err == nil {
				if rq, ok := qIDMap[mp.QuestionID]; ok {
					rq.MatchPairs = append(rq.MatchPairs, mp)
				}
			}
		}
		mpRows.Close()
	}

	// Same order as the exam session. Pairs stay intact for a full review;
	// without the key, the right side is scrambled like during the exam.
	if effectiveVisibility == "answers" {
		for i := range questions {
			views := make([]model.StudentMatchPair, len(questions[i].MatchPairs))
			for j, mp := range questions[i].MatchPairs {
				views[j].RightText = mp.RightText
			}
			shuffleRight(views, id, targetUserID)
			for j := range views {
				questions[i].MatchPairs[j].RightText = views[j].RightText
			}
		}
	}
	rng := rand.New(rand.NewSource(int64(binary.BigEndian.Uint64([]byte(hashKey(id, targetUserID, ""))[:8]))))
	if shuffle {
		rng.Shuffle(len(questions), func(i, j int) { questions[i], questions[j] = questions[j], questions[i] })
	}
	if shuffleOptions {
		for i := range questions {
			opts := questions[i].Options
			rng.Shuffle(len(opts), func(a, b int) { opts[a], opts[b] = opts[b], opts[a] })
			for idx := range opts {
				if idx < 26 {
					opts[idx].Label = string(rune('A' + idx))
				}
			}
		}
	}

	// Fetch historical audit logs for this user & exam
	auditRows, err := h.db.Query(ctx, `
		SELECT id, event_type, event_data, occurred_at
		FROM audit_logs
		WHERE exam_id = $1 AND user_id = $2
		ORDER BY occurred_at DESC
	`, id, targetUserID)

	type AuditLogItem struct {
		ID         string    `json:"id"`
		EventType  string    `json:"event_type"`
		EventData  any       `json:"event_data"`
		OccurredAt time.Time `json:"occurred_at"`
	}

	var auditLogs []AuditLogItem = []AuditLogItem{}
	if err == nil {
		for auditRows.Next() {
			var logItem AuditLogItem
			var rawData []byte
			if err := auditRows.Scan(&logItem.ID, &logItem.EventType, &rawData, &logItem.OccurredAt); err == nil {
				var dataParsed any
				if err := json.Unmarshal(rawData, &dataParsed); err == nil {
					logItem.EventData = dataParsed
				} else {
					logItem.EventData = string(rawData)
				}
				auditLogs = append(auditLogs, logItem)
			}
		}
		auditRows.Close()
	}

	return c.JSON(http.StatusOK, map[string]any{
		"exam_title":        examTitle,
		"passing_score":     passingScore,
		"max_grade":         maxGrade,
		"show_explanation":  effectiveVisibility == "full_review" && (isTeacher || showExplanation),
		"result":            result,
		"questions":         questions,
		"result_visibility": resultVisibility,
		"audit_logs":        auditLogs,
		"participant":       participantData,
	})
}

func (h *ExamHandler) ListActiveParticipants(c echo.Context) error {
	ctx := c.Request().Context()
	role, _ := c.Get("role").(string)
	if role != "teacher" && role != "admin" && role != "super_admin" {
		return echo.NewHTTPError(http.StatusForbidden, "only proctors can access active participants")
	}

	rows, err := h.db.Query(ctx, `
		SELECT p.user_id, u.name, u.email, u.class_name, p.exam_id, e.title as exam_title, p.status, p.last_heartbeat_at, host(p.ip_address), p.user_agent, p.cheat_count, p.cheated,
			(SELECT COUNT(*) FROM student_answers sa WHERE sa.exam_id = p.exam_id AND sa.user_id = p.user_id AND `+AnsweredSQL+`),
			(SELECT COUNT(*) FROM exam_questions eq WHERE eq.exam_id = p.exam_id),
			CASE WHEN p.status = 'started' THEN `+DeadlineSQL+` END, p.extra_minutes
		FROM exam_participants p
		JOIN users u ON p.user_id = u.id
		JOIN exams e ON p.exam_id = e.id
		WHERE e.status = 'published' AND ($1 = '' OR e.created_by::text = $1)
		ORDER BY p.last_heartbeat_at DESC NULLS LAST, u.name ASC
	`, ownerFilter(c))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	participants := []model.MonitoredParticipant{}
	for rows.Next() {
		var p model.MonitoredParticipant
		var ip *string
		var ua *string
		err := rows.Scan(
			&p.UserID, &p.Name, &p.Email, &p.ClassName, &p.ExamID, &p.ExamTitle, &p.Status, &p.LastHeartbeatAt, &ip, &ua, &p.CheatCount, &p.Cheated,
			&p.Answered, &p.Total, &p.Deadline, &p.ExtraMinutes,
		)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		p.IPAddress = ip
		p.UserAgent = ua
		participants = append(participants, p)
	}

	return c.JSON(http.StatusOK, participants)
}

// GET /api/v1/exams/:id/submissions
func (h *ExamHandler) ListSubmissions(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()

	role, _ := c.Get("role").(string)
	if role != "teacher" && role != "admin" && role != "super_admin" {
		return echo.NewHTTPError(http.StatusForbidden, "only teachers can access exam submissions")
	}

	rows, err := h.db.Query(ctx, `
		SELECT 
			ep.user_id, 
			u.name AS student_name, 
			u.email AS student_email, 
			u.class_name, 
			ep.extra_minutes, 
			ep.status, 
			ep.started_at, 
			ep.submitted_at, 
			ep.cheat_count, 
			ep.cheated, 
			ep.last_heartbeat_at, 
			host(ep.ip_address), 
			ep.user_agent, 
			ep.attempts_count, 
			er.total_score, 
			er.percentage, 
			er.is_passed,
			COUNT(CASE WHEN q.type = 'essay' THEN 1 END) AS total_essays,
			COUNT(CASE WHEN q.type = 'essay' AND sa.score IS NULL AND sa.id IS NOT NULL THEN 1 END) AS ungraded_essays
		FROM exam_participants ep
		JOIN users u ON ep.user_id = u.id
		LEFT JOIN exam_results er ON ep.exam_id = er.exam_id AND ep.user_id = er.user_id
		LEFT JOIN exam_questions eq ON ep.exam_id = eq.exam_id
		LEFT JOIN question_bank q ON eq.question_id = q.id
		LEFT JOIN student_answers sa ON ep.exam_id = sa.exam_id AND ep.user_id = sa.user_id AND eq.question_id = sa.question_id
		WHERE ep.exam_id = $1
		GROUP BY ep.user_id, u.name, u.email, u.class_name, ep.extra_minutes, ep.status, ep.started_at, ep.submitted_at, ep.cheat_count, ep.cheated, ep.last_heartbeat_at, ep.ip_address, ep.user_agent, ep.attempts_count, er.total_score, er.percentage, er.is_passed
		ORDER BY u.class_name, u.name
	`, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	type ParticipantSubmission struct {
		UserID          string     `json:"user_id"`
		StudentName     string     `json:"student_name"`
		StudentEmail    string     `json:"student_email"`
		ClassName       string     `json:"class_name"`
		ExtraMinutes    int        `json:"extra_minutes"`
		Status          string     `json:"status"`
		StartedAt       *time.Time `json:"started_at"`
		SubmittedAt     *time.Time `json:"submitted_at"`
		CheatCount      int        `json:"cheat_count"`
		Cheated         bool       `json:"cheated"`
		LastHeartbeatAt *time.Time `json:"last_heartbeat_at"`
		IPAddress       *string    `json:"ip_address"`
		UserAgent       *string    `json:"user_agent"`
		AttemptsCount   int        `json:"attempts_count"`
		TotalScore      *int       `json:"total_score"`
		Percentage      *float64   `json:"percentage"`
		IsPassed        *bool      `json:"is_passed"`
		TotalEssays     int        `json:"total_essays"`
		UngradedEssays  int        `json:"ungraded_essays"`
	}

	submissions := []ParticipantSubmission{}
	for rows.Next() {
		var s ParticipantSubmission
		err := rows.Scan(
			&s.UserID, &s.StudentName, &s.StudentEmail, &s.ClassName, &s.ExtraMinutes, &s.Status, &s.StartedAt, &s.SubmittedAt,
			&s.CheatCount, &s.Cheated, &s.LastHeartbeatAt, &s.IPAddress, &s.UserAgent, &s.AttemptsCount,
			&s.TotalScore, &s.Percentage, &s.IsPassed, &s.TotalEssays, &s.UngradedEssays,
		)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		submissions = append(submissions, s)
	}

	return c.JSON(http.StatusOK, submissions)
}

// GET /api/v1/exams/proctor/audit-logs
func (h *ExamHandler) ListProctorAuditLogs(c echo.Context) error {
	ctx := c.Request().Context()
	role, _ := c.Get("role").(string)
	if role != "teacher" && role != "admin" && role != "super_admin" {
		return echo.NewHTTPError(http.StatusForbidden, "only proctors can access audit logs")
	}

	rows, err := h.db.Query(ctx, `
		SELECT a.id, u.email, u.name, e.title as exam_title, a.event_type, a.event_data::text, a.occurred_at
		FROM audit_logs a
		JOIN users u ON a.user_id = u.id
		JOIN exams e ON a.exam_id = e.id
		WHERE $1 = '' OR e.created_by::text = $1
		ORDER BY a.occurred_at DESC
		LIMIT 50
	`, ownerFilter(c))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	type ProctorAuditLog struct {
		ID         string    `json:"id"`
		Email      string    `json:"email"`
		Name       string    `json:"name"`
		ExamTitle  string    `json:"exam_title"`
		EventType  string    `json:"event_type"`
		Event      string    `json:"event"`
		Time       string    `json:"time"`
		Type       string    `json:"type"`
		OccurredAt time.Time `json:"occurred_at"`
	}

	logs := []ProctorAuditLog{}
	for rows.Next() {
		var l ProctorAuditLog
		var occurredAt time.Time
		var rawData string
		err := rows.Scan(
			&l.ID, &l.Email, &l.Name, &l.ExamTitle, &l.EventType, &rawData, &occurredAt,
		)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		l.OccurredAt = occurredAt
		l.Time = occurredAt.Format("15:04:05")
		l.Type = "warning"
		if l.EventType == "reopened" || l.EventType == "force_submit" || l.EventType == "extra_time" {
			l.Type = "info"
		}

		// Extract message from rawData
		var parsedData map[string]any
		if err := json.Unmarshal([]byte(rawData), &parsedData); err == nil {
			if msg, ok := parsedData["message"].(string); ok {
				l.Event = msg
			} else {
				l.Event = rawData
			}
		} else {
			if len(rawData) > 1 && rawData[0] == '"' && rawData[len(rawData)-1] == '"' {
				l.Event = rawData[1 : len(rawData)-1]
			} else {
				l.Event = rawData
			}
		}

		logs = append(logs, l)
	}

	return c.JSON(http.StatusOK, logs)
}
