package handler

import (
	"encoding/json"
	"net/http"

	"exam-backend/internal/analysis"
	"exam-backend/internal/sanitize"

	"github.com/labstack/echo/v4"
)

type optionStat struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
	Picked    int    `json:"picked"`
	Upper     int    `json:"upper"`
	Lower     int    `json:"lower"`
}

type itemReport struct {
	analysis.Item
	Number  int           `json:"number"`
	Type    string        `json:"type"`
	Content string        `json:"content"`
	Points  int           `json:"points"`
	Blank   int           `json:"blank"`
	Options []*optionStat `json:"options"`
}

// picks lists the options an answer chose; for true_false, the statements called true.
func picks(kind, answer string) []string {
	switch kind {
	case "multiple_choice":
		var id string
		if json.Unmarshal([]byte(answer), &id) == nil {
			return []string{id}
		}
	case "multiple_response":
		var ids []string
		_ = json.Unmarshal([]byte(answer), &ids)
		return ids
	case "true_false":
		var said map[string]bool
		_ = json.Unmarshal([]byte(answer), &said)
		ids := []string{}
		for id, yes := range said {
			if yes {
				ids = append(ids, id)
			}
		}
		return ids
	}
	return nil
}

// GET /api/v1/exams/:id/analysis covers finished attempts; closed-for-cheating ones would distort it.
func (h *ExamHandler) Analysis(c echo.Context) error {
	ctx := c.Request().Context()
	id := c.Param("id")
	fail := func(err error) error { return echo.NewHTTPError(http.StatusInternalServerError, err.Error()) }

	items := []*itemReport{}
	index := map[string]int{}
	rows, err := h.db.Query(ctx, `SELECT q.id::text, q.type, q.content, COALESCE(eq.points, q.default_points)
		FROM exam_questions eq JOIN question_bank q ON q.id = eq.question_id WHERE eq.exam_id::text = $1 ORDER BY eq.sort_order`, id)
	if err != nil {
		return fail(err)
	}
	questions := []analysis.Question{}
	for rows.Next() {
		it := &itemReport{Number: len(items) + 1, Options: []*optionStat{}}
		var qID string
		if err := rows.Scan(&qID, &it.Type, &it.Content, &it.Points); err != nil {
			rows.Close()
			return fail(err)
		}
		it.Content = sanitize.HTML(it.Content)
		index[qID] = len(items)
		items = append(items, it)
		questions = append(questions, analysis.Question{ID: qID, Points: it.Points})
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}

	options := map[string]*optionStat{}
	rows, err = h.db.Query(ctx, `SELECT o.question_id::text, o.id::text, o.label, o.text, o.is_correct FROM options o
		JOIN exam_questions eq ON eq.question_id = o.question_id JOIN question_bank q ON q.id = o.question_id
		WHERE eq.exam_id::text = $1 AND q.type <> 'short_answer' ORDER BY o.sort_order`, id)
	if err != nil {
		return fail(err)
	}
	for rows.Next() {
		var qID string
		o := &optionStat{}
		if err := rows.Scan(&qID, &o.ID, &o.Label, &o.Text, &o.IsCorrect); err != nil {
			rows.Close()
			return fail(err)
		}
		o.Text = sanitize.HTML(o.Text)
		options[o.ID] = o
		items[index[qID]].Options = append(items[index[qID]].Options, o)
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}

	// One row per student and question; a question without an answer row scores zero.
	rows, err = h.db.Query(ctx, `SELECT p.user_id::text, eq.question_id::text, COALESCE(sa.answer_data::text, ''), sa.score,
			sa.id IS NOT NULL AND `+AnsweredSQL+`
		FROM exam_participants p JOIN exam_questions eq ON eq.exam_id = p.exam_id
		LEFT JOIN student_answers sa ON sa.exam_id = p.exam_id AND sa.user_id = p.user_id AND sa.question_id = eq.question_id
		WHERE p.exam_id::text = $1 AND p.status IN ('submitted', 'graded') AND NOT p.cheated
		ORDER BY p.user_id`, id)
	if err != nil {
		return fail(err)
	}
	attempts := []analysis.Attempt{}
	answers := [][]string{} // per attempt, per question
	last := ""
	for rows.Next() {
		var userID, qID, answer string
		var score *int
		var answered bool
		if err := rows.Scan(&userID, &qID, &answer, &score, &answered); err != nil {
			rows.Close()
			return fail(err)
		}
		if userID != last {
			last = userID
			attempts = append(attempts, analysis.Attempt{Scores: make([]*int, len(items))})
			answers = append(answers, make([]string, len(items)))
		}
		q, zero := index[qID], 0
		if !answered {
			items[q].Blank++
			score, answer = &zero, ""
		}
		attempts[len(attempts)-1].Scores[q] = score
		answers[len(answers)-1][q] = answer
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}

	report := analysis.Analyze(questions, attempts)
	for i, it := range items {
		it.Item = report.Items[i]
		for a := range answers {
			for _, optionID := range picks(it.Type, answers[a][i]) {
				o := options[optionID]
				if o == nil {
					continue
				}
				o.Picked++
				if report.Upper[a] {
					o.Upper++
				}
				if report.Lower[a] {
					o.Lower++
				}
			}
		}
	}
	return c.JSON(http.StatusOK, map[string]any{"students": report.Students, "reliability": report.Reliability, "items": items})
}
