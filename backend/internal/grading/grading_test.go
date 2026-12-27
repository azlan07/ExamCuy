package grading

import "testing"

func TestScore(t *testing.T) {
	choice := map[string]bool{"a": true, "b": false, "c": true, "d": false}
	pairs := map[string]string{"L1": "R1", "L2": "R2"}
	for _, tc := range []struct {
		name, kind, answer string
		options            map[string]bool
		want               int
	}{
		{"one choice right", "multiple_choice", `"a"`, map[string]bool{"a": true, "b": false}, 4},
		{"one choice wrong", "multiple_choice", `"b"`, map[string]bool{"a": true, "b": false}, 0},
		{"one choice unknown", "multiple_choice", `""`, map[string]bool{"a": true}, 0},
		{"any accepted key", "short_answer", `" DKI  "`, map[string]bool{"jakarta": true, "dki": true}, 4},
		{"empty short answer", "short_answer", `""`, map[string]bool{"": false}, 0},
		{"all keys", "multiple_response", `["c","a"]`, choice, 4},
		{"half the keys", "multiple_response", `["a"]`, choice, 2},
		{"wrong cancels right", "multiple_response", `["a","b"]`, choice, 0},
		{"everything ticked", "multiple_response", `["a","b","c","d"]`, choice, 0},
		{"repeated pick counts once", "multiple_response", `["a","a","a"]`, choice, 2},
		{"not a list", "multiple_response", `"a"`, choice, 0},
		{"all statements", "true_false", `{"a":true,"b":false,"c":true,"d":false}`, choice, 4},
		{"unanswered is not false", "true_false", `{"a":true}`, choice, 1},
		{"no statements", "true_false", `{}`, nil, 0},
		{"half the pairs", "matching", `{"L1":"R1","L2":"R1"}`, nil, 2},
	} {
		if got := score(question{kind: tc.kind, points: 4, options: tc.options, pairs: pairs}, tc.answer); got != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, got, tc.want)
		}
	}
}
