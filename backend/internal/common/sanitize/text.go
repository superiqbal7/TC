package sanitize

import (
	"regexp"
	"strings"
)

var (
	htmlTagPattern      = regexp.MustCompile(`(?s)<[^>]*>`)
	controlCharsPattern = regexp.MustCompile(`[\x00-\x08\x0B\x0C\x0E-\x1F\x7F]`)
)

// PlainText strips HTML tags and control characters from user-provided text.
func PlainText(value string) string {
	trimmed := strings.TrimSpace(value)
	withoutTags := htmlTagPattern.ReplaceAllString(trimmed, "")
	withoutControls := controlCharsPattern.ReplaceAllString(withoutTags, "")

	return strings.TrimSpace(withoutControls)
}
