package report

import (
	"regexp"
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

var (
	textElement = regexp.MustCompile(`<text [^>]*>([^<]*)</text>`)
	useElement  = regexp.MustCompile(`<use `)
	pathElement = regexp.MustCompile(`<path d="M`)
)

func sceneOf(t *testing.T, name string, opts SVGOptions) *diagram.Scene {
	t.Helper()

	scene, err := diagram.Build(loadRealPlan(t, name), diagram.Options{
		TypeFiltered: opts.TypeFiltered, ActionFiltered: opts.ActionFiltered, ShowValues: opts.ShowValues,
	})
	if err != nil {
		t.Fatal(err)
	}
	diagram.Layout(scene)
	return scene
}

// TestSVG_MediumWithoutTooltips pins FR-014: where a viewer shows no tooltip, nothing visible is lost.
func TestSVG_MediumWithoutTooltips(t *testing.T) {
	for _, name := range geometryFixtures(t) {
		t.Run(name, func(t *testing.T) {
			plan := loadRealPlan(t, name)
			doc := renderSVG(t, plan, SVGOptions{ShowValues: true})
			bare := titleElement.ReplaceAllString(doc, "")

			if !strings.Contains(bare, `<g class="legend">`) {
				t.Errorf("legend is missing without titles")
			}
			scene := sceneOf(t, name, SVGOptions{})
			texts := strings.Join(allMatches(textElement, bare), "\n")
			for _, n := range scene.Nodes {
				prefix := n.Name
				if len([]rune(prefix)) > 10 {
					prefix = string([]rune(prefix)[:10])
				}
				if !strings.Contains(texts, esc(prefix)) {
					t.Errorf("node name %q is not visible without titles", n.Name)
				}
			}
			if got, want := len(useElement.FindAllString(bare, -1)), len(useElement.FindAllString(doc, -1)); got != want {
				t.Errorf("icons: %d without titles, %d with", got, want)
			}
			if got, want := len(pathElement.FindAllString(bare, -1)), len(pathElement.FindAllString(doc, -1)); got != want {
				t.Errorf("edges: %d without titles, %d with", got, want)
			}
			// Nothing visible lives only in a title: every title text that is not an address is either
			// an icon label or a tooltip line, and no <text> element is added by details.
			noDetail := titleElement.ReplaceAllString(renderSVG(t, withoutAttributeData(plan), SVGOptions{}), "")
			if bare != noDetail {
				t.Errorf("visible document differs from the one rendered without details")
			}
		})
	}
}

func allMatches(re *regexp.Regexp, s string) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}
