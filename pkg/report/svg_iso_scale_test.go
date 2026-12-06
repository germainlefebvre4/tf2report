package report

import (
	"strings"
	"testing"
	"time"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

func timedIso(t *testing.T, plan *terraform.Plan, opts SVGOptions) (string, time.Duration, []string) {
	t.Helper()

	var warnings []string
	opts.Style = StyleIsometric
	opts.OnWarn = func(m string) { warnings = append(warnings, m) }
	start := time.Now()
	doc := renderSVG(t, plan, opts)
	return doc, time.Since(start), warnings
}

func TestSVGIso_Scale(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		budget   time.Duration
		maxBytes int
		wantWarn bool
	}{
		{"50 resources", 50, 2 * time.Second, 2 << 20, false},
		{"300 resources", 300, 5 * time.Second, 16 << 20, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plan := isoPlan(tc.n)
			doc, elapsed, warnings := timedIso(t, plan, SVGOptions{})
			assertWellFormed(t, doc)
			if elapsed > tc.budget {
				t.Errorf("took %v, budget %v", elapsed, tc.budget)
			}
			if len(doc) > tc.maxBytes {
				t.Errorf("%d bytes, budget %d", len(doc), tc.maxBytes)
			}
			scene := isoScene(t, plan, diagram.Options{})
			backing := 0
			for _, n := range scene.Nodes {
				if n.Backs != nil {
					backing++
				}
			}
			if got, want := strings.Count(doc, `<g class="block status-`), len(plan.ResourceChanges)-backing; got != want {
				t.Errorf("%d blocks, want %d", got, want)
			}
			s := isoScene(t, plan, diagram.Options{})
			diagram.LayoutIso(s)
			_, fallbacks := routeIso(s, newIsoGeometry(s.Iso), 2)
			if fallbacks != 0 {
				t.Errorf("%d arrows fell back to a straight line", fallbacks)
			}
			hasSize := false
			for _, w := range warnings {
				if strings.Contains(w, "comfortable") {
					hasSize = true
				}
			}
			if hasSize != tc.wantWarn {
				t.Errorf("comfortable-size warning = %v, want %v (warnings %q)", hasSize, tc.wantWarn, warnings)
			}
		})
	}
}

func TestSVGIso_OneResource(t *testing.T) {
	doc := renderIsoDoc(t, planOfOne(), SVGOptions{})
	assertWellFormed(t, doc)
	if strings.Count(doc, `<g class="block status-`) != 1 || strings.Count(doc, `<g class="slab `) != 1 {
		t.Error("one resource gives one block on one slab")
	}
	boxes := parseBoxes(t, doc)
	if len(boxesOfClass(boxes, "label")) != 1 {
		t.Error("the resource is labeled")
	}
}

func planOfOne() *terraform.Plan {
	return &terraform.Plan{FormatVersion: "1.2", ResourceChanges: []terraform.ResourceChange{{
		Address: "aws_instance.only", Mode: "managed", Type: "aws_instance", Name: "only",
		ProviderName: "registry.terraform.io/hashicorp/aws", Change: terraform.Change{Actions: []string{"create"}},
	}}}
}

// A subnet with 40 resources grows its slab instead of overlapping blocks.
func TestSVGIso_BigSubnetGrows(t *testing.T) {
	plan := isoPlan(0)
	// 40 resources in one subnet.
	for i := range 40 {
		name := "w" + itoa(i)
		plan.ResourceChanges = append(plan.ResourceChanges, terraform.ResourceChange{
			Address: "aws_instance." + name, Mode: "managed", Type: "aws_instance", Name: name,
			ProviderName: "registry.terraform.io/hashicorp/aws", Change: terraform.Change{Actions: []string{"create"}}})
		plan.Configuration.RootModule.Resources = append(plan.Configuration.RootModule.Resources, terraform.ConfigResource{
			Mode: "managed", Type: "aws_instance", Name: name,
			Expressions: map[string]any{"s": map[string]any{"references": []any{"aws_subnet.s0.id"}}}})
	}
	doc := renderIsoDoc(t, plan, SVGOptions{})
	blocks := boxesOfClass(parseBoxes(t, doc), "block ")
	for i := range blocks {
		for j := i + 1; j < len(blocks); j++ {
			if overlapsRect(blocks[i].rect(), blocks[j].rect()) {
				t.Errorf("blocks %d and %d overlap", i, j)
			}
		}
	}
}
