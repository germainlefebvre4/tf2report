package main

import (
	"strings"
	"testing"
)

func TestCLI_View(t *testing.T) {
	plan := examplePath(t, "svg-network.json")

	def := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg"}})
	modules := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--view", "modules"}})
	arch := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--view", "architecture"}})
	for name, res := range map[string]cliResult{"default": def, "modules": modules, "architecture": arch} {
		if res.Code != 0 || res.Stderr != "" {
			t.Fatalf("%s: exit %d, stderr %q", name, res.Code, res.Stderr)
		}
		assertSVG(t, res.Stdout)
	}
	if def.Stdout != modules.Stdout {
		t.Error("no option and --view modules must give identical bytes")
	}
	if arch.Stdout == def.Stdout {
		t.Error("--view architecture must change the grouping")
	}
	if !strings.Contains(arch.Stdout, `class="container network"`) || strings.Contains(arch.Stdout, `class="container provider"`) {
		t.Error("the architecture view groups by network, not by provider")
	}
	if strings.Count(def.Stdout, `<g class="node `) > strings.Count(arch.Stdout, `<g class="node `) {
		t.Error("the architecture view must keep every resource of the default view")
	}
}

func TestCLI_View_Invalid(t *testing.T) {
	// The view is rejected before the plan is read: a missing plan must not be reported.
	for _, format := range []string{"svg", "markdown"} {
		res := runCLI(t, cliOpts{Args: []string{"-p", "does-not-exist.json", "-f", format, "--view", "bogus"}})
		if res.Code == 0 {
			t.Errorf("%s: want a non-zero exit", format)
		}
		if !strings.Contains(res.Stderr, "invalid view: bogus (supported: modules, architecture)") {
			t.Errorf("%s: stderr = %q", format, res.Stderr)
		}
		if strings.Contains(res.Stderr, "plan file not found") {
			t.Errorf("%s: the view must be checked before the plan file", format)
		}
	}
}

func TestCLI_View_IgnoredByOtherFormats(t *testing.T) {
	plan := examplePath(t, "sample-plan.json")
	base := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "markdown"}})
	quiet := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "markdown", "--view", "architecture"}})
	if quiet.Code != 0 || quiet.Stdout != base.Stdout {
		t.Errorf("--view must not change the markdown output (exit %d)", quiet.Code)
	}
	if strings.Contains(quiet.Stderr, "--view is ignored") {
		t.Errorf("no notice without --verbose, got %q", quiet.Stderr)
	}
	verbose := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "markdown", "--view", "architecture", "-v"}})
	if !strings.Contains(verbose.Stderr, "--view is ignored: it only applies to the svg format") {
		t.Errorf("verbose stderr = %q", verbose.Stderr)
	}
}

func TestCLI_View_Selection(t *testing.T) {
	plan := examplePath(t, "svg-network.json")
	isArch := func(res cliResult) bool {
		return res.Code == 0 && strings.Contains(res.Stdout, `class="container network"`)
	}
	tests := []struct {
		name string
		opts cliOpts
		want bool
	}{
		{"environment", cliOpts{Args: []string{"-p", plan, "-f", "svg"}, Env: []string{"TF2REPORT_DIAGRAM_VIEW=architecture"}}, true},
		{"config file", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--config", "c.yaml"},
			Files: map[string]string{"c.yaml": "diagram_view: architecture\n"}}, true},
		{"flag wins over environment", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--view", "modules"},
			Env: []string{"TF2REPORT_DIAGRAM_VIEW=architecture"}}, false},
		{"flag wins over file", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--view", "architecture", "--config", "c.yaml"},
			Files: map[string]string{"c.yaml": "diagram_view: modules\n"}}, true},
		{"environment wins over file", cliOpts{Args: []string{"-p", plan, "-f", "svg", "--config", "c.yaml"},
			Env:   []string{"TF2REPORT_DIAGRAM_VIEW=modules"},
			Files: map[string]string{"c.yaml": "diagram_view: architecture\n"}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isArch(runCLI(t, tt.opts)); got != tt.want {
				t.Errorf("architecture view = %v, want %v", got, tt.want)
			}
		})
	}
}
