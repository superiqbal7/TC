package service

import (
	"regexp"
	"strings"
)

var nonSlugCharacters = regexp.MustCompile(`[^a-z0-9\s-]`)

func generateSlug(name string) string {
	normalized := strings.ToLower(strings.TrimSpace(name))
	normalized = nonSlugCharacters.ReplaceAllString(normalized, "")
	normalized = strings.Join(strings.Fields(normalized), "-")
	normalized = strings.Trim(normalized, "-")

	return normalized
}
