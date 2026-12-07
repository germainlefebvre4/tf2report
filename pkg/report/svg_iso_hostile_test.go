package report

import (
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

func hostileIsoPlan() *terraform.Plan {
	plan := &terraform.Plan{FormatVersion: "1.2"}
	names := []string{
		`a<b>&"c'd`,
		"a\x07b\x1bc",
		strings.Repeat("longname", 40),
		`<>&"'<>&"'`,
		"ünïcödé-名前-名前-名前-名前-名前",
		"name with spaces and more spaces to wrap",
	}
	for i, n := range names {
		plan.ResourceChanges = append(plan.ResourceChanges, terraform.ResourceChange{
			Address: "aws_instance." + n, Mode: "managed", Type: "aws_instance", Name: n,
			ProviderName: "registry.terraform.io/hashicorp/aws", Change: terraform.Change{Actions: []string{"create"}},
		})
		_ = i
	}
	// Unknown types and providers get a generic block.
	plan.ResourceChanges = append(plan.ResourceChanges,
		terraform.ResourceChange{Address: "zz_mystery.x", Mode: "managed", Type: "zz_mystery", Name: "x",
			ProviderName: "registry.terraform.io/acme/zz", Change: terraform.Change{Actions: []string{"update"}}},
		terraform.ResourceChange{Address: "nothing_known.y", Mode: "managed", Type: "nothing_known", Name: "y",
			ProviderName: "", Change: terraform.Change{Actions: []string{"delete"}}})
	return plan
}

func TestSVGIso_HostileNames(t *testing.T) {
	for name, plan := range map[string]*terraform.Plan{"hostile names": hostileIsoPlan(), "hostile plan": hostilePlan()} {
		t.Run(name, func(t *testing.T) {
			doc := renderIsoDoc(t, plan, SVGOptions{})
			assertWellFormed(t, doc)
			assertNoExecutable(t, doc)

			boxes := parseBoxes(t, doc)
			blocks, labels := boxesOfClass(boxes, "block "), boxesOfClass(boxes, "label")
			if len(blocks) != len(plan.ResourceChanges) || len(labels) != len(blocks) {
				t.Fatalf("%d blocks and %d labels for %d resources", len(blocks), len(labels), len(plan.ResourceChanges))
			}
			for i, l := range labels {
				for j, b := range blocks {
					if i != j && overlapsRect(l.rect(), b.rect()) {
						t.Errorf("label %d overlaps block %d", i, j)
					}
				}
				for j := i + 1; j < len(labels); j++ {
					if overlapsRect(l.rect(), labels[j].rect()) {
						t.Errorf("labels %d and %d overlap", i, j)
					}
				}
			}
			// A label is at most two lines of 15 characters; the full address stays in the tooltip.
			for _, sl := range slotsOf(t, plan) {
				if len(sl.lines) > labelLines {
					t.Errorf("%d label lines", len(sl.lines))
				}
				for _, l := range sl.lines {
					if n := len([]rune(l)); n > labelCharsPerLine {
						t.Errorf("a label line has %d characters: %q", n, l)
					}
				}
				if !strings.Contains(doc, "<title>"+esc(sl.slot.Node.Address)+"&#xA;") {
					t.Errorf("the tooltip of %q does not carry the full address", sl.slot.Node.Address)
				}
			}
		})
	}
}

func TestSVGIso_UnknownTypesAreReadable(t *testing.T) {
	doc := renderIsoDoc(t, hostileIsoPlan(), SVGOptions{})
	for _, addr := range []string{"zz_mystery.x", "nothing_known.y"} {
		i := strings.Index(doc, "<title>"+addr+"&#xA;")
		if i < 0 {
			t.Fatalf("%s is not drawn", addr)
		}
		end := strings.Index(doc[i:], `<g class="badge">`)
		if end < 0 {
			end = strings.Index(doc[i:], "</g>\n")
		}
		if !strings.Contains(doc[i:i+end], `<use href="#icon-`) {
			t.Errorf("%s has no icon: a block of an unknown type must show its generic icon", addr)
		}
	}
}
