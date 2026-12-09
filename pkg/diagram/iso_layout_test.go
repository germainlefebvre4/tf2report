package diagram

import (
	"fmt"
	"reflect"
	"sort"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

func isoSceneOf(t *testing.T, plan *terraform.Plan) *Scene {
	t.Helper()

	scene, err := Build(plan, Options{View: ViewArchitecture})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	LayoutIso(scene)
	if scene.Iso == nil {
		t.Fatal("LayoutIso left Scene.Iso nil")
	}
	return scene
}

// manyPlan builds a plan with n instances in one subnet of one network, so the floor grows.
func manyPlan(n int) *terraform.Plan {
	var changes []terraform.ResourceChange
	changes = append(changes, rc("aws_vpc.main", "aws", "create"), rc("aws_subnet.s", "aws", "create"))
	for i := range n {
		changes = append(changes, rc(fmt.Sprintf("aws_instance.i%02d", i), "aws", "create"))
	}
	plan := planOf(changes...)
	plan.Configuration = &terraform.Configuration{}
	root := &plan.Configuration.RootModule
	root.Resources = append(root.Resources,
		terraform.ConfigResource{Mode: "managed", Type: "aws_vpc", Name: "main"},
		terraform.ConfigResource{Mode: "managed", Type: "aws_subnet", Name: "s",
			Expressions: map[string]any{"v": map[string]any{"references": []any{"aws_vpc.main.id"}}}})
	for i := range n {
		root.Resources = append(root.Resources, terraform.ConfigResource{Mode: "managed", Type: "aws_instance", Name: fmt.Sprintf("i%02d", i),
			Expressions: map[string]any{"s": map[string]any{"references": []any{"aws_subnet.s.id"}}}})
	}
	return plan
}

func isoRectOverlap(a, b IsoRect) bool {
	return a.GX < b.GX+b.GW && b.GX < a.GX+a.GW && a.GY < b.GY+b.GD && b.GY < a.GY+a.GD
}

func floorRect(f *IsoFloor) IsoRect { return IsoRect{f.GX, f.GY, f.GW, f.GD} }

func rectInside(in, out IsoRect) bool {
	return in.GX >= out.GX && in.GY >= out.GY && in.GX+in.GW <= out.GX+out.GW && in.GY+in.GD <= out.GY+out.GD
}

// assertIsoScene checks the structural rules of a placement.
func assertIsoScene(t *testing.T, s *Scene) {
	t.Helper()

	iso := s.Iso
	// Every drawn resource has exactly one slot, except the ones that back a container.
	slots := map[*Node]int{}
	for _, sl := range iso.Slots {
		slots[sl.Node]++
	}
	for _, n := range s.Nodes {
		want := 1
		if n.Backs != nil {
			want = 0
		}
		if slots[n] != want {
			t.Errorf("%s has %d slots, want %d", n.Address, slots[n], want)
		}
	}
	// No two slots overlap and each lies inside the content area of its floor.
	for i, a := range iso.Slots {
		ra := IsoRect{a.GX, a.GY, SlotCells, SlotCells}
		if !rectInside(ra, a.Floor.Content()) {
			t.Errorf("slot of %s lies outside the content of its floor", a.Node.Address)
		}
		for _, b := range iso.Slots[i+1:] {
			if isoRectOverlap(ra, IsoRect{b.GX, b.GY, SlotCells, SlotCells}) {
				t.Errorf("slots of %s and %s overlap", a.Node.Address, b.Node.Address)
			}
		}
	}
	// A child floor lies inside the content of its parent; siblings keep FloorGap apart.
	byParent := map[*IsoFloor][]*IsoFloor{}
	for i := range iso.Floors {
		f := &iso.Floors[i]
		if f.Parent != nil {
			if !rectInside(floorRect(f), f.Parent.Content()) {
				t.Errorf("floor %s lies outside the content of its parent", f.Container.Label)
			}
			if f.Level != f.Parent.Level+1 {
				t.Errorf("floor %s has level %d under level %d", f.Container.Label, f.Level, f.Parent.Level)
			}
		} else if f.Level != 0 {
			t.Errorf("top-level floor %s has level %d", f.Container.Label, f.Level)
		}
		byParent[f.Parent] = append(byParent[f.Parent], f)
		if f.GW < MinFloorWidth {
			t.Errorf("floor %s is %d wide, minimum %d", f.Container.Label, f.GW, MinFloorWidth)
		}
		if h := f.Header; h.GY+h.GD != f.GY+f.GD || h.GD != HeaderRows || h.GW != f.GW {
			t.Errorf("floor %s has header %+v", f.Container.Label, h)
		}
	}
	for _, sibs := range byParent {
		for i, a := range sibs {
			for _, b := range sibs[i+1:] {
				grown := IsoRect{a.GX - FloorGap + 1, a.GY - FloorGap + 1, a.GW + 2*FloorGap - 2, a.GD + 2*FloorGap - 2}
				if isoRectOverlap(grown, floorRect(b)) {
					t.Errorf("floors %s and %s are closer than %d cells", a.Container.Label, b.Container.Label, FloorGap)
				}
			}
		}
	}
	// A slot never shares a floor area with a child floor.
	for _, sl := range iso.Slots {
		for i := range iso.Floors {
			f := &iso.Floors[i]
			if f.Parent == sl.Floor && isoRectOverlap(IsoRect{sl.GX, sl.GY, SlotCells, SlotCells}, floorRect(f)) {
				t.Errorf("slot of %s overlaps child floor %s", sl.Node.Address, f.Container.Label)
			}
		}
	}
	// The bounding box holds everything.
	for i := range iso.Floors {
		f := &iso.Floors[i]
		if f.GX+f.GW > iso.Width || f.GY+f.GD > iso.Depth {
			t.Errorf("floor %s leaves the bounding box %dx%d", f.Container.Label, iso.Width, iso.Depth)
		}
	}
}

func TestLayoutIso_Fixtures(t *testing.T) {
	for _, name := range archFixtures {
		t.Run(name, func(t *testing.T) {
			s := isoSceneOf(t, loadDiagramFixture(t, "diagram/"+name+".json"))
			assertIsoScene(t, s)

			// Backed containers are floors, and their resource has no slot.
			for i := range s.Iso.Floors {
				c := s.Iso.Floors[i].Container
				if c.Backing != nil {
					for _, sl := range s.Iso.Slots {
						if sl.Node == c.Backing {
							t.Errorf("%s backs a container and has a slot", c.Backing.Address)
						}
					}
				}
			}
			// The placement is deterministic.
			again := isoSceneOf(t, loadDiagramFixture(t, "diagram/"+name+".json"))
			if !sameIso(s.Iso, again.Iso) {
				t.Error("two runs give different placements")
			}
		})
	}
}

func sameIso(a, b *IsoScene) bool {
	key := func(s *IsoScene) []string {
		var out []string
		for _, f := range s.Floors {
			out = append(out, fmt.Sprintf("F %s %d %d %d %d %d", f.Container.Label, f.GX, f.GY, f.GW, f.GD, f.Level))
		}
		for _, sl := range s.Slots {
			out = append(out, fmt.Sprintf("S %s %d %d", sl.Node.Address, sl.GX, sl.GY))
		}
		return append(out, fmt.Sprintf("%d %d %v", s.Width, s.Depth, s.Empty))
	}
	return reflect.DeepEqual(key(a), key(b))
}

func TestLayoutIso_Rows(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		wantCols int
	}{
		{"one", 1, 1},
		{"four", 4, 2},
		{"nine", 9, 3},
		{"seventeen", 17, MaxSlotCols},
		{"forty", 40, MaxSlotCols},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := isoSceneOf(t, manyPlan(tc.n))
			assertIsoScene(t, s)
			cols := map[int]bool{}
			for _, sl := range s.Iso.Slots {
				cols[sl.GX] = true
			}
			if len(cols) != tc.wantCols {
				t.Errorf("%d slot columns, want %d", len(cols), tc.wantCols)
			}
			// Direct resources are ordered by (layer, address) in row-major order.
			var inSubnet []IsoSlot
			for _, sl := range s.Iso.Slots {
				if sl.Floor.Container.Backing != nil && sl.Floor.Container.Backing.Address == "aws_subnet.s" {
					inSubnet = append(inSubnet, sl)
				}
			}
			if len(inSubnet) != tc.n {
				t.Fatalf("%d slots in the subnet, want %d", len(inSubnet), tc.n)
			}
			sorted := sort.SliceIsSorted(inSubnet, func(i, j int) bool {
				a, b := inSubnet[i], inSubnet[j]
				if a.GY != b.GY {
					return a.GY < b.GY
				}
				return a.GX < b.GX
			})
			if !sorted {
				t.Error("slots are not in row-major order")
			}
			for i := 1; i < len(inSubnet); i++ {
				a, b := inSubnet[i-1].Node, inSubnet[i].Node
				if a.Layer > b.Layer || (a.Layer == b.Layer && a.Address > b.Address) {
					t.Errorf("%s comes before %s against the (layer, address) order", a.Address, b.Address)
				}
			}
		})
	}
}

func TestLayoutIso_FloorRows(t *testing.T) {
	// Seven top-level groups: rows of at most MaxTopCols along the floor.
	changes := []terraform.ResourceChange{
		rc("aws_instance.a", "aws", "create"), rc("aws_s3_bucket.b", "aws", "create"), rc("aws_sqs_queue.c", "aws", "create"),
		rc("aws_iam_role.d", "aws", "create"), rc("aws_route53_zone.e", "aws", "create"), rc("aws_cloudwatch_log_group.f", "aws", "create"),
		rc("aws_unknown_thing.g", "aws", "create"),
	}
	s := isoSceneOf(t, planOf(changes...))
	assertIsoScene(t, s)
	rows := map[int]int{}
	for _, f := range s.Iso.Floors {
		if f.Parent == nil {
			rows[f.GY]++
		}
	}
	for y, n := range rows {
		if n > MaxTopCols {
			t.Errorf("row at depth %d has %d floors, max %d", y, n, MaxTopCols)
		}
	}
	if len(rows) != (7+MaxTopCols-1)/MaxTopCols {
		t.Errorf("%d rows, want %d", len(rows), (7+MaxTopCols-1)/MaxTopCols)
	}
}

func TestLayoutIso_ChildRows(t *testing.T) {
	changes := []terraform.ResourceChange{rc("aws_vpc.main", "aws", "create")}
	plan := planOf(changes...)
	plan.Configuration = &terraform.Configuration{}
	root := &plan.Configuration.RootModule
	root.Resources = append(root.Resources, terraform.ConfigResource{Mode: "managed", Type: "aws_vpc", Name: "main"})
	for i := range 7 {
		name := fmt.Sprintf("s%d", i)
		plan.ResourceChanges = append(plan.ResourceChanges, rc("aws_subnet."+name, "aws", "create"))
		root.Resources = append(root.Resources, terraform.ConfigResource{Mode: "managed", Type: "aws_subnet", Name: name,
			Expressions: map[string]any{"v": map[string]any{"references": []any{"aws_vpc.main.id"}}}})
	}
	s := isoSceneOf(t, plan)
	assertIsoScene(t, s)
	rows := map[int]int{}
	for _, f := range s.Iso.Floors {
		if f.Parent != nil {
			rows[f.GY]++
		}
	}
	if len(rows) != 3 {
		t.Errorf("%d child rows for 7 subnets, want 3", len(rows))
	}
	for y, n := range rows {
		if n > MaxChildCols {
			t.Errorf("child row at depth %d has %d floors, max %d", y, n, MaxChildCols)
		}
	}
}

func TestLayoutIso_EdgeCases(t *testing.T) {
	t.Run("empty scene", func(t *testing.T) {
		s := isoSceneOf(t, planOf())
		if !s.Iso.Empty || len(s.Iso.Floors) != 0 || len(s.Iso.Slots) != 0 {
			t.Errorf("got %+v", s.Iso)
		}
	})
	t.Run("one resource, no container of its own", func(t *testing.T) {
		s := isoSceneOf(t, planOf(rc("aws_instance.a", "aws", "create")))
		assertIsoScene(t, s)
		if len(s.Iso.Floors) != 1 || len(s.Iso.Slots) != 1 {
			t.Errorf("%d floors and %d slots, want 1 and 1", len(s.Iso.Floors), len(s.Iso.Slots))
		}
	})
	t.Run("the flat layouts leave Iso nil", func(t *testing.T) {
		scene, err := Build(planOf(rc("aws_instance.a", "aws", "create")), Options{View: ViewArchitecture})
		if err != nil {
			t.Fatal(err)
		}
		Layout(scene)
		if scene.Iso != nil {
			t.Error("Layout must not fill Iso")
		}
	})
	t.Run("the Detail is never read", func(t *testing.T) {
		plan := loadDiagramFixture(t, "diagram/arch-aws.json")
		a := isoSceneOf(t, plan)
		b, err := Build(plan, Options{View: ViewArchitecture})
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range b.Nodes {
			n.Detail = nil
		}
		LayoutIso(b)
		if !sameIso(a.Iso, b.Iso) {
			t.Error("the placement depends on the Detail")
		}
	})
}

func TestBalancedCols(t *testing.T) {
	for _, c := range []struct{ n, max, want int }{
		{1, 3, 1}, {2, 3, 2}, {3, 3, 3},
		{4, 3, 2}, // two rows of two, not three and a lone floor
		{5, 3, 3}, {6, 3, 3}, {7, 3, 3},
		{8, 3, 3}, {9, 3, 3}, {10, 3, 3},
	} {
		if got := balancedCols(c.n, c.max); got != c.want {
			t.Errorf("balancedCols(%d, %d) = %d, want %d", c.n, c.max, got, c.want)
		}
		if got := balancedCols(c.n, c.max); got > c.max || got < 1 {
			t.Errorf("balancedCols(%d, %d) = %d outside 1..%d", c.n, c.max, got, c.max)
		}
	}
}
