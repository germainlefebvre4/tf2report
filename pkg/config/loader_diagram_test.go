package config

import (
	"path/filepath"
	"testing"
)

// isoKeys lists every isometric key with the value written in a file, the value
// of the same setting through the environment, and a check on the result.
var isoKeys = []struct {
	name, key, fileValue, envName, envValue string
	check                                   func(*Config) bool
}{
	{"style", "diagram_style", "isometric", "TF2REPORT_DIAGRAM_STYLE", "isometric",
		func(c *Config) bool { return c.DiagramStyle == "isometric" }},
	{"grid", "diagram_grid", "false", "TF2REPORT_DIAGRAM_GRID", "false",
		func(c *Config) bool { return !c.DiagramGrid }},
	{"labels", "diagram_labels", "false", "TF2REPORT_DIAGRAM_LABELS", "false",
		func(c *Config) bool { return !c.DiagramLabels }},
	{"arrow width", "diagram_arrow_width", "4", "TF2REPORT_DIAGRAM_ARROW_WIDTH", "5",
		func(c *Config) bool { return c.DiagramArrowWidth == 4 || c.DiagramArrowWidth == 5 }},
	{"width", "diagram_width", "1600", "TF2REPORT_DIAGRAM_WIDTH", "1600",
		func(c *Config) bool { return c.DiagramWidth == 1600 }},
	{"height", "diagram_height", "900", "TF2REPORT_DIAGRAM_HEIGHT", "900",
		func(c *Config) bool { return c.DiagramHeight == 900 }},
	{"background", "diagram_background", "dark", "TF2REPORT_DIAGRAM_BACKGROUND", "dark",
		func(c *Config) bool { return c.DiagramBackground == "dark" }},
}

func TestLoader_Load_diagramIsoDefaults(t *testing.T) {
	isolate(t)

	cfg, err := NewLoader().Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DiagramStyle != "flat" || !cfg.DiagramGrid || !cfg.DiagramLabels || cfg.DiagramArrowWidth != 2 ||
		cfg.DiagramWidth != 0 || cfg.DiagramHeight != 0 || cfg.DiagramBackground != "light" {
		t.Errorf("defaults = %+v", cfg)
	}
}

func TestLoader_Load_diagramIsoFromFileAndEnvironment(t *testing.T) {
	for _, tc := range isoKeys {
		t.Run(tc.name+" from a file", func(t *testing.T) {
			workDir, _ := isolate(t)
			path := filepath.Join(workDir, "tf2report.yaml")
			writeFile(t, path, tc.key+": "+tc.fileValue+"\n")

			cfg, err := NewLoader().Load(path)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if !tc.check(cfg) {
				t.Errorf("%s not read from the file: %+v", tc.key, cfg)
			}
		})
		t.Run(tc.name+" from the environment", func(t *testing.T) {
			isolate(t)
			t.Setenv(tc.envName, tc.envValue)

			cfg, err := NewLoader().Load("")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if !tc.check(cfg) {
				t.Errorf("%s not read from %s: %+v", tc.key, tc.envName, cfg)
			}
		})
	}

	t.Run("environment over file", func(t *testing.T) {
		workDir, _ := isolate(t)
		writeFile(t, filepath.Join(workDir, "tf2report.yaml"), "diagram_arrow_width: 3\ndiagram_background: dark\n")
		t.Setenv("TF2REPORT_DIAGRAM_ARROW_WIDTH", "6")

		cfg, err := NewLoader().Load("")
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.DiagramArrowWidth != 6 || cfg.DiagramBackground != "dark" {
			t.Errorf("arrow width %d, background %q; want 6 (env over file) and dark (file)", cfg.DiagramArrowWidth, cfg.DiagramBackground)
		}
	})
}

func TestLoader_Load_diagramViewSet(t *testing.T) {
	tests := []struct {
		name string
		file string
		env  string
		want bool
	}{
		{"defaults only", "", "", false},
		{"key in the file", "diagram_view: modules\n", "", true},
		{"variable", "", "modules", true},
		{"only the style is set", "diagram_style: isometric\n", "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			workDir, _ := isolate(t)
			if tc.file != "" {
				writeFile(t, filepath.Join(workDir, "tf2report.yaml"), tc.file)
			}
			if tc.env != "" {
				t.Setenv("TF2REPORT_DIAGRAM_VIEW", tc.env)
			}

			cfg, err := NewLoader().Load("")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.DiagramViewSet != tc.want {
				t.Errorf("DiagramViewSet = %v, want %v", cfg.DiagramViewSet, tc.want)
			}
		})
	}
}
