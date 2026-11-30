package diagram

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

type rect struct{ x, y, w, h int }

func overlaps(a, b rect) bool {
	return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
}

func checkNoOverlap(t *testing.T, rects []rect, label string) {
	t.Helper()

	for i := range rects {
		for j := i + 1; j < len(rects); j++ {
			if overlaps(rects[i], rects[j]) {
				t.Errorf("%s: %+v overlaps %+v", label, rects[i], rects[j])
			}
		}
	}
}

func inside(x, y, w, h int, c *Container) bool {
	return x >= c.X && y >= c.Y && x+w <= c.X+c.W && y+h <= c.Y+c.H
}

// assertContainer checks that no two siblings overlap and that every child lies inside its parent.
func assertContainer(t *testing.T, c *Container) {
	t.Helper()

	var rects []rect
	for _, n := range c.Nodes {
		rects = append(rects, rect{n.X, n.Y, n.W, n.H})
		if !inside(n.X, n.Y, n.W, n.H, c) {
			t.Errorf("node %s is outside %s", n.Address, c.ID)
		}
	}
	if c.Backing != nil {
		rects = append(rects, rect{c.Backing.X, c.Backing.Y, c.Backing.W, c.Backing.H})
	}
	for _, ch := range c.Children {
		rects = append(rects, rect{ch.X, ch.Y, ch.W, ch.H})
		if !inside(ch.X, ch.Y, ch.W, ch.H, c) {
			t.Errorf("child %s is outside %s", ch.ID, c.ID)
		}
		assertContainer(t, ch)
	}
	checkNoOverlap(t, rects, c.ID)
}

// assertNoOverlap checks the whole scene, top level included.
func assertNoOverlap(t *testing.T, s *Scene) {
	t.Helper()

	var top []rect
	for _, c := range s.Containers {
		top = append(top, rect{c.X, c.Y, c.W, c.H})
		assertContainer(t, c)
	}
	checkNoOverlap(t, top, "top level")
}

func TestLayoutArchitectureFixtures(t *testing.T) {
	for _, name := range archFixtures {
		t.Run(name, func(t *testing.T) {
			s := archScene(t, "diagram/"+name+".json", Options{})
			assertNoOverlap(t, s)
			if s.Width <= 0 || s.Height <= 0 {
				t.Errorf("empty box %dx%d", s.Width, s.Height)
			}
			for _, e := range s.Edges {
				if len(e.Points) != 4 {
					t.Errorf("edge %s has %d points", e.From.Address, len(e.Points))
				}
			}
		})
	}
}

func TestLayoutArchitectureHeaderStrip(t *testing.T) {
	s := archScene(t, "diagram/arch-aws.json", Options{})
	var walk func(c *Container)
	walk = func(c *Container) {
		if b := c.Backing; b != nil {
			if b.X != c.X || b.Y != c.Y || b.W != c.W || b.H != NodeH {
				t.Errorf("%s: header box %+v is not the strip of its container %+v", b.Address, b, c)
			}
		}
		for _, ch := range c.Children {
			walk(ch)
		}
	}
	for _, c := range s.Containers {
		walk(c)
	}
}

// manySubnets builds a plan with one network and n subnets, each holding an instance.
func manySubnets(n int) *terraform.Plan {
	items := []item{{address: "aws_vpc.main"}}
	for i := 0; i < n; i++ {
		sub := fmt.Sprintf("aws_subnet.s%02d", i)
		items = append(items, item{address: sub, refs: []string{"aws_vpc.main.id"}},
			item{address: fmt.Sprintf("aws_instance.i%02d", i), refs: []string{sub + ".id"}})
	}
	return planFrom(items...)
}

func TestLayoutArchitectureChildrenWrap(t *testing.T) {
	scene, err := Build(manySubnets(7), Options{View: ViewArchitecture})
	if err != nil {
		t.Fatal(err)
	}
	Layout(scene)
	assertNoOverlap(t, scene)
	rows := map[int]int{}
	for _, ch := range scene.Containers[0].Children {
		rows[ch.Y]++
	}
	if len(rows) != 3 {
		t.Errorf("7 subnets must wrap in 3 rows of at most 3, got rows %v", rows)
	}
	for y, count := range rows {
		if count > maxChildrenPerRow {
			t.Errorf("row %d holds %d subnets", y, count)
		}
	}
}

func TestLayoutArchitectureLargeSceneNoOverlap(t *testing.T) {
	scene, err := Build(manySubnets(60), Options{View: ViewArchitecture})
	if err != nil {
		t.Fatal(err)
	}
	Layout(scene)
	assertNoOverlap(t, scene)
}

func TestLayoutArchitectureDeterministicAndIgnoresDetail(t *testing.T) {
	geometry := func(s *Scene) []int {
		var out []int
		for _, n := range s.Nodes {
			out = append(out, n.X, n.Y, n.W, n.H)
		}
		var walk func(c *Container)
		walk = func(c *Container) {
			out = append(out, c.X, c.Y, c.W, c.H)
			for _, ch := range c.Children {
				walk(ch)
			}
		}
		for _, c := range s.Containers {
			walk(c)
		}
		return append(out, s.Width, s.Height)
	}
	a := archScene(t, "diagram/arch-aws.json", Options{})
	b := archScene(t, "diagram/arch-aws.json", Options{})
	if !reflect.DeepEqual(geometry(a), geometry(b)) {
		t.Error("layout is not deterministic")
	}
	for _, n := range b.Nodes {
		n.Detail = &Detail{Reason: "changed"}
	}
	Layout(b)
	if !reflect.DeepEqual(geometry(a), geometry(b)) {
		t.Error("layout depends on Node.Detail")
	}
}
