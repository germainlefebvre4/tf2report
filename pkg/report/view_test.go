package report

import (
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

func TestParseView(t *testing.T) {
	tests := []struct {
		in      string
		want    diagram.View
		wantErr string
	}{
		{"", diagram.ViewModules, ""},
		{"modules", diagram.ViewModules, ""},
		{"architecture", diagram.ViewArchitecture, ""},
		{"Architecture", diagram.ViewArchitecture, ""},
		{"isometric", diagram.ViewModules, "invalid view: isometric (supported: modules, architecture)"},
		{"module", diagram.ViewModules, "invalid view: module (supported: modules, architecture)"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := ParseView(tt.in)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("ParseView(%q) = %v, %v; want %v", tt.in, got, err, tt.want)
			}
		})
	}
}
