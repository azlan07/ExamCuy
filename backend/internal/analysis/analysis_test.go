package analysis

import "testing"

func TestAnalyze(t *testing.T) {
	questions := []Question{{"easy", 2}, {"good", 2}, {"reversed", 2}, {"essay", 2}}
	s := func(values ...int) Attempt {
		a := Attempt{}
		for _, v := range values {
			if v < 0 {
				a.Scores = append(a.Scores, nil)
				continue
			}
			a.Scores = append(a.Scores, &v)
		}
		return a
	}
	// Best student first. "good" separates them, "reversed" is only solved by the weakest.
	r := Analyze(questions, []Attempt{s(2, 2, 0, 2), s(2, 2, 0, 1), s(2, 0, 0, -1), s(2, 0, 2, 0)})

	check := func(name string, got *float64, want float64) {
		t.Helper()
		if got == nil || *got != want {
			t.Errorf("%s: got %v want %v", name, got, want)
		}
	}
	check("easy p", r.Items[0].Difficulty, 1)
	check("easy d", r.Items[0].Discrimination, 0)
	check("good p", r.Items[1].Difficulty, 0.5)
	check("good d", r.Items[1].Discrimination, 1)
	check("reversed d", r.Items[2].Discrimination, 0) // lowest total is student 3, who also failed it
	check("essay p skips ungraded", r.Items[3].Difficulty, 0.5)
	if r.Items[3].Graded != 3 || r.Reliability != nil {
		t.Errorf("graded=%d reliability=%v", r.Items[3].Graded, r.Reliability)
	}

	// Two identical questions are perfectly consistent.
	check("alpha", Analyze(questions[:2], []Attempt{s(2, 2), s(0, 0), s(2, 2)}).Reliability, 1)

	for _, attempts := range [][]Attempt{nil, {s(1, 1, 1, 1)}} {
		if r := Analyze(questions, attempts); r.Items[0].Discrimination != nil || r.Reliability != nil {
			t.Errorf("%d attempts: %+v", len(attempts), r)
		}
	}
}
