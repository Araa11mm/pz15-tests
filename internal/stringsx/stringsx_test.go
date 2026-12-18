package stringsx_test

import (
	"testing"
	"unicode/utf8"

	"example.com/pz15-tests/internal/stringsx"
	"github.com/stretchr/testify/assert"
)

func TestClip(t *testing.T) {
	tests := []struct {
		name  string
		input string
		max   int
		want  string
	}{
		{"empty", "", 5, ""},
		{"empty_zero", "", 0, ""},
		{"zero_limit", "hello", 0, ""},
		{"negative_limit", "hello", -1, ""},
		{"equal_length", "hello", 5, "hello"},
		{"larger_limit", "hello", 10, "hello"},
		{"truncate_ascii", "hello", 3, "hel"},
		{"one_character", "abc", 1, "a"},
		{"cyrillic", "Привет", 3, "При"},
		{"emoji", "A🙂Б", 2, "A🙂"},
		{"unicode_equal", "Привет", 6, "Привет"},
		{"unicode_zero", "🙂", 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stringsx.Clip(tt.input, tt.max)
			assert.Equal(t, tt.want, got)
			assert.True(t, utf8.ValidString(got), "Clip must preserve valid UTF-8")
		})
	}
}
