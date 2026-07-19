package aseprite

import "testing"

func TestNormalizeLineEndings(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"windows endings", "Layer deleted successfully\r\n", "Layer deleted successfully\n"},
		{"multi-line windows", "line1\r\nline2\r\n", "line1\nline2\n"},
		{"unix endings unchanged", "line1\nline2\n", "line1\nline2\n"},
		{"empty", "", ""},
		{"no trailing newline", "abc", "abc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeLineEndings(tt.in); got != tt.want {
				t.Errorf("normalizeLineEndings(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
