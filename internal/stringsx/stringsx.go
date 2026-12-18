// Package stringsx contains string helpers with explicit Unicode semantics.
package stringsx

// Clip returns at most max Unicode code points (runes) from a valid UTF-8 string.
// A negative max is treated as zero. Runes are not grapheme clusters:
// a combining mark or a multi-code-point emoji can span several runes.
func Clip(s string, max int) string {
	if max < 0 {
		max = 0
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
