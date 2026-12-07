package report

import (
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// TestSVGIso_Golden pins the isometric image of the four reference plans. Refresh the golden
// files only on purpose, with -update, and review every image in a browser.
func TestSVGIso_Golden(t *testing.T) {
	fixtures := []struct{ name, fixture string }{
		{"aws", "diagram/arch-aws.json"},
		{"azure", "diagram/arch-azure.json"},
		{"gcp", "diagram/arch-gcp.json"},
		{"modules", "diagram/arch-modules.json"},
	}
	opts := SVGOptions{Style: StyleIsometric}
	for _, fx := range fixtures {
		t.Run(fx.name, func(t *testing.T) {
			plan := loadRealPlan(t, fx.fixture)
			got := render(t, NewSVGFormatter(opts), plan, terraform.NewSummary(plan.ResourceChanges))
			assertWellFormed(t, got)
			assertDeterministic(t, NewSVGFormatter(opts), plan, terraform.NewSummary(plan.ResourceChanges))
			assertGolden(t, "svg_iso_"+fx.name+".golden", got)
		})
	}
}
