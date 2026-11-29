package diagram

import "testing"

func TestReasonWords(t *testing.T) {
	tests := []struct{ in, want string }{
		{"replace_because_tainted", "the resource is tainted"},
		{"replace_because_cannot_update", "the change cannot be applied in place"},
		{"replace_by_request", "the replacement was requested"},
		{"replace_by_triggers", "a replacement trigger changed"},
		{"replace_because_new_thing", "replace because new thing"},
		{"", "the plan gives no reason"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := reasonWords(tt.in); got != tt.want {
				t.Errorf("reasonWords(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
