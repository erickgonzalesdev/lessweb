// Package components holds template helpers and HTML fragments.
package components

import "strings"

// Excerpt collapses whitespace and cuts s near limit, on a word boundary when it can.
func Excerpt(s string, limit int) string {
	s = strings.Join(strings.Fields(s), " ")
	if limit <= 0 || len([]rune(s)) <= limit {
		return s
	}
	runes := []rune(s)
	cut := string(runes[:limit])
	if i := strings.LastIndex(cut, " "); i > limit/3 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ") + "…"
}

// ReadingMinutes estimates time at 200 words per minute, with a floor of one.
func ReadingMinutes(s string) int {
	n := len(strings.Fields(s))
	minutes := n / 200
	if minutes < 1 {
		return 1
	}
	return minutes
}

// Paragraphs splits s on blank lines. Lines inside a paragraph become spaces.
// A browser textarea posts CRLF, so those endings are normalized first.
func Paragraphs(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	raw := strings.Split(s, "\n\n")
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		p = strings.Join(strings.Fields(p), " ")
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
