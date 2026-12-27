// Package grading is the single path that finishes and scores an attempt,
// shared by manual submit, the deadline monitor, force submit and essay scoring.
package grading

import (
	"context"
	"encoding/json"
	"html"
	"math"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Grace is how long after the deadline a submit or autosave is still accepted.
const Grace = "30 seconds"

// Finalize marks a started attempt as submitted and scores it. It is a no-op
// (false) when the attempt is not in 'started', so concurrent callers are safe.
func Finalize(ctx context.Context, tx pgx.Tx, examID, userID string) (bool, error) {
	tag, err := tx.Exec(ctx, `UPDATE exam_participants SET status = 'submitted', submitted_at = NOW()
		WHERE exam_id = $1 AND user_id = $2 AND status = 'started'`, examID, userID)
	if err != nil || tag.RowsAffected() == 0 {
		return false, err
	}
	_, err = Grade(ctx, tx, examID, userID)
	return true, err
}

type Result struct {
	TotalScore int     `json:"total_score"`
	MaxGrade   int     `json:"max_grade"`
	Percentage float64 `json:"percentage"`
	IsPassed   bool    `json:"is_passed"`
}

// Scale converts raw points to the exam's grade scale. KKM is a percentage.
func Scale(raw, maxRaw, maxGrade, passing int) Result {
	r := Result{MaxGrade: maxGrade}
	if maxRaw > 0 {
		ratio := math.Min(float64(raw)/float64(maxRaw), 1)
		r.Percentage = math.Round(ratio*10000) / 100
		r.TotalScore = int(math.Round(ratio * float64(maxGrade)))
	}
	r.IsPassed = r.Percentage >= float64(passing)
	return r
}

type question struct {
	kind   string
	points int
	// Option id to "is this option (or statement) correct"; short_answer: accepted text, normalized.
	options map[string]bool
	pairs   map[string]string
}

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(html.UnescapeString(s)))
}

func score(q question, answer string) int {
	var text string
	if json.Unmarshal([]byte(answer), &text) != nil {
		text = answer
	}
	switch q.kind {
	case "multiple_choice":
		if q.options[text] {
			return q.points
		}
	case "short_answer":
		if q.options[normalize(text)] {
			return q.points
		}
	case "multiple_response":
		var picked []string
		if json.Unmarshal([]byte(answer), &picked) != nil {
			return 0
		}
		slices.Sort(picked)
		// A wrong pick cancels a right one, so ticking everything earns nothing extra.
		net, keys := 0, 0
		for _, id := range slices.Compact(picked) {
			if q.options[id] {
				net++
			} else {
				net--
			}
		}
		for _, correct := range q.options {
			if correct {
				keys++
			}
		}
		if net <= 0 || keys == 0 {
			return 0
		}
		return q.points * net / keys
	case "true_false":
		var got map[string]bool
		if json.Unmarshal([]byte(answer), &got) != nil || len(q.options) == 0 {
			return 0
		}
		right := 0
		for id, correct := range q.options {
			if said, ok := got[id]; ok && said == correct {
				right++
			}
		}
		return q.points * right / len(q.options)
	case "matching":
		var got map[string]string
		if json.Unmarshal([]byte(answer), &got) != nil || len(q.pairs) == 0 {
			return 0
		}
		correct := 0
		for left, right := range q.pairs {
			if got[left] == right {
				correct++
			}
		}
		return q.points * correct / len(q.pairs)
	}
	return 0
}

// Grade scores every objective answer, keeps manual essay scores, and upserts exam_results.
func Grade(ctx context.Context, tx pgx.Tx, examID, userID string) (Result, error) {
	var none Result
	questions := map[string]*question{}
	maxRaw := 0

	rows, err := tx.Query(ctx, `SELECT q.id, q.type, COALESCE(eq.points, q.default_points)
		FROM exam_questions eq JOIN question_bank q ON q.id = eq.question_id WHERE eq.exam_id = $1`, examID)
	if err != nil {
		return none, err
	}
	for rows.Next() {
		var id string
		q := &question{options: map[string]bool{}, pairs: map[string]string{}}
		if err := rows.Scan(&id, &q.kind, &q.points); err != nil {
			rows.Close()
			return none, err
		}
		questions[id] = q
		maxRaw += q.points
	}
	if err := rows.Err(); err != nil {
		return none, err
	}

	rows, err = tx.Query(ctx, `SELECT o.question_id, o.id::text, o.text, o.is_correct FROM options o
		JOIN exam_questions eq ON eq.question_id = o.question_id WHERE eq.exam_id = $1`, examID)
	if err != nil {
		return none, err
	}
	for rows.Next() {
		var qID, optID, text string
		var correct bool
		if err := rows.Scan(&qID, &optID, &text, &correct); err != nil {
			rows.Close()
			return none, err
		}
		if q := questions[qID]; q != nil {
			if q.kind == "short_answer" {
				optID = normalize(text)
			}
			q.options[optID] = correct && optID != ""
		}
	}
	if err := rows.Err(); err != nil {
		return none, err
	}

	rows, err = tx.Query(ctx, `SELECT m.question_id, m.left_text, m.right_text FROM match_pairs m
		JOIN exam_questions eq ON eq.question_id = m.question_id WHERE eq.exam_id = $1`, examID)
	if err != nil {
		return none, err
	}
	for rows.Next() {
		var qID, left, right string
		if err := rows.Scan(&qID, &left, &right); err != nil {
			rows.Close()
			return none, err
		}
		if q := questions[qID]; q != nil {
			q.pairs[left] = right
		}
	}
	if err := rows.Err(); err != nil {
		return none, err
	}

	type answer struct {
		id, qID, data string
		score         *int
		manual        bool
	}
	var answers []answer
	rows, err = tx.Query(ctx, `SELECT id, question_id, COALESCE(answer_data::text, ''), score, manual
		FROM student_answers WHERE exam_id = $1 AND user_id = $2`, examID, userID)
	if err != nil {
		return none, err
	}
	for rows.Next() {
		var a answer
		if err := rows.Scan(&a.id, &a.qID, &a.data, &a.score, &a.manual); err != nil {
			rows.Close()
			return none, err
		}
		answers = append(answers, a)
	}
	if err := rows.Err(); err != nil {
		return none, err
	}

	raw := 0
	for _, a := range answers {
		q := questions[a.qID]
		if q == nil {
			continue
		}
		if a.manual || q.kind == "essay" {
			if a.score != nil {
				raw += *a.score
			}
			continue
		}
		s := score(*q, a.data)
		raw += s
		if _, err := tx.Exec(ctx, "UPDATE student_answers SET score = $1, is_correct = $2 WHERE id = $3", s, q.points > 0 && s == q.points, a.id); err != nil {
			return none, err
		}
	}

	var passing, maxGrade int
	var published bool
	if err := tx.QueryRow(ctx, `SELECT passing_score, max_grade,
		EXISTS(SELECT 1 FROM exam_results WHERE exam_id = $1 AND is_published)
		FROM exams WHERE id = $1`, examID).Scan(&passing, &maxGrade, &published); err != nil {
		return none, err
	}
	r := Scale(raw, maxRaw, maxGrade, passing)
	_, err = tx.Exec(ctx, `INSERT INTO exam_results (exam_id, user_id, total_score, percentage, is_passed, is_published)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (exam_id, user_id) DO UPDATE
		SET total_score = $3, percentage = $4, is_passed = $5, is_published = EXCLUDED.is_published`,
		examID, userID, r.TotalScore, r.Percentage, r.IsPassed, published)
	return r, err
}
