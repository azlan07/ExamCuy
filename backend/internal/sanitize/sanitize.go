// Package sanitize cleans teacher-authored rich text before it reaches {@html}.
package sanitize

import (
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var policy = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	// Listening questions: only files uploaded to this server, and always with visible controls.
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^/api/media/[a-f0-9]{32}\.(mp3|ogg|wav|m4a)$`)).OnElements("audio")
	p.AllowAttrs("controls").Matching(regexp.MustCompile(`^(controls|true)?$`)).OnElements("audio")
	return p
}()

// HTML sanitizes markup. Text without "<" cannot form a tag and is returned
// untouched, so plain answers like "Tom's A & B" are not entity-encoded.
func HTML(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	return policy.Sanitize(s)
}
