-- name: GetExam :one
SELECT * FROM exams WHERE id = $1;

-- name: ListExams :many
SELECT * FROM exams ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CreateExam :one
INSERT INTO exams (title, description, duration, created_by)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateExam :one
UPDATE exams SET title = $2, description = $3, duration = $4, updated_at = NOW()
WHERE id = $1 RETURNING *;

-- name: DeleteExam :exec
DELETE FROM exams WHERE id = $1;

-- name: GetQuestionsByExam :many
SELECT * FROM questions WHERE exam_id = $1 ORDER BY sort_order;

-- name: GetExamWithQuestions :many
SELECT e.*, q.id as question_id, q.type, q.content, q.points, q.sort_order
FROM exams e
LEFT JOIN questions q ON q.exam_id = e.id
WHERE e.id = $1
ORDER BY q.sort_order;
