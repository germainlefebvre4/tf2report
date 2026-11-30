package report

import (
	"regexp"
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

var archOpts = SVGOptions{View: diagram.ViewArchitecture}

// nodeGroups returns the node groups of a document keyed by the address in their tooltip.
func nodeGroups(t *testing.T, doc string) map[string]string {
	t.Helper()

	re := regexp.MustCompile(`(?s)<g class="(node [^"]*)" role="img" tabindex="0" color="[^"]*"><title>([^&<]*)(.*?)</g>`)
	out := map[string]string{}
	for _, m := range re.FindAllStringSubmatch(doc, -1) {
		out[m[2]] = m[0]
	}
	return out
}

// classAndCues keeps what makes the status visible: the class, the symbol and the border style.
func classAndCues(group string) string {
	class := regexp.MustCompile(`<g class="([^"]*)"`).FindStringSubmatch(group)[1]
	rect := regexp.MustCompile(`<rect [^>]*stroke="([^"]*)" stroke-width="(\d)"( stroke-dasharray="[^"]*")?`).FindStringSubmatch(group)
	return class + "|" + strings.Join(rect[1:], "|")
}

// For every status a node has the same class, cues and tooltip text in both views.
func TestSVG_ArchitectureKeepsStatusCues(t *testing.T) {
	plan := loadRealPlan(t, "diagram/arch-aws.json")
	mod := nodeGroups(t, renderSVG(t, plan, SVGOptions{ActionFiltered: true}))
	arch := nodeGroups(t, renderSVG(t, plan, archOpts))
	statuses := map[string]bool{}
	for addr, g := range arch {
		m, ok := mod[addr]
		if !ok {
			continue
		}
		statuses[strings.Fields(g)[2]] = true
		// The x and y differ between views; compare everything except coordinates.
		if classAndCues(g) != classAndCues(m) {
			t.Errorf("%s: cues differ: %s vs %s", addr, classAndCues(g), classAndCues(m))
		}
		title := func(s string) string { return titleElement.FindString(s) }
		if title(g) != title(m) {
			t.Errorf("%s: tooltip differs between views", addr)
		}
	}
	if len(statuses) < 4 {
		t.Errorf("expected create, update, delete and no-op nodes, got %v", statuses)
	}
}

// The tooltip of a backed container is the tooltip of its resource.
func TestSVG_ArchitectureBackedContainerTooltip(t *testing.T) {
	plan := loadRealPlan(t, "diagram/arch-aws.json")
	doc := renderSVG(t, plan, archOpts)
	for _, addr := range []string{"aws_vpc.main", "aws_subnet.public", "aws_subnet.private"} {
		node := nodeGroups(t, doc)[addr]
		want := titleElement.FindString(node)
		var found bool
		containerTitle := regexp.MustCompile(`(?s)<g class="container (?:network|subnet)">(<title>.*?</title>)`)
		for _, m := range containerTitle.FindAllStringSubmatch(doc, -1) {
			if m[1] == want {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no container carries the tooltip of its resource", addr)
		}
	}
}

// No value appears that the default view would not show, with and without --show-values.
func TestSVG_ArchitectureShowsNoExtraValue(t *testing.T) {
	plan := loadRealPlan(t, "diagram/arch-aws.json")
	for _, show := range []bool{false, true} {
		doc := renderSVG(t, plan, SVGOptions{View: diagram.ViewArchitecture, ShowValues: show})
		if strings.Contains(doc, "SYNTHETIC-SECRET-") {
			t.Errorf("show=%v: a secret value leaked", show)
		}
		if !show && strings.Contains(doc, "synthetic-plain-") {
			t.Errorf("plain values must stay hidden without --show-values")
		}
		def := renderSVG(t, plan, SVGOptions{ShowValues: show, ActionFiltered: true})
		if show && strings.Contains(def, "synthetic-plain-old-web") != strings.Contains(doc, "synthetic-plain-old-web") {
			t.Errorf("both views must agree on shown values")
		}
	}
}

func refExpr(ref string) map[string]any {
	return map[string]any{"x": map[string]any{"references": []any{ref}}}
}

func createChange(typ, name string) terraform.ResourceChange {
	return terraform.ResourceChange{
		Address: typ + "." + name, Mode: "managed", Type: typ, Name: name,
		Change: terraform.Change{Actions: []string{"create"}},
	}
}

func TestSVG_ArchitectureEscapesLabels(t *testing.T) {
	hostile := `a<b>&"c`
	plan := &terraform.Plan{
		Configuration: &terraform.Configuration{RootModule: terraform.ConfigModule{Resources: []terraform.ConfigResource{
			{Type: "aws_vpc", Name: hostile, Mode: "managed"},
			{Type: "aws_subnet", Name: "s", Mode: "managed", Expressions: refExpr("aws_vpc." + hostile)},
			{Type: "aws_instance", Name: "i", Mode: "managed", Expressions: refExpr("aws_subnet.s")},
		}}},
		ResourceChanges: []terraform.ResourceChange{
			createChange("aws_instance", "i"), createChange("aws_subnet", "s"), createChange("aws_vpc", "main"),
		},
	}
	// A type filter hides the network: its placeholder is labeled with the (hostile) config address.
	plan.ResourceChanges = plan.ResourceChanges[:2]
	doc := renderSVG(t, plan, SVGOptions{View: diagram.ViewArchitecture, TypeFiltered: true})
	assertWellFormed(t, doc)
	if !strings.Contains(doc, `class="container placeholder"`) {
		t.Error("expected a placeholder container")
	}
	if strings.Contains(doc, "a<b>") {
		t.Error("label is not escaped")
	}
	assertWellFormed(t, renderSVG(t, hostilePlan(), archOpts))
}

func TestSVG_ArchitectureGroupAndPlaceholderMarkup(t *testing.T) {
	plan := loadRealPlan(t, "diagram/arch-aws.json")
	doc := renderSVG(t, plan, archOpts)
	for _, want := range []string{
		`<g class="container network">`, `<g class="container subnet">`,
		`<g class="container group"><title>Compute` + "&#xA;" + `1 resources</title>`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("document misses %q", want)
		}
	}
	// A filter that hides the network gives a dashed placeholder with no status symbol.
	filtered := filterType(loadRealPlan(t, "diagram/arch-aws.json"), "aws_instance")
	doc = renderSVG(t, filtered, SVGOptions{View: diagram.ViewArchitecture, TypeFiltered: true})
	i := strings.Index(doc, `<g class="container placeholder">`)
	if i < 0 {
		t.Fatal("expected a placeholder")
	}
	end := strings.Index(doc[i:], "</g>")
	block := doc[i : i+end]
	if !strings.Contains(block, "stroke-dasharray") || !strings.Contains(block, "<title>aws_vpc.main</title>") {
		t.Errorf("placeholder markup unexpected: %s", block)
	}
}

// With a type filter, both views select the same resources.
func TestSVG_ArchitectureFiltersSelectTheSameSet(t *testing.T) {
	for _, opts := range []SVGOptions{{TypeFiltered: true}, {ActionFiltered: true, TypeFiltered: true}} {
		mk := func() *terraform.Plan {
			return filterType(loadRealPlan(t, "diagram/arch-aws.json"), "aws_instance", "aws_subnet")
		}
		modOpts, archView := opts, opts
		archView.View = diagram.ViewArchitecture
		mod := nodeGroups(t, renderSVG(t, mk(), modOpts))
		arch := nodeGroups(t, renderSVG(t, mk(), archView))
		if len(mod) != len(arch) {
			t.Errorf("selection differs: modules %d nodes, architecture %d", len(mod), len(arch))
		}
		for addr := range mod {
			if _, ok := arch[addr]; !ok {
				t.Errorf("%s drawn in the modules view only", addr)
			}
		}
	}
}
