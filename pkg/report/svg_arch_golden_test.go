package report

import (
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// groupLabelsInOrder is the fixed order of the functional groups in the image.
var groupLabelsInOrder = []string{
	"Compute", "Data", "Storage", "Networking", "Security and identity", "Messaging", "Observability", "Edge and DNS", "Other",
}

// TestSVG_ArchitectureGolden pins the architecture view of the four synthetic plans. Refresh the golden
// files only on purpose, with -update, and review every image.
func TestSVG_ArchitectureGolden(t *testing.T) {
	fixtures := []struct{ name, fixture string }{
		{"aws", "diagram/arch-aws.json"},
		{"azure", "diagram/arch-azure.json"},
		{"gcp", "diagram/arch-gcp.json"},
		{"modules", "diagram/arch-modules.json"},
	}
	opts := SVGOptions{View: diagram.ViewArchitecture}
	for _, fx := range fixtures {
		t.Run(fx.name, func(t *testing.T) {
			plan := loadRealPlan(t, fx.fixture)
			got := render(t, NewSVGFormatter(opts), plan, terraform.NewSummary(plan.ResourceChanges))
			assertWellFormed(t, got)
			assertDeterministic(t, NewSVGFormatter(opts), plan, terraform.NewSummary(plan.ResourceChanges))
			assertGolden(t, "svg_arch_"+fx.name+".golden", got)

			// Each resource is drawn once.
			if want := len(plan.ResourceChanges); countNodes(got) != want {
				t.Errorf("%d nodes for %d resources", countNodes(got), want)
			}
			for _, rc := range plan.ResourceChanges {
				if n := strings.Count(got, `tabindex="0" color="`+colorText+`"><title>`+esc(rc.Address)+"&#xA;"); n != 1 {
					t.Errorf("%s is drawn %d times", rc.Address, n)
				}
			}
			// Group labels appear in the fixed order.
			last := -1
			for _, label := range groupLabelsInOrder {
				i := strings.Index(got, ">"+label+" (")
				if i < 0 {
					continue
				}
				if i < last {
					t.Errorf("group %q is out of order", label)
				}
				last = i
			}
		})
	}
}

// The default view of the same plans is untouched by the option: same bytes with an explicit modules view.
func TestSVG_ModulesViewIsTheDefault(t *testing.T) {
	plan := loadRealPlan(t, "diagram/arch-aws.json")
	if renderSVG(t, plan, SVGOptions{}) != renderSVG(t, plan, SVGOptions{View: diagram.ViewModules}) {
		t.Error("the modules view must be the default output")
	}
}
