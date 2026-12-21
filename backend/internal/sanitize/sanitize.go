// Package sanitize cleans teacher-authored rich text before it reaches {@html}.
package sanitize

import (
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var policy = bluemonday.UGCPolicy()

// HTML sanitizes markup. Text without "<" cannot form a tag and is returned
// untouched, so plain answers like "Tom's A & B" are not entity-encoded.
func HTML(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	return policy.Sanitize(s)
}
