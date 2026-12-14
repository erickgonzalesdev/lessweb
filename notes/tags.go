package notes

import "strings"

// ParseTags splits a tag field on commas and whitespace, lowercases each tag,
// strips a leading #, and keeps at most five tags that match [a-z0-9][a-z0-9-]{0,23}.
func ParseTags(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n' || r == '\t'
	})
	out := make([]string, 0, len(fields))
	seen := map[string]bool{}
	for _, f := range fields {
		f = strings.ToLower(strings.Trim(f, "#"))
		if !tagOK(f) || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
		if len(out) == 5 {
			break
		}
	}
	return out
}

func tagOK(s string) bool {
	if s == "" || len(s) > 24 {
		return false
	}
	for i, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		case r == '-' && i > 0:
		default:
			return false
		}
	}
	return true
}

// SafeNext returns next when it is a same-site path, and "/" otherwise.
func SafeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.Contains(next, "://") || strings.ContainsAny(next, "\\\r\n") {
		return "/"
	}
	return next
}
