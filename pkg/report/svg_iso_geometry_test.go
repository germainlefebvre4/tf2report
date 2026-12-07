package report

import (
	"fmt"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// isoCorpus is the plans of the readability tests: the four reference plans and
// generated plans of about 10, 50 and 200 resources.
func isoCorpus(t *testing.T) map[string]*terraform.Plan {
	t.Helper()

	return map[string]*terraform.Plan{
		"aws":     loadRealPlan(t, "diagram/arch-aws.json"),
		"azure":   loadRealPlan(t, "diagram/arch-azure.json"),
		"gcp":     loadRealPlan(t, "diagram/arch-gcp.json"),
		"modules": loadRealPlan(t, "diagram/arch-modules.json"),
		"iso10":   isoPlan(10),
		"iso50":   isoPlan(50),
		"iso200":  isoPlan(200),
	}
}

// isoCrossingCeiling is the highest number of arrow crossings accepted per plan. The router is
// deterministic, so the values are the measured ones: a rise is a regression of the routing.
// A plan with no entry is only measured and logged.
var isoCrossingCeiling = map[string]int{
	"aws": 4, "azure": 0, "gcp": 0, "modules": 0,
	"iso10": 6, "iso50": 80, "iso200": 995,
}

func TestIsoGeometry_Readable(t *testing.T) {
	for name, plan := range isoCorpus(t) {
		t.Run(name, func(t *testing.T) {
			doc := renderIsoDoc(t, plan, SVGOptions{})
			boxes := parseBoxes(t, doc)
			blocks := boxesOfClass(boxes, "block ")
			labels := boxesOfClass(boxes, "label")
			slabLabels := slabLabelLines(t, doc)
			if len(blocks) == 0 || len(blocks) != len(labels) {
				t.Fatalf("%d blocks and %d labels", len(blocks), len(labels))
			}

			// A label belongs to the block with the same index (document order).
			for i, l := range labels {
				for j, other := range labels {
					if i < j && overlapsRect(l.rect(), other.rect()) {
						t.Errorf("labels %d and %d overlap: %+v %+v", i, j, l, other)
					}
				}
				for j, b := range blocks {
					if i != j && overlapsRect(l.rect(), b.rect()) {
						t.Errorf("label %d overlaps block %d: %+v %+v", i, j, l, b)
					}
				}
				for _, sl := range slabLabels {
					if hitsSlabLabel(sl, l.rect()) {
						t.Errorf("label %d overlaps a slab label: %+v %+v", i, l, sl)
					}
				}
			}
			for j, b := range blocks {
				for k, other := range blocks {
					if j < k && overlapsRect(b.rect(), other.rect()) {
						t.Errorf("blocks %d and %d overlap", j, k)
					}
				}
				for _, sl := range slabLabels {
					if hitsSlabLabel(sl, b.rect()) {
						t.Errorf("block %d overlaps a slab label: %+v %+v", j, b, sl)
					}
				}
			}

			// No arrow segment crosses a label.
			for _, e := range parseEdges(t, doc) {
				for i := 0; i+1 < len(e.Pts); i++ {
					for _, l := range labels {
						if segHitsRect(e.Pts[i], e.Pts[i+1], l.rect()) {
							t.Errorf("arrow %s -> %s crosses a label %+v", e.From, e.To, l)
						}
					}
				}
			}

			n := countCrossings(parseEdges(t, doc))
			if ceiling, ok := isoCrossingCeiling[name]; ok {
				if n > ceiling {
					t.Errorf("%d arrow crossings, ceiling %d", n, ceiling)
				}
			} else {
				t.Logf("%s: %d arrow crossings", name, n)
			}
		})
	}
}

// Text is never smaller than the minimum size at the natural size.
func TestIsoGeometry_TextSize(t *testing.T) {
	for name, plan := range isoCorpus(t) {
		t.Run(name, func(t *testing.T) {
			doc := renderIsoDoc(t, plan, SVGOptions{})
			attrs := assertWellFormed(t, doc)
			if attrs["width"] == "" || attrs["viewBox"] == "" {
				t.Fatal("no size on the root element")
			}
			var w, vbw int
			fmt.Sscanf(attrs["width"], "%d", &w)
			fmt.Sscanf(attrs["viewBox"], "0 0 %d", &vbw)
			if size := baseFont * w / vbw; size < minTextPx {
				t.Errorf("effective text size %d px, want at least %d", size, minTextPx)
			}
		})
	}
}

// countCrossings counts the pairs of arrow segments that intersect properly.
func countCrossings(edges []isoEdge) int {
	n := 0
	for i := range edges {
		for j := i + 1; j < len(edges); j++ {
			for a := 0; a+1 < len(edges[i].Pts); a++ {
				for b := 0; b+1 < len(edges[j].Pts); b++ {
					if segmentsCross(edges[i].Pts[a], edges[i].Pts[a+1], edges[j].Pts[b], edges[j].Pts[b+1]) {
						n++
					}
				}
			}
		}
	}
	return n
}

func segmentsCross(a, b, c, d point) bool {
	cross := func(o, p, q point) int { return (p.X-o.X)*(q.Y-o.Y) - (p.Y-o.Y)*(q.X-o.X) }
	d1, d2 := cross(a, b, c), cross(a, b, d)
	d3, d4 := cross(c, d, a), cross(c, d, b)
	return d1*d2 < 0 && d3*d4 < 0
}
