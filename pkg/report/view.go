package report

import (
	"fmt"
	"strings"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

// View names accepted by ParseView.
const (
	viewModules      = "modules"
	viewArchitecture = "architecture"
)

// ParseView converts the name of a diagram view to a diagram.View. The empty
// string is the default view, modules.
func ParseView(s string) (diagram.View, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", viewModules:
		return diagram.ViewModules, nil
	case viewArchitecture:
		return diagram.ViewArchitecture, nil
	default:
		return diagram.ViewModules, fmt.Errorf("invalid view: %s (supported: %s, %s)", s, viewModules, viewArchitecture)
	}
}
