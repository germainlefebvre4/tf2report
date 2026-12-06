package config

import "github.com/germainlefebvre4/tf2report/pkg/terraform"

// Config represents the application configuration.
type Config struct {
	TerraformPlanPath string  `mapstructure:"terraform_plan_path"`
	OutputFormat      string  `mapstructure:"output_format"`
	DiagramView       string  `mapstructure:"diagram_view"`
	Filters           Filters `mapstructure:"filters"`
	Verbosity         string  `mapstructure:"verbosity"`

	// Isometric style of the svg diagram. Plain strings, ints and bools: the
	// accepted values are checked by pkg/report, so that pkg/config stays free of it.
	DiagramStyle      string `mapstructure:"diagram_style"`
	DiagramGrid       bool   `mapstructure:"diagram_grid"`
	DiagramLabels     bool   `mapstructure:"diagram_labels"`
	DiagramArrowWidth int    `mapstructure:"diagram_arrow_width"`
	DiagramWidth      int    `mapstructure:"diagram_width"`
	DiagramHeight     int    `mapstructure:"diagram_height"`
	DiagramBackground string `mapstructure:"diagram_background"`

	// DiagramViewSet is true when the view was given explicitly, in the
	// configuration file or in TF2REPORT_DIAGRAM_VIEW (the command line sets it
	// too). It is computed, not read from a key: the default view is "modules",
	// so the resolved value alone cannot tell a default from a choice.
	DiagramViewSet bool `mapstructure:"-"`
}

// Filters contains filtering options for resources.
type Filters struct {
	ResourceTypes []string `mapstructure:"resource_types"`
	Actions       []string `mapstructure:"actions"`
}

// NewConfig creates a Config with default values.
func NewConfig() *Config {
	return &Config{
		TerraformPlanPath: "terraform.tfplan.json",
		OutputFormat:      "markdown",
		DiagramView:       "modules",
		Verbosity:         "info",
		DiagramStyle:      "flat",
		DiagramGrid:       true,
		DiagramLabels:     true,
		DiagramArrowWidth: 2,
		DiagramBackground: "light",
		Filters: Filters{
			ResourceTypes: []string{},
			Actions:       []string{},
		},
	}
}

// GetActionTypes converts string actions to ActionType slice.
func (f *Filters) GetActionTypes() []terraform.ActionType {
	if len(f.Actions) == 0 {
		return []terraform.ActionType{}
	}

	actions := make([]terraform.ActionType, 0, len(f.Actions))
	for _, a := range f.Actions {
		actions = append(actions, terraform.ActionType(a))
	}
	return actions
}
