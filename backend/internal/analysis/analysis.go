// Package analysis computes classical item statistics: how hard each question was and
// whether strong students did better on it than weak ones.
package analysis

import (
	"math"
	"slices"
)

type Question struct {
	ID     string
	Points int
}

// Attempt is one finished student. Scores[i] belongs to questions[i]; nil means not graded yet.
type Attempt struct {
	Scores []*int
}

type Item struct {
	QuestionID string `json:"question_id"`
	Graded     int    `json:"graded"`
	// Average share of the points, 0 (nobody) to 1 (everybody).
	Difficulty *float64 `json:"difficulty"`
	// Difficulty in the top 27% minus the bottom 27%. Negative: weak students did better.
	Discrimination *float64 `json:"discrimination"`
}

type Report struct {
	Students int `json:"students"`
	// Cronbach's alpha: do the questions measure the same thing? nil when it cannot be computed.
	Reliability *float64 `json:"reliability"`
	Items       []Item   `json:"items"`
	// Upper[i], Lower[i]: whether attempt i is in the top or bottom group.
	Upper, Lower []bool `json:"-"`
}

func round(v float64) *float64 {
	v = math.Round(v*100) / 100
	return &v
}

func Analyze(questions []Question, attempts []Attempt) Report {
	n := len(attempts)
	r := Report{Students: n, Items: make([]Item, len(questions)), Upper: make([]bool, n), Lower: make([]bool, n)}

	totals := make([]float64, n)
	order := make([]int, n)
	for i, a := range attempts {
		order[i] = i
		for _, s := range a.Scores {
			if s != nil {
				totals[i] += float64(*s)
			}
		}
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case totals[a] > totals[b]:
			return -1
		case totals[a] < totals[b]:
			return 1
		}
		return 0
	})
	// 27% on each side is the usual split; it needs at least one student per side.
	group := int(math.Round(float64(n) * 0.27))
	if group == 0 && n >= 2 {
		group = 1
	}
	for i := range group {
		r.Upper[order[i]], r.Lower[order[n-1-i]] = true, true
	}

	for i, q := range questions {
		item := Item{QuestionID: q.ID}
		var all, upper, lower mean
		for j, a := range attempts {
			if a.Scores[i] == nil || q.Points <= 0 {
				continue
			}
			share := float64(*a.Scores[i]) / float64(q.Points)
			item.Graded++
			all.add(share)
			if r.Upper[j] {
				upper.add(share)
			}
			if r.Lower[j] {
				lower.add(share)
			}
		}
		if all.n > 0 {
			item.Difficulty = round(all.value())
		}
		if upper.n > 0 && lower.n > 0 {
			item.Discrimination = round(upper.value() - lower.value())
		}
		r.Items[i] = item
	}
	r.Reliability = alpha(questions, attempts, totals)
	return r
}

type mean struct {
	sum float64
	n   int
}

func (m *mean) add(v float64)  { m.sum += v; m.n++ }
func (m *mean) value() float64 { return m.sum / float64(m.n) }

func variance(values []float64) float64 {
	var m mean
	for _, v := range values {
		m.add(v)
	}
	sum := 0.0
	for _, v := range values {
		sum += (v - m.value()) * (v - m.value())
	}
	return sum / float64(len(values))
}

func alpha(questions []Question, attempts []Attempt, totals []float64) *float64 {
	k := len(questions)
	if k < 2 || len(attempts) < 2 {
		return nil
	}
	items := 0.0
	for i := range questions {
		column := make([]float64, len(attempts))
		for j, a := range attempts {
			if a.Scores[i] == nil {
				return nil // an ungraded essay would look like a wrong answer
			}
			column[j] = float64(*a.Scores[i])
		}
		items += variance(column)
	}
	total := variance(totals)
	if total == 0 {
		return nil
	}
	return round(float64(k) / float64(k-1) * (1 - items/total))
}
