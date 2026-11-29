package main

import (
	"strings"
	"testing"
)

func TestCLI_ShowValues(t *testing.T) {
	plan := fixturePath(t, "diagram/change-details.json")
	const plain, secret = "synthetic-plain-", "SYNTHETIC-SECRET-"

	t.Run("on shows plain values and never secrets", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--show-values"}})
		if res.Code != 0 || res.Stderr != "" {
			t.Fatalf("exit %d stderr %q", res.Code, res.Stderr)
		}
		if !strings.Contains(res.Stdout, plain) || strings.Contains(res.Stdout, secret) {
			t.Errorf("plain values present = %v, secret values present = %v", strings.Contains(res.Stdout, plain),
				strings.Contains(res.Stdout, secret))
		}
	})

	t.Run("off by default shows neither", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg"}})
		if res.Code != 0 || res.Stderr != "" {
			t.Fatalf("exit %d stderr %q", res.Code, res.Stderr)
		}
		if strings.Contains(res.Stdout, plain) || strings.Contains(res.Stdout, secret) {
			t.Errorf("a value appears without --show-values")
		}
	})

	t.Run("other formats are unchanged and silent", func(t *testing.T) {
		for _, f := range []string{"json", "markdown"} {
			without := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", f}})
			with := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", f, "--show-values"}})
			if with.Code != 0 || with.Stderr != "" || with.Stdout != without.Stdout {
				t.Errorf("%s: exit %d stderr %q identical=%v", f, with.Code, with.Stderr, with.Stdout == without.Stdout)
			}
		}
	})

	t.Run("verbose notice with another format", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "json", "-v", "--show-values"}})
		want := "--show-values is ignored: it only applies to the svg format"
		if res.Code != 0 || strings.Count(res.Stderr, want) != 1 {
			t.Errorf("exit %d stderr %q, want exactly one %q", res.Code, res.Stderr, want)
		}
	})

	t.Run("no short form", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "-s"}})
		if res.Code == 0 {
			t.Errorf("an unknown short flag must fail")
		}
	})

	t.Run("environment variable does not turn values on", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg"}, Env: []string{"TF2REPORT_SHOW_VALUES=true"}})
		if res.Code != 0 || strings.Contains(res.Stdout, plain) {
			t.Errorf("exit %d, values present = %v", res.Code, strings.Contains(res.Stdout, plain))
		}
	})

	t.Run("config key does not turn values on", func(t *testing.T) {
		res := runCLI(t, cliOpts{
			Args:  []string{"-p", plan, "-f", "svg", "--config", "tf2report.yaml"},
			Files: map[string]string{"tf2report.yaml": "show_values: true\n"},
		})
		if res.Code == 0 && strings.Contains(res.Stdout, plain) {
			t.Errorf("a configuration key turned values on")
		}
	})

	t.Run("filters keep tooltips of drawn resources", func(t *testing.T) {
		res := runCLI(t, cliOpts{Args: []string{"-p", plan, "-f", "svg", "--show-values", "--action", "update"}})
		if res.Code != 0 || !strings.Contains(res.Stdout, "Changed attributes") || strings.Contains(res.Stdout, secret) {
			t.Errorf("exit %d, filtered output lacks update tooltips or leaks", res.Code)
		}
	})
}
