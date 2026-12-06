package main

import (
	"strings"
	"testing"
)

func TestCLI_Style_Isometric(t *testing.T) {
	plan := examplePath(t, "arch-aws.json")

	t.Run("flag", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "isometric"}})
		if res.Code != 0 || res.Stderr != "" {
			t.Fatalf("exit %d, stderr %q", res.Code, res.Stderr)
		}
		assertSVG(t, res.Stdout)
	})
	t.Run("no view means the architecture view", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "isometric"}})
		arch := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "isometric", "--view", "architecture"}})
		if res.Code != 0 || res.Stdout != arch.Stdout {
			t.Errorf("default view and --view architecture must draw the same image (exit %d)", res.Code)
		}
	})
	t.Run("diagram_view architecture in a file", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "isometric", "--config", "c.yaml"},
			Files: map[string]string{"c.yaml": "diagram_view: architecture\n"}})
		if res.Code != 0 {
			t.Fatalf("exit %d: %s", res.Code, res.Stderr)
		}
		assertSVG(t, res.Stdout)
	})
}

func TestCLI_Style_Sources(t *testing.T) {
	plan := examplePath(t, "arch-aws.json")
	flat := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg"}})
	iso := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "isometric"}})
	if flat.Stdout == iso.Stdout {
		t.Fatal("the isometric style must change the image")
	}

	tests := []struct {
		name string
		opts cliOpts
		want string
	}{
		{"file", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--config", "c.yaml"},
			Files: map[string]string{"c.yaml": "diagram_style: isometric\n"}}, iso.Stdout},
		{"environment", cliOpts{Args: []string{"-p", plan, "-f", "svg"}, Env: []string{"TF2REPORT_DIAGRAM_STYLE=isometric"}}, iso.Stdout},
		{"flag over environment", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "flat"},
			Env: []string{"TF2REPORT_DIAGRAM_STYLE=isometric"}}, flat.Stdout},
		{"environment over file", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--config", "c.yaml"},
			Env:   []string{"TF2REPORT_DIAGRAM_STYLE=flat"},
			Files: map[string]string{"c.yaml": "diagram_style: isometric\n"}}, flat.Stdout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := runCLI(t, tt.opts)
			if res.Code != 0 {
				t.Fatalf("exit %d: %s", res.Code, res.Stderr)
			}
			if res.Stdout != tt.want {
				t.Errorf("the style was not taken from the %s", tt.name)
			}
		})
	}
}

func TestCLI_Style_Errors(t *testing.T) {
	plan := examplePath(t, "arch-aws.json")
	tests := []struct {
		name string
		opts cliOpts
		want string
	}{
		{"unknown style, before the plan is read", cliOpts{Args: []string{"-p", "missing.json", "-f", "svg", "--style", "cubist"}},
			"invalid style: cubist (supported: flat, isometric)"},
		{"modules view by flag", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "isometric", "--view", "modules"}},
			"--style isometric is available on the architecture view only (got view modules)"},
		{"modules view by file", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "isometric", "--config", "c.yaml"},
			Files: map[string]string{"c.yaml": "diagram_view: modules\n"}},
			"--style isometric is available on the architecture view only (got view modules)"},
		{"modules view by environment", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "isometric"},
			Env: []string{"TF2REPORT_DIAGRAM_VIEW=modules"}},
			"--style isometric is available on the architecture view only (got view modules)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := runCLI(t, tt.opts)
			if res.Code != 1 || !strings.Contains(res.Stderr, tt.want) {
				t.Errorf("exit %d, stderr %q; want exit 1 with %q", res.Code, res.Stderr, tt.want)
			}
			if res.Stdout != "" {
				t.Errorf("nothing must be written to standard output, got %.40q", res.Stdout)
			}
			if strings.Contains(res.Stderr, "plan file not found") {
				t.Errorf("the style must be checked before the plan file: %q", res.Stderr)
			}
		})
	}
}

func isoArgs(plan string, extra ...string) []string {
	return append([]string{"-p", plan, "-f", "svg", "--style", "isometric"}, extra...)
}

func TestCLI_IsoOptions_ChangeTheOutput(t *testing.T) {
	plan := examplePath(t, "arch-aws.json")
	def := runCLI(t, cliOpts{Args: isoArgs(plan)})
	if def.Code != 0 || def.Stderr != "" {
		t.Fatalf("exit %d, stderr %q", def.Code, def.Stderr)
	}
	tests := []struct {
		name  string
		extra []string
		check func(t *testing.T, out string)
	}{
		{"no grid", []string{"--grid=false"}, func(t *testing.T, out string) {
			if strings.Contains(out, `class="grid"`) {
				t.Error("the grid is still drawn")
			}
		}},
		{"no labels", []string{"--labels=false"}, func(t *testing.T, out string) {
			if strings.Contains(out, `class="label"`) {
				t.Error("block labels are still drawn")
			}
		}},
		{"arrow width", []string{"--arrow-width", "4"}, func(t *testing.T, out string) {
			if !strings.Contains(out, `stroke-width="4" stroke-linejoin="round" marker-end`) {
				t.Error("arrows are not 4 px wide")
			}
		}},
		{"width", []string{"--width", "1600"}, func(t *testing.T, out string) {
			if !strings.Contains(out, ` width="1600" `) {
				t.Error("the width is not 1600")
			}
		}},
		{"height", []string{"--height", "900"}, func(t *testing.T, out string) {
			if !strings.Contains(out, ` height="900" `) {
				t.Error("the height is not 900")
			}
		}},
		{"dark background", []string{"--background", "dark"}, func(t *testing.T, out string) {
			if !strings.Contains(out, `fill="#0d1117"`) {
				t.Error("the background is not dark")
			}
		}},
		{"transparent background", []string{"--background", "transparent"}, func(t *testing.T, out string) {
			if strings.Contains(out, `class="background"`) {
				t.Error("the background is drawn")
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := runCLI(t, cliOpts{Args: isoArgs(plan, tt.extra...)})
			if res.Code != 0 {
				t.Fatalf("exit %d: %s", res.Code, res.Stderr)
			}
			assertSVG(t, res.Stdout)
			if res.Stdout == def.Stdout {
				t.Error("the option changed nothing")
			}
			tt.check(t, res.Stdout)
		})
	}
}

func TestCLI_IsoOptions_InvalidValues(t *testing.T) {
	// Rejected before the plan is read, whatever the format.
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"arrow width", []string{"--arrow-width", "9"}, "invalid --arrow-width: 9 (accepted: 1 to 6)"},
		{"arrow width zero", []string{"--arrow-width", "0"}, "invalid --arrow-width: 0 (accepted: 1 to 6)"},
		{"width", []string{"--width", "100"}, "invalid --width: 100 (accepted: 0, or 320 to 20000)"},
		{"height", []string{"--height", "30000"}, "invalid --height: 30000 (accepted: 0, or 320 to 20000)"},
		{"background", []string{"--background", "pink"}, "invalid --background: pink (accepted: transparent, light, dark)"},
	}
	for _, format := range []string{"svg", "markdown"} {
		for _, tt := range tests {
			t.Run(format+" "+tt.name, func(t *testing.T) {
				args := append([]string{"-p", "does-not-exist.json", "-f", format, "--style", "isometric"}, tt.args...)
				res := runCLI(t, cliOpts{Args: args})
				if res.Code != 1 || !strings.Contains(res.Stderr, tt.want) {
					t.Errorf("exit %d, stderr %q; want exit 1 with %q", res.Code, res.Stderr, tt.want)
				}
				if strings.Contains(res.Stderr, "plan file not found") {
					t.Error("the option must be checked before the plan file")
				}
			})
		}
	}
	t.Run("a valid markdown run with an invalid value in the file", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", examplePath(t, "arch-aws.json"), "-f", "markdown", "--config", "c.yaml"},
			Files: map[string]string{"c.yaml": "diagram_arrow_width: 9\n"}})
		if res.Code != 1 || !strings.Contains(res.Stderr, "invalid --arrow-width: 9 (accepted: 1 to 6)") {
			t.Errorf("exit %d, stderr %q", res.Code, res.Stderr)
		}
	})
}

func TestCLI_IsoOptions_Sources(t *testing.T) {
	plan := examplePath(t, "arch-aws.json")
	file := func(content string) map[string]string { return map[string]string{"c.yaml": content} }
	cfg := []string{"--config", "c.yaml"}
	tests := []struct {
		name string
		opts cliOpts
		want string
	}{
		{"file keys", cliOpts{Args: append(isoArgs(plan), cfg...),
			Files: file("diagram_grid: false\ndiagram_labels: false\ndiagram_arrow_width: 4\ndiagram_width: 1600\ndiagram_background: dark\n")},
			"--grid=false --labels=false --arrow-width 4 --width 1600 --background dark"},
		{"environment", cliOpts{Args: isoArgs(plan), Env: []string{"TF2REPORT_DIAGRAM_GRID=false", "TF2REPORT_DIAGRAM_LABELS=false",
			"TF2REPORT_DIAGRAM_ARROW_WIDTH=4", "TF2REPORT_DIAGRAM_WIDTH=1600", "TF2REPORT_DIAGRAM_BACKGROUND=dark"}},
			"--grid=false --labels=false --arrow-width 4 --width 1600 --background dark"},
		{"height from the file", cliOpts{Args: append(isoArgs(plan), cfg...), Files: file("diagram_height: 900\n")}, "--height 900"},
		{"flag over environment", cliOpts{
			Args: isoArgs(plan, "--arrow-width", "4"), Env: []string{"TF2REPORT_DIAGRAM_ARROW_WIDTH=6"},
		}, "--arrow-width 4"},
		{"environment over file", cliOpts{Args: append(isoArgs(plan), cfg...), Env: []string{"TF2REPORT_DIAGRAM_ARROW_WIDTH=4"},
			Files: file("diagram_arrow_width: 6\n")}, "--arrow-width 4"},
		{"flag over a true key", cliOpts{
			Args: append(isoArgs(plan, "--grid=false"), cfg...), Files: file("diagram_grid: true\n"),
		}, "--grid=false"},
		{"absent flag keeps a false key", cliOpts{Args: append(isoArgs(plan), cfg...), Files: file("diagram_grid: false\n")}, "--grid=false"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runCLI(t, tt.opts)
			if got.Code != 0 {
				t.Fatalf("exit %d: %s", got.Code, got.Stderr)
			}
			wantArgs := isoArgs(plan, strings.Fields(tt.want)...)
			want := runCLI(t, cliOpts{Args: wantArgs})
			if got.Stdout != want.Stdout {
				t.Errorf("the output is not the one of %q", tt.want)
			}
		})
	}
}

func TestCLI_IsoOptions_IgnoredByOtherFormats(t *testing.T) {
	plan := examplePath(t, "arch-aws.json")
	extra := []string{
		"--style", "isometric", "--grid=false", "--labels=false", "--arrow-width", "3",
		"--width", "800", "--height", "600", "--background", "dark",
	}
	for _, format := range []string{"markdown", "text", "json"} {
		t.Run(format, func(t *testing.T) {
			plain := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", format}})
			with := runCLI(t, cliOpts{Args: append([]string{"-p", plan, "-f", format}, extra...)})
			if with.Code != 0 || with.Stdout != plain.Stdout {
				t.Errorf("exit %d; the output changed with the isometric options", with.Code)
			}
			if with.Stderr != "" {
				t.Errorf("stderr %q, want nothing without --verbose", with.Stderr)
			}
			verbose := runCLI(t, cliOpts{Args: append([]string{"-p", plan, "-f", format, "--verbose"}, extra...)})
			if strings.Contains(verbose.Stderr, "--view is ignored") {
				t.Errorf("the style selects the view itself, no --view was given:\n%s", verbose.Stderr)
			}
			for _, name := range []string{"style", "grid", "labels", "arrow-width", "width", "height", "background"} {
				want := "--" + name + " is ignored: it only applies to the svg format"
				if strings.Count(verbose.Stderr, want) != 1 {
					t.Errorf("verbose stderr does not carry %q once:\n%s", want, verbose.Stderr)
				}
			}
		})
	}
	t.Run("an invalid value is never ignored", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "markdown", "--arrow-width", "9"}})
		if res.Code != 1 || !strings.Contains(res.Stderr, "invalid --arrow-width: 9 (accepted: 1 to 6)") {
			t.Errorf("exit %d, stderr %q", res.Code, res.Stderr)
		}
	})
}

func TestCLI_IsoOptions_IgnoredByTheFlatStyle(t *testing.T) {
	plan := examplePath(t, "arch-aws.json")
	plain := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg"}})
	with := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--grid=false", "--arrow-width", "3", "--background", "dark"}})
	if with.Code != 0 || with.Stdout != plain.Stdout || with.Stderr != "" {
		t.Errorf("exit %d, stderr %q; the flat output must not change", with.Code, with.Stderr)
	}
	verbose := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "-v", "--grid=false", "--arrow-width", "3"}})
	for _, name := range []string{"grid", "arrow-width"} {
		if !strings.Contains(verbose.Stderr, "--"+name+" is ignored: it only applies to the isometric style") {
			t.Errorf("no notice for --%s:\n%s", name, verbose.Stderr)
		}
	}
	if strings.Contains(verbose.Stderr, "--labels is ignored") {
		t.Error("a notice for an option that was not given")
	}
}

func TestCLI_IsoWarnings(t *testing.T) {
	plan := examplePath(t, "arch-aws.json")
	res := runCLI(t, cliOpts{Args: isoArgs(plan, "--width", "400")})
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	assertSVG(t, res.Stdout)
	if !strings.Contains(res.Stderr, "isometric image: text is smaller than 10 px at the requested size (scale 0.") {
		t.Errorf("stderr = %q, want the text-size warning without --verbose", res.Stderr)
	}
}

func TestCLI_IsoViewCases(t *testing.T) {
	plan := examplePath(t, "arch-aws.json")
	flatArch := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--view", "architecture"}})
	flatStyle := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--style", "flat", "--view", "architecture"}})
	if flatArch.Code != 0 || flatArch.Stdout != flatStyle.Stdout {
		t.Error("--style flat --view architecture must be the unchanged flat architecture view")
	}
	iso := runCLI(t, cliOpts{Args: isoArgs(plan)})
	for _, class := range []string{"network", "subnet", "group"} {
		if strings.Count(flatArch.Stdout, `class="container `+class) != strings.Count(iso.Stdout, `class="slab `+class) {
			t.Errorf("the %s containers differ between the flat architecture view and the isometric style", class)
		}
	}
}
