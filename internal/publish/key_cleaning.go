package publish

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// CleanS3Key replaces characters that are not in the allowed set with '_' and
// truncates to 128 runes, mirroring com.pennsieve.models.Utilities.cleanS3Key.
//
// Allowed characters: any Unicode letter, any Unicode digit, and any of
// `()*_-'.!`. A single `.` becomes `%2E` and `..` becomes `%2E%2E`.
func CleanS3Key(key string) string {
	switch key {
	case ".":
		return "%2E"
	case "..":
		return "%2E%2E"
	}

	var b strings.Builder
	b.Grow(len(key))
	count := 0
	for _, r := range key {
		if isAllowedS3Rune(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
		count++
		if count == 128 {
			break
		}
	}
	out := b.String()
	// Re-truncate to 128 runes if we overshot via multi-byte runes; safer to
	// re-walk.
	if utf8.RuneCountInString(out) > 128 {
		runes := []rune(out)
		out = string(runes[:128])
	}
	return out
}

func isAllowedS3Rune(r rune) bool {
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return true
	}
	switch r {
	case '(', ')', '*', '_', '-', '\'', '.', '!':
		return true
	}
	return false
}
