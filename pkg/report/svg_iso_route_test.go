package report

import (
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

func isoRouterFor(t *testing.T, plan *terraform.Plan, arrowWidth int) (*diagram.Scene, *isoGeometry, *router) {
	t.Helper()

	scene, err := diagram.Build(plan, diagram.Options{View: diagram.ViewArchitecture})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	diagram.LayoutIso(scene)
	g := newIsoGeometry(scene.Iso)
	return scene, g, newRouter(g, arrowWidth)
}

// onFootprint tells whether a lattice point lies in the closed footprint of a slot.
func onFootprint(g *isoGeometry, gx, gy int) bool {
	for _, s := range g.slots {
		fp := s.slot.Footprint()
		if gx >= fp.GX && gx <= fp.GX+fp.GW && gy >= fp.GY && gy <= fp.GY+fp.GD {
			return true
		}
	}
	return false
}

// A path exists between any two slots, of one floor and of two floors, and it keeps out of
// every footprint and every label.
func TestRoute_EveryPairOfSlots(t *testing.T) {
	_, g, r := isoRouterFor(t, isoPlan(12), 2)
	if len(g.slots) < 12 {
		t.Fatalf("only %d slots", len(g.slots))
	}
	for i := range g.slots {
		for j := range g.slots {
			if i == j {
				continue
			}
			from, to := g.slots[i].slot.Node, g.slots[j].slot.Node
			starts, _ := r.ports(from)
			goals, _ := r.ports(to)
			path := r.search(starts, goals)
			if path == nil {
				t.Errorf("no path from %s to %s", from.Address, to.Address)
				continue
			}
			for k, p := range path {
				gx, gy := p/r.d, p%r.d
				if k > 0 && k < len(path)-1 && onFootprint(g, gx, gy) {
					t.Errorf("%s -> %s enters a footprint at %d,%d", from.Address, to.Address, gx, gy)
				}
				if k+1 < len(path) {
					a := project(gx, gy, g.zArrow)
					b := project((path[k+1])/r.d, (path[k+1])%r.d, g.zArrow)
					for _, s := range g.slots {
						if segHitsRect(a, b, s.pad) {
							t.Errorf("%s -> %s crosses the label of %s", from.Address, to.Address, s.slot.Node.Address)
						}
					}
				}
			}
		}
	}
}

func TestRoute_NoFallbackOnTheCorpus(t *testing.T) {
	for name, plan := range isoCorpus(t) {
		t.Run(name, func(t *testing.T) {
			scene, g, _ := isoRouterFor(t, plan, 2)
			routes, fallbacks := routeIso(scene, g, 2)
			if fallbacks != 0 {
				t.Errorf("%d arrows fell back to a straight line", fallbacks)
			}
			want := 0
			for _, e := range scene.Edges {
				if e.To != nil {
					want++
				}
			}
			if len(routes) != want {
				t.Errorf("%d routes for %d edges", len(routes), want)
			}
			// Arrows are routed in (from, to) order, so the routes follow the edges.
			for i, e := range scene.Edges {
				if routes[i].from != e.From || routes[i].to != e.To {
					t.Fatalf("route %d is %s -> %s, edge is %s -> %s", i, routes[i].from.Address, routes[i].to.Address, e.From.Address, e.To.Address)
				}
			}
		})
	}
}

func TestRoute_Deterministic(t *testing.T) {
	plan := isoPlan(30)
	scene, g, _ := isoRouterFor(t, plan, 2)
	first, _ := routeIso(scene, g, 2)
	for range 20 {
		again, _ := routeIso(scene, g, 2)
		if len(again) != len(first) {
			t.Fatal("route count changed")
		}
		for i := range first {
			if !samePoints(first[i].pts, again[i].pts) {
				t.Fatalf("route %d changed between runs", i)
			}
		}
	}
}

func samePoints(a, b []point) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Every segment of an arrow follows an isometric axis (or is a vertical stem), and so does a
// fallback-free route as a whole.
func TestRoute_SegmentsFollowTheAxes(t *testing.T) {
	scene, g, _ := isoRouterFor(t, isoPlan(30), 2)
	routes, _ := routeIso(scene, g, 2)
	for _, r := range routes {
		for i := 0; i+1 < len(r.pts); i++ {
			dx, dy := r.pts[i+1].X-r.pts[i].X, r.pts[i+1].Y-r.pts[i].Y
			vertical := dx == 0
			axis1 := dx*isoHalfH == dy*isoHalfW  // along the first axis
			axis2 := dx*isoHalfH == -dy*isoHalfW // along the second axis
			if !vertical && !axis1 && !axis2 {
				t.Errorf("%s -> %s: segment %v -> %v leaves the axes", r.from.Address, r.to.Address, r.pts[i], r.pts[i+1])
			}
		}
	}
}

// Fewer bends win when paths have equal length: an arrow between two aligned slots is straight.
func TestRoute_StraightWhenAligned(t *testing.T) {
	scene, g, _ := isoRouterFor(t, isoPlan(0), 2)
	_ = scene
	r := newRouter(g, 2)
	// Two neighbors of one row of the same floor: a straight line exists between their ports.
	var a, b *slotGeo
	for i := range g.slots {
		for j := range g.slots {
			if i != j && g.slots[i].slot.Floor == g.slots[j].slot.Floor && g.slots[i].slot.GY == g.slots[j].slot.GY &&
				g.slots[j].slot.GX == g.slots[i].slot.GX+diagram.SlotCells {
				a, b = &g.slots[i], &g.slots[j]
			}
		}
	}
	if a == nil {
		t.Skip("no two neighbors in the plan")
	}
	starts, _ := r.ports(a.slot.Node)
	goals, _ := r.ports(b.slot.Node)
	path := r.search(starts, goals)
	if len(r.corners(path)) > 4 {
		t.Errorf("path between neighbors has %d corners", len(r.corners(path)))
	}
}

// An arrow towards a slab ends on the back edge of its header band, at the elevation of the
// slab: the first at the middle, the next ones beside it, never on the point of another arrow.
func TestRoute_EndsAtTheHeaderOfASlab(t *testing.T) {
	scene, g, _ := isoRouterFor(t, loadRealPlan(t, "diagram/arch-aws.json"), 2)
	routes, _ := routeIso(scene, g, 2)
	taken := map[point]string{}
	found, shared := false, false
	for _, rt := range routes {
		i, ok := g.byBacker[rt.to]
		if !ok {
			continue
		}
		found = true
		f := g.floors[i]
		mid := project(f.floor.GX+f.floor.GW/2, f.floor.GY+f.floor.GD-diagram.HeaderRows, f.zTop)
		last := rt.pts[len(rt.pts)-1]
		if _, seen := taken[last]; seen {
			t.Errorf("%s: two arrows end on the same point %v", rt.to.Address, last)
		}
		taken[last] = rt.to.Address
		// Same back edge: one cell along gx moves the point by (halfW, halfH) on screen.
		if dx := (last.X - mid.X) / isoHalfW; last.Y-mid.Y != dx*isoHalfH || abs(dx) > slabPortReach {
			t.Errorf("%s ends at %v, not within %d cells of the middle %v", rt.to.Address, last, slabPortReach, mid)
		}
		if last == mid {
			shared = true
		}
	}
	if !found {
		t.Fatal("the plan has no arrow towards a slab")
	}
	if !shared {
		t.Error("no arrow ends at the middle of a header band")
	}
}

// Parallel arrows along the same lattice path take distinct lanes; when lanes run out they share
// lane 0, and no arrow ever crosses a label.
func TestRoute_Lanes(t *testing.T) {
	for _, width := range []int{1, 2, 6} {
		_, g, r := isoRouterFor(t, isoPlan(12), width)
		// The first pair of slots, in order, whose path has interior runs: the first and the
		// last runs touch a port and never leave lane 0.
		var verts [][2]int
		var zFrom, zTo int
	pairs:
		for i := range g.slots {
			for j := len(g.slots) - 1; j > i; j-- {
				starts, zf := r.ports(g.slots[i].slot.Node)
				goals, zt := r.ports(g.slots[j].slot.Node)
				if v := r.corners(r.search(starts, goals)); len(v) >= 4 {
					verts, zFrom, zTo = v, zf, zt
					break pairs
				}
			}
		}
		if len(verts) < 4 {
			t.Fatalf("width %d: no pair of slots has a path with interior runs", width)
		}
		var polylines [][]point
		for range 8 {
			polylines = append(polylines, r.assemble(verts, zFrom, zTo))
		}
		distinct := 0
		for i, p := range polylines {
			dup := false
			for _, q := range polylines[:i] {
				if samePoints(p, q) {
					dup = true
				}
			}
			if !dup {
				distinct++
			}
			for k := 0; k+1 < len(p); k++ {
				for _, s := range g.slots {
					if segHitsRect(p[k], p[k+1], s.pad) {
						t.Errorf("width %d: arrow %d crosses the label of %s", width, i, s.slot.Node.Address)
					}
				}
			}
		}
		if distinct > maxLanes {
			t.Errorf("width %d: %d distinct lanes, at most %d", width, distinct, maxLanes)
		}
		if distinct < 2 {
			t.Errorf("width %d: parallel arrows all share one lane", width)
		}
	}
}

func TestRoute_LaneSpacing(t *testing.T) {
	for width, wantMin := range map[int]int{1: 6, 2: 6, 3: 9, 4: 12, 5: 15, 6: 18} {
		r := newRouter(&isoGeometry{iso: &diagram.IsoScene{}}, width)
		// One quarter cell is 6.9 pixels between parallel lines.
		if px := r.lane * 69 / 10; px < wantMin {
			t.Errorf("width %d: lane spacing %d px, want at least %d", width, px, wantMin)
		}
	}
}

// Dependencies that form a cycle are routed and drawn without failure.
func TestRoute_Cycle(t *testing.T) {
	plan := isoPlan(0)
	plan.ResourceChanges = append(plan.ResourceChanges,
		terraform.ResourceChange{Address: "aws_instance.a", Mode: "managed", Type: "aws_instance", Name: "a",
			ProviderName: "registry.terraform.io/hashicorp/aws", Change: terraform.Change{Actions: []string{"create"}}},
		terraform.ResourceChange{Address: "aws_instance.b", Mode: "managed", Type: "aws_instance", Name: "b",
			ProviderName: "registry.terraform.io/hashicorp/aws", Change: terraform.Change{Actions: []string{"create"}}})
	ref := func(typ, name, to string) terraform.ConfigResource {
		return terraform.ConfigResource{Mode: "managed", Type: typ, Name: name,
			Expressions: map[string]any{"x": map[string]any{"references": []any{to}}}}
	}
	root := &plan.Configuration.RootModule
	root.Resources = append(root.Resources, ref("aws_instance", "a", "aws_instance.b.id"), ref("aws_instance", "b", "aws_instance.a.id"))

	scene, g, _ := isoRouterFor(t, plan, 2)
	routes, fallbacks := routeIso(scene, g, 2)
	if fallbacks != 0 {
		t.Errorf("%d fallbacks", fallbacks)
	}
	pairs := map[string]bool{}
	for _, r := range routes {
		pairs[r.from.Address+">"+r.to.Address] = true
	}
	if len(scene.Edges) != len(routes) {
		t.Errorf("%d routes for %d edges", len(routes), len(scene.Edges))
	}
	again, _ := routeIso(scene, g, 2)
	for i := range routes {
		if !samePoints(routes[i].pts, again[i].pts) {
			t.Fatal("cycle routing is not deterministic")
		}
	}
}

// With every arrow lane exhausted at the widest arrow, the guarantee still holds on a plan
// with many parallel dependencies.
func TestRoute_LaneExhaustion(t *testing.T) {
	_, g, r := isoRouterFor(t, isoPlan(12), 6)
	from, to := g.slots[1].slot.Node, g.slots[len(g.slots)-2].slot.Node
	for i := range 8 {
		rt := r.route(from, to)
		if rt.fallback {
			t.Fatalf("arrow %d fell back", i)
		}
		for k := 0; k+1 < len(rt.pts); k++ {
			for _, s := range g.slots {
				if segHitsRect(rt.pts[k], rt.pts[k+1], s.pad) {
					t.Errorf("arrow %d crosses the label of %s", i, s.slot.Node.Address)
				}
			}
		}
	}
}

// samplesDist is an independent check of the distance between two segments: it samples
// both and keeps the smallest distance between two samples (square, in pixels).
func samplesDist(a, b, p, q point) float64 {
	best := 1e18
	n := func(u, v point) int { return max(abs(u.X-v.X), abs(u.Y-v.Y)) + 1 }
	for i := 0; i <= n(a, b); i++ {
		x := float64(a.X) + float64(b.X-a.X)*float64(i)/float64(n(a, b))
		y := float64(a.Y) + float64(b.Y-a.Y)*float64(i)/float64(n(a, b))
		for j := 0; j <= n(p, q); j++ {
			u := float64(p.X) + float64(q.X-p.X)*float64(j)/float64(n(p, q))
			v := float64(p.Y) + float64(q.Y-p.Y)*float64(j)/float64(n(p, q))
			best = min(best, (x-u)*(x-u)+(y-v)*(y-v))
		}
	}
	return best
}

// No arrow, stems included, comes within half a text height of the text of a slab label
// (guarantee 2 of the isometric contract).
func TestRoute_NeverCrossesASlabLabel(t *testing.T) {
	for name, plan := range isoCorpus(t) {
		t.Run(name, func(t *testing.T) {
			scene, g, _ := isoRouterFor(t, plan, 2)
			routes, _ := routeIso(scene, g, 2)
			limit := float64(baseFont/2) * float64(baseFont/2)
			checked := 0
			for _, rt := range routes {
				for _, f := range g.floors {
					h := g.header(f, f.floor.Container.Backing != nil)
					for i := 0; i+1 < len(rt.pts); i++ {
						checked++
						if samplesDist(rt.pts[i], rt.pts[i+1], h.from, h.to) < limit {
							t.Errorf("%s -> %s crosses the label of %q", rt.from.Address, rt.to.Address, h.name)
						}
					}
				}
			}
			if len(routes) > 0 && checked == 0 {
				t.Error("nothing checked")
			}
		})
	}
}
