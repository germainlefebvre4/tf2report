package diagram

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDisplayValue(t *testing.T) {
	long := strings.Repeat("a", 60)
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"string", "t3.micro", `"t3.micro"`},
		{"empty string", "", `""`},
		{"control characters", "a\nb\tc\x07d", `"a b c d"`},
		{"cut at 40", long, `"` + strings.Repeat("a", 40) + `…"`},
		{"exactly 40", strings.Repeat("a", 40), `"` + strings.Repeat("a", 40) + `"`},
		{"multi-byte not cut in the middle", strings.Repeat("é", 50), `"` + strings.Repeat("é", 40) + `…"`},
		{"integer", 8.0, "8"},
		{"integer 20", 20.0, "20"},
		{"fraction", 0.5, "0.5"},
		{"large", 1000000.0, "1000000"},
		{"true", true, "true"},
		{"false", false, "false"},
		{"null", nil, "null"},
		{"one item", []interface{}{1.0}, "[1 item]"},
		{"three items", []interface{}{1.0, 2.0, 3.0}, "[3 items]"},
		{"zero items", []interface{}{}, "[0 items]"},
		{"one key", map[string]interface{}{"a": 1.0}, "{1 key}"},
		{"four keys", map[string]interface{}{"a": 1.0, "b": 2.0, "c": 3.0, "d": 4.0}, "{4 keys}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := displayValue(tt.in)
			if got != tt.want {
				t.Errorf("displayValue() = %q, want %q", got, tt.want)
			}
			if !utf8.ValidString(got) || strings.ContainsAny(got, "\n\r\t") {
				t.Errorf("displayValue() = %q is not a clean single line", got)
			}
		})
	}
}

func TestDisplayValue_CompositeNeverExpanded(t *testing.T) {
	got := displayValue(map[string]interface{}{"secret": "SYNTHETIC-SECRET-X"})
	if strings.Contains(got, "SYNTHETIC") {
		t.Errorf("composite content leaked: %q", got)
	}
}
