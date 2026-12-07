package report

import (
	"encoding/xml"
	"io"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// assertNoExecutable fails on a script, an event handler, an external reference or a foreignObject.
func assertNoExecutable(t *testing.T, doc string) {
	t.Helper()

	dec := xml.NewDecoder(strings.NewReader(doc))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("document is not well-formed: %v", err)
		}
		if el, ok := tok.(xml.StartElement); ok {
			checkExecutable(t, el)
			if el.Name.Local == "foreignObject" {
				t.Errorf("document contains a foreignObject")
			}
			for _, a := range el.Attr {
				if strings.Contains(a.Value, "http://") || strings.Contains(a.Value, "https://") {
					if el.Name.Local != "svg" || a.Name.Local != "xmlns" {
						t.Errorf("element <%s> refers to an external resource: %q", el.Name.Local, a.Value)
					}
				}
			}
		}
	}
}

func isoScene(t *testing.T, plan *terraform.Plan, opts diagram.Options) *diagram.Scene {
	t.Helper()

	opts.View = diagram.ViewArchitecture
	s, err := diagram.Build(plan, opts)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return s
}

func isoStructurePlans(t *testing.T) map[string]*terraform.Plan {
	t.Helper()

	return map[string]*terraform.Plan{
		"aws":     loadRealPlan(t, "diagram/arch-aws.json"),
		"azure":   loadRealPlan(t, "diagram/arch-azure.json"),
		"gcp":     loadRealPlan(t, "diagram/arch-gcp.json"),
		"modules": loadRealPlan(t, "diagram/arch-modules.json"),
		"iso10":   isoPlan(10),
	}
}

func TestSVGIso_Structure(t *testing.T) {
	for name, plan := range isoStructurePlans(t) {
		t.Run(name, func(t *testing.T) {
			doc := renderIsoDoc(t, plan, SVGOptions{})
			attrs := assertWellFormed(t, doc)
			assertNoExecutable(t, doc)
			for _, k := range []string{"viewBox", "width", "height"} {
				if attrs[k] == "" {
					t.Errorf("root has no %s", k)
				}
			}
			if attrs["role"] != "img" || attrs["preserveAspectRatio"] != "xMidYMid meet" {
				t.Errorf("root attributes = %v", attrs)
			}
			scene := isoScene(t, plan, diagram.Options{})
			if !strings.Contains(doc, "<title>Terraform plan diagram</title>") {
				t.Error("no root title")
			}
			if want := "<desc>" + itoa(len(scene.Nodes)) + " resources: "; !strings.Contains(doc, want) {
				t.Errorf("desc does not start with %q", want)
			}

			// Order of drawing.
			order := []string{`<g class="legend">`, `class="grid"`, `<g class="slabs">`, `<g class="blocks">`, `<g class="edges">`}
			last := -1
			for _, marker := range order {
				i := strings.Index(doc, marker)
				if i < 0 {
					if marker == `<g class="edges">` {
						continue
					}
					t.Fatalf("document has no %q", marker)
				}
				if i < last {
					t.Errorf("%q is out of order", marker)
				}
				last = i
			}

			// One block per resource, none for the backing resources of networks and subnets.
			backing := 0
			for _, n := range scene.Nodes {
				if n.Backs != nil {
					backing++
				}
			}
			if got, want := countClass(doc, "block"), len(scene.Nodes)-backing; got != want {
				// the class attribute of a block starts with "block status-"
				got = strings.Count(doc, `<g class="block status-`)
				if got != want {
					t.Errorf("%d blocks, want %d", got, want)
				}
			}
			// One slab per container.
			diagram.LayoutIso(scene)
			if got, want := strings.Count(doc, `<g class="slab `), len(scene.Iso.Floors); got != want {
				t.Errorf("%d slabs, want %d", got, want)
			}
			// One arrow per edge of the architecture scene.
			edges := 0
			for _, e := range scene.Edges {
				if e.To != nil {
					edges++
				}
			}
			if got := len(parseEdges(t, doc)); got != edges {
				t.Errorf("%d arrows, want %d", got, edges)
			}
			assertDeterministic(t, NewSVGFormatter(SVGOptions{Style: StyleIsometric}), plan, terraform.NewSummary(plan.ResourceChanges))
		})
	}
}

// Tooltips are byte for byte those of the flat architecture view, for blocks and for slabs.
func TestSVGIso_TooltipsMatchTheFlatView(t *testing.T) {
	titleOf := func(re *regexp.Regexp, doc string) []string {
		var out []string
		for _, m := range re.FindAllStringSubmatch(doc, -1) {
			out = append(out, m[1])
		}
		sort.Strings(out)
		return out
	}
	flatNode := regexp.MustCompile(`<g class="node [^"]*" role="img" tabindex="0" color="[^"]*"><title>([^<]*)</title>`)
	flatBox := regexp.MustCompile(`<g class="container [^"]*"><title>([^<]*)</title>`)
	isoBlock := regexp.MustCompile(`<g class="block [^"]*" role="img" tabindex="0" color="[^"]*" data-bbox="[^"]*"><title>([^<]*)</title>`)
	isoSlab := regexp.MustCompile(`<g class="slab [^"]*" data-level="\d+" data-bbox="[^"]*"><title>([^<]*)</title>`)

	for _, show := range []bool{false, true} {
		for name, plan := range isoStructurePlans(t) {
			t.Run(name, func(t *testing.T) {
				flat := renderSVG(t, plan, SVGOptions{View: diagram.ViewArchitecture, ShowValues: show})
				iso := renderIsoDoc(t, plan, SVGOptions{ShowValues: show})
				if a, b := titleOf(flatBox, flat), titleOf(isoSlab, iso); strings.Join(a, "\n--\n") != strings.Join(b, "\n--\n") {
					t.Errorf("slab tooltips differ from the container tooltips:\n%q\n%q", b, a)
				}
				blocks := titleOf(isoBlock, iso)
				flatNodes := titleOf(flatNode, flat)
				set := map[string]bool{}
				for _, n := range flatNodes {
					set[n] = true
				}
				for _, b := range blocks {
					if !set[b] {
						t.Errorf("block tooltip %q is not a node tooltip of the flat view", b)
					}
				}
			})
		}
	}
}

func TestSVGIso_StatusCues(t *testing.T) {
	plan := loadRealPlan(t, "diagram/arch-aws.json")
	doc := renderIsoDoc(t, plan, SVGOptions{})
	for _, st := range []string{"create", "update", "delete", "noop"} {
		if !strings.Contains(doc, `<g class="block status-`+st+`"`) {
			t.Errorf("no block with status %s", st)
		}
	}
	// Symbol, dash and muted opacity are the cues besides the color.
	wants := []string{
		`>+</text>`, `>~</text>`, `>-</text>`, `stroke-dasharray="6 3"`, `stroke-dasharray="2 3"`,
		`<g class="faces" opacity="0.6">`,
	}
	for _, want := range wants {
		if !strings.Contains(doc, want) {
			t.Errorf("document has no %s", want)
		}
	}
}

// A resource drawn only as a dependency is muted and carries the context class, without symbol.
func TestSVGIso_ContextBlock(t *testing.T) {
	plan := loadRealPlan(t, "diagram/aws-network.json")
	changes := terraform.FilterByAction(plan.ResourceChanges, []terraform.ActionType{terraform.ActionCreate})
	plan.ResourceChanges = changes
	doc := renderIsoDoc(t, plan, SVGOptions{ActionFiltered: true})
	i := strings.Index(doc, `class="block status-noop context"`)
	if i < 0 {
		t.Skip("the plan draws no context resource")
	}
	end := strings.Index(doc[i:], "</g>\n")
	if strings.Contains(doc[i:i+end], `<g class="badge">`) {
		t.Error("a context block must not carry a status symbol")
	}
}

func TestSVGIso_EmptyPlan(t *testing.T) {
	doc := renderIsoDoc(t, &terraform.Plan{FormatVersion: "1.2"}, SVGOptions{})
	assertWellFormed(t, doc)
	if !strings.Contains(doc, "No resources to display") {
		t.Error("an empty plan must say so")
	}
	if strings.Contains(doc, `class="block`) || strings.Contains(doc, `class="slab`) {
		t.Error("an empty plan draws no block and no slab")
	}
}

// A filter that leaves a container empty draws the same containers as the flat architecture view.
func TestSVGIso_SameContainersAsTheFlatView(t *testing.T) {
	plan := loadRealPlan(t, "diagram/arch-aws.json")
	plan.ResourceChanges = terraform.FilterByType(plan.ResourceChanges, []string{"aws_instance"})
	flat := renderSVG(t, plan, SVGOptions{View: diagram.ViewArchitecture, TypeFiltered: true})
	iso := renderIsoDoc(t, plan, SVGOptions{TypeFiltered: true})
	if f, i := strings.Count(flat, `<g class="container `), strings.Count(iso, `<g class="slab `); f != i {
		t.Errorf("flat view has %d containers, isometric %d slabs", f, i)
	}
	if strings.Count(flat, `class="container placeholder"`) != strings.Count(iso, `class="slab placeholder"`) {
		t.Error("placeholders differ between the views")
	}
}

// Dependencies that form a cycle give an image without failure.
func TestSVGIso_Cycles(t *testing.T) {
	doc := renderIsoDoc(t, loadRealPlan(t, "diagram/arch-modules.json"), SVGOptions{})
	assertWellFormed(t, doc)

	plan := isoPlan(0)
	for _, n := range []string{"a", "b"} {
		plan.ResourceChanges = append(plan.ResourceChanges, terraform.ResourceChange{
			Address: "aws_instance." + n, Mode: "managed", Type: "aws_instance", Name: n,
			ProviderName: "registry.terraform.io/hashicorp/aws", Change: terraform.Change{Actions: []string{"create"}}})
	}
	ref := func(name, to string) terraform.ConfigResource {
		return terraform.ConfigResource{Mode: "managed", Type: "aws_instance", Name: name,
			Expressions: map[string]any{"x": map[string]any{"references": []any{to}}}}
	}
	root := &plan.Configuration.RootModule
	root.Resources = append(root.Resources, ref("a", "aws_instance.b.id"), ref("b", "aws_instance.a.id"))
	doc = renderIsoDoc(t, plan, SVGOptions{})
	assertWellFormed(t, doc)
	if n := len(parseEdges(t, doc)); n < 1 {
		t.Errorf("%d arrows for two resources that depend on each other", n)
	}
}

func diagramOptionsZero() diagram.Options { return diagram.Options{} }

func layoutIsoFor(s *diagram.Scene) { diagram.LayoutIso(s) }
