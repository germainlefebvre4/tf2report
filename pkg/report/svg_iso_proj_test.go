package report

import (
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

func TestProject(t *testing.T) {
	tests := []struct {
		name         string
		gx, gy, z    int
		wantX, wantY int
	}{
		{"origin", 0, 0, 0, 0, 0},
		{"one step on the first axis", 1, 0, 0, 28, 16},
		{"one step on the second axis", 0, 1, 0, -28, 16},
		{"elevation moves up", 0, 0, 8, 0, -8},
		{"negative result", 0, 3, 0, -84, 48},
		{"negative cells", -2, -1, 0, -28, -48},
		{"far point stays exact", 1000, 3, 5, 997 * 28, 1003*16 - 5},
		{"diagonal has no horizontal drift", 4, 4, 0, 0, 128},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := project(tc.gx, tc.gy, tc.z); got != (point{tc.wantX, tc.wantY}) {
				t.Errorf("project(%d, %d, %d) = %+v, want {%d %d}", tc.gx, tc.gy, tc.z, got, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestProjectQ_MatchesProjectOnWholeCells(t *testing.T) {
	for gx := -3; gx <= 3; gx++ {
		for gy := -3; gy <= 3; gy++ {
			if project(gx, gy, 5) != projectQ(quarter*gx, quarter*gy, 5) {
				t.Errorf("(%d, %d): project and projectQ differ", gx, gy)
			}
		}
	}
	// A quarter cell is a whole number of pixels on both axes.
	if p := projectQ(1, 0, 0); p != (point{7, 4}) {
		t.Errorf("one quarter cell = %+v, want {7 4}", p)
	}
}

// The depth sort key is never tied for two different slots, and the order is back to front.
func TestDepthOrder(t *testing.T) {
	for name, plan := range isoCorpus(t) {
		t.Run(name, func(t *testing.T) {
			scene, err := diagram.Build(plan, diagram.Options{View: diagram.ViewArchitecture})
			if err != nil {
				t.Fatal(err)
			}
			diagram.LayoutIso(scene)
			g := newIsoGeometry(scene.Iso)
			order := g.depthOrder()
			if len(order) != len(scene.Iso.Slots) {
				t.Fatalf("%d slots in order, want %d", len(order), len(scene.Iso.Slots))
			}
			type key struct{ sum, gx, gy int }
			seen := map[key]bool{}
			prev := -1 << 30
			for _, s := range order {
				fp := s.slot.Footprint()
				sum := fp.GX + fp.GW + fp.GY + fp.GD
				k := key{sum, fp.GX, fp.GY}
				if seen[k] {
					t.Errorf("two slots share the sort key %+v", k)
				}
				seen[k] = true
				if sum < prev {
					t.Errorf("slot %s comes after a slot that is nearer", s.slot.Node.Address)
				}
				prev = sum
			}
		})
	}
}

func TestWrapLabel(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"web", []string{"web"}},
		{"exactly15chars!", []string{"exactly15chars!"}},
		{"aws_instance_web_server_0", []string{"aws_instance_", "web_server_0"}},
		{"abcdefghijklmnopqrstuvwxyz", []string{"abcdefghijklmno", "pqrstuvwxyz"}},
		{"abcdefghijklmnopqrstuvwxyzabcdefghij", []string{"abcdefghijklmno", "pqrstuvwxyzabc…"}},
		{"ééééééééééééééééééééé", []string{"ééééééééééééééé", "éééééé"}},
		{"", []string{""}},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got := wrapLabel(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("wrapLabel(%q) = %q, want %q", tc.in, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("line %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestSegHitsRect(t *testing.T) {
	r := rectPx{10, 10, 20, 10}
	tests := []struct {
		name string
		a, b point
		want bool
	}{
		{"inside", point{12, 12}, point{15, 15}, true},
		{"crossing", point{0, 15}, point{40, 15}, true},
		{"missing above", point{0, 0}, point{40, 5}, false},
		{"missing diagonally past a corner", point{0, 18}, point{12, 30}, false},
		{"touching the border", point{0, 10}, point{10, 10}, true},
		{"cutting a corner", point{5, 16}, point{16, 5}, true},
		{"far away", point{100, 100}, point{200, 100}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := segHitsRect(tc.a, tc.b, r); got != tc.want {
				t.Errorf("segHitsRect(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
