package report

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

var (
	titleElement = regexp.MustCompile(`(?s)<title>.*?</title>`)
	nodeAttrs    = regexp.MustCompile(` (role="img"|tabindex="0")`)
)

// stripDetails removes what carries details: the titles and the node attributes.
func stripDetails(doc string) string {
	return nodeAttrs.ReplaceAllString(titleElement.ReplaceAllString(doc, ""), "")
}

// withoutAttributeData returns a copy of the plan whose changes carry no attribute data.
func withoutAttributeData(plan *terraform.Plan) *terraform.Plan {
	out := *plan
	out.ResourceChanges = append([]terraform.ResourceChange(nil), plan.ResourceChanges...)
	for i := range out.ResourceChanges {
		c := &out.ResourceChanges[i].Change
		c.Before, c.After, c.AfterUnknown, c.BeforeSensitive, c.AfterSensitive, c.ReplacePaths = nil, nil, nil, nil, nil, nil
	}
	return &out
}

func geometryFixtures(t *testing.T) []string {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "plans", "diagram", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no diagram fixture found: %v", err)
	}
	var names []string
	for _, f := range files {
		names = append(names, "diagram/"+filepath.Base(f))
	}
	return names
}

// TestSVG_GeometryIgnoresDetails pins SC-005: the visible diagram is the same with and without details.
func TestSVG_GeometryIgnoresDetails(t *testing.T) {
	for _, name := range geometryFixtures(t) {
		t.Run(name, func(t *testing.T) {
			plan := loadRealPlan(t, name)
			plain := stripDetails(renderSVG(t, withoutAttributeData(plan), SVGOptions{}))
			if got := stripDetails(renderSVG(t, plan, SVGOptions{})); got != plain {
				t.Errorf("document differs from the one without attribute data once titles are removed")
			}
			if got := stripDetails(renderSVG(t, plan, SVGOptions{ShowValues: true})); got != plain {
				t.Errorf("document with ShowValues differs once titles are removed")
			}
		})
	}
}
