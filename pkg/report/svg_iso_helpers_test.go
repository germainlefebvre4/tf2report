package report

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// isoPlan builds a plan with one VPC, three subnets and n resources spread over the
// subnets, a bucket, a queue and an IAM role. Configuration references give the
// resources edges, so arrows exist.
func isoPlan(n int) *terraform.Plan {
	plan := &terraform.Plan{FormatVersion: "1.2", Configuration: &terraform.Configuration{}}
	add := func(typ, name string, actions []string, refs ...string) {
		plan.ResourceChanges = append(plan.ResourceChanges, terraform.ResourceChange{
			Address: typ + "." + name, Mode: "managed", Type: typ, Name: name,
			ProviderName: "registry.terraform.io/hashicorp/aws", Change: terraform.Change{Actions: actions},
		})
		r := terraform.ConfigResource{Mode: "managed", Type: typ, Name: name}
		if len(refs) > 0 {
			list := make([]any, len(refs))
			for i, s := range refs {
				list[i] = s
			}
			r.Expressions = map[string]any{"x": map[string]any{"references": list}}
		}
		plan.Configuration.RootModule.Resources = append(plan.Configuration.RootModule.Resources, r)
	}
	create := []string{"create"}
	add("aws_vpc", "main", create)
	for i := range 3 {
		add("aws_subnet", fmt.Sprintf("s%d", i), create, "aws_vpc.main.id")
	}
	add("aws_s3_bucket", "assets", create)
	add("aws_sqs_queue", "jobs", create)
	add("aws_iam_role", "app", []string{"no-op"})
	actions := [][]string{create, {"update"}, {"delete"}, {"delete", "create"}, {"no-op"}}
	for i := range n {
		name := fmt.Sprintf("web%d", i)
		refs := []string{fmt.Sprintf("aws_subnet.s%d.id", i%3)}
		if i%4 == 1 {
			refs = append(refs, "aws_s3_bucket.assets.id")
		}
		if i%5 == 2 {
			refs = append(refs, "aws_sqs_queue.jobs.id")
		}
		if i >= 3 && i%3 == 0 {
			refs = append(refs, fmt.Sprintf("aws_instance.web%d.id", i-3))
		}
		add("aws_instance", name, actions[i%len(actions)], refs...)
	}
	return plan
}

// renderIsoDoc renders a plan in the isometric style and fails on error.
func renderIsoDoc(t *testing.T, plan *terraform.Plan, opts SVGOptions) string {
	t.Helper()

	opts.Style = StyleIsometric
	return renderSVG(t, plan, opts)
}

// isoBox is an element with a data-bbox attribute, in image pixels.
type isoBoxEl struct {
	Class, ID  string
	X, Y, W, H int
}

func (b isoBoxEl) rect() rectPx { return rectPx{b.X, b.Y, b.W, b.H} }

var bboxRe = regexp.MustCompile(`<(?:g|text) class="([^"]*)"[^>]*data-bbox="(-?\d+),(-?\d+),(\d+),(\d+)"`)

// parseBoxes returns every element with a data-bbox attribute, in document order.
func parseBoxes(t *testing.T, doc string) []isoBoxEl {
	t.Helper()

	var out []isoBoxEl
	for _, m := range bboxRe.FindAllStringSubmatch(doc, -1) {
		v := make([]int, 4)
		for i := range v {
			n, err := strconv.Atoi(m[2+i])
			if err != nil {
				t.Fatalf("bad bbox %q: %v", m[0], err)
			}
			v[i] = n
		}
		out = append(out, isoBoxEl{Class: m[1], X: v[0], Y: v[1], W: v[2], H: v[3]})
	}
	return out
}

// boxesOfClass keeps the boxes whose class starts with the prefix.
func boxesOfClass(boxes []isoBoxEl, prefix string) []isoBoxEl {
	var out []isoBoxEl
	for _, b := range boxes {
		if strings.HasPrefix(b.Class, prefix) {
			out = append(out, b)
		}
	}
	return out
}

var polylineRe = regexp.MustCompile(`<polyline class="edge" data-from="([^"]*)" data-to="([^"]*)" points="([^"]*)"`)

// isoEdge is an arrow of a document.
type isoEdge struct {
	From, To string
	Pts      []point
}

func parseEdges(t *testing.T, doc string) []isoEdge {
	t.Helper()

	var out []isoEdge
	for _, m := range polylineRe.FindAllStringSubmatch(doc, -1) {
		e := isoEdge{From: m[1], To: m[2]}
		for _, p := range strings.Fields(m[3]) {
			xy := strings.Split(p, ",")
			x, err1 := strconv.Atoi(xy[0])
			y, err2 := strconv.Atoi(xy[1])
			if err1 != nil || err2 != nil {
				t.Fatalf("bad point %q", p)
			}
			e.Pts = append(e.Pts, point{x, y})
		}
		out = append(out, e)
	}
	return out
}

// nameRe extracts the fixed-order elements of a class from a document.
func countClass(doc, class string) int {
	return strings.Count(doc, `class="`+class+`"`) + strings.Count(doc, `class="`+class+` `)
}

var slabLineRe = regexp.MustCompile(`class="slab-label" data-bbox="[^"]*" data-line="(-?\d+),(-?\d+),(-?\d+),(-?\d+)"`)

// slabLabelLines returns the middle line of every slab label, as two points.
func slabLabelLines(t *testing.T, doc string) [][2]point {
	t.Helper()

	var out [][2]point
	for _, m := range slabLineRe.FindAllStringSubmatch(doc, -1) {
		v := make([]int, 4)
		for i := range v {
			v[i], _ = strconv.Atoi(m[1+i])
		}
		out = append(out, [2]point{{v[0], v[1]}, {v[2], v[3]}})
	}
	if n := strings.Count(doc, `class="slab-label"`); len(out) != n {
		t.Fatalf("parsed %d of %d slab labels: the markup changed, the overlap checks would pass vacuously", len(out), n)
	}
	return out
}

// hitsSlabLabel tells whether a rectangle touches the text of a slab label: its
// middle line, thickened by half the text height.
func hitsSlabLabel(line [2]point, r rectPx) bool {
	return segHitsRect(line[0], line[1], r.inflate(baseFont/2))
}

// isoWith returns the default options changed by f.
func isoWith(f func(*IsoOptions)) IsoOptions {
	o := DefaultIsoOptions()
	f(&o)
	return o
}

// slotsOf returns the geometry of every block of a plan in the isometric style.
func slotsOf(t *testing.T, plan *terraform.Plan) []slotGeo {
	t.Helper()

	scene := isoScene(t, plan, diagramOptionsZero())
	layoutIsoFor(scene)
	return newIsoGeometry(scene.Iso).slots
}
