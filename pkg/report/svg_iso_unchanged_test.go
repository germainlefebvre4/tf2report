package report

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// plansOfTheCorpus returns every plan of examples/ and testdata/plans/ that the parser accepts.
func plansOfTheCorpus(t *testing.T) map[string]*terraform.Plan {
	t.Helper()

	var files []string
	for _, pattern := range []string{
		filepath.Join("..", "..", "examples", "*.json"),
		filepath.Join("..", "..", "testdata", "plans", "*.json"),
		filepath.Join("..", "..", "testdata", "plans", "*", "*.json"),
	} {
		m, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	out := map[string]*terraform.Plan{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := terraform.NewParser().Parse(data)
		if err != nil {
			continue // a malformed plan has no output to compare
		}
		out[f] = plan
	}
	if len(out) < 20 {
		t.Fatalf("only %d plans in the corpus", len(out))
	}
	return out
}

func formatTo(t *testing.T, f Formatter, plan *terraform.Plan) string {
	t.Helper()

	var buf bytes.Buffer
	if err := f.Format(plan, terraform.NewSummary(plan.ResourceChanges), &buf); err != nil {
		t.Fatalf("format: %v", err)
	}
	return buf.String()
}

// SC-006: the isometric style changes nothing else. With no style, with the flat style stated, and with
// isometric render options set but the flat style, every svg output is the same bytes; the other formats do not
// know the style at all.
func TestSVGIso_NothingElseChanges(t *testing.T) {
	odd := isoWith(func(o *IsoOptions) {
		o.Grid, o.Labels, o.ArrowWidth, o.Width, o.Height, o.Background = false, false, 5, 800, 600, BackgroundDark
	})
	for file, plan := range plansOfTheCorpus(t) {
		t.Run(filepath.Base(file), func(t *testing.T) {
			for _, view := range []diagram.View{diagram.ViewModules, diagram.ViewArchitecture} {
				base := formatTo(t, NewSVGFormatter(SVGOptions{View: view}), plan)
				explicit := formatTo(t, NewSVGFormatter(SVGOptions{View: view, Style: StyleFlat}), plan)
				withIso := formatTo(t, NewSVGFormatter(SVGOptions{View: view, Style: StyleFlat, Iso: odd, OnWarn: func(string) {
					t.Error("the flat style must not warn")
				}}), plan)
				if base != explicit || base != withIso {
					t.Errorf("view %d: the flat output changed with the style or the render options", view)
				}
			}
			for _, format := range []Format{FormatMarkdown, FormatText, FormatJSON} {
				f, err := NewFormatter(format)
				if err != nil {
					t.Fatal(err)
				}
				if a, b := formatTo(t, f, plan), formatTo(t, f, plan); a != b {
					t.Errorf("format %v is not stable", format)
				}
			}
		})
	}
}
