package diagram

import (
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

func TestFallbackUnknownProviderAndType(t *testing.T) {
	plan := planOf(
		rc("foo_widget.a", "registry.terraform.io/acme/foo", "create"),
		rc("foo_message_queue.q", "registry.terraform.io/acme/foo", "create"),
		rc("foo_db_cluster.d", "registry.terraform.io/acme/foo", "create"),
	)
	got := archHomes(t, plan, Options{})
	want := map[string]string{
		"foo_widget.a":        "group:Other",
		"foo_message_queue.q": "group:Messaging",
		"foo_db_cluster.d":    "group:Data",
	}
	for addr, w := range want {
		if got[addr] != w {
			t.Errorf("%s sits in %q, want %q", addr, got[addr], w)
		}
	}
}

func TestFallbackLegacyPlanHasGroupsOnly(t *testing.T) {
	scene, err := Build(loadDiagramFixture(t, "legacy-format.json"), Options{View: ViewArchitecture})
	if err != nil {
		t.Fatal(err)
	}
	Layout(scene)
	for _, c := range scene.Containers {
		if c.Kind != KindGroup {
			t.Errorf("legacy plan must give groups only, got %s", c.Kind)
		}
	}
	if len(scene.Edges) != 0 {
		t.Errorf("no configuration, no edge, got %v", edgePairs(scene))
	}
}

func TestFallbackNoChangeAndEmptyPlans(t *testing.T) {
	scene, err := Build(loadDiagramFixture(t, "terraform/no-changes.json"), Options{View: ViewArchitecture})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range scene.Nodes {
		if n.Status != StatusNoop {
			t.Errorf("%s: want no-op, got %s", n.Address, n.Status)
		}
	}
	if scene.Empty != (len(scene.Nodes) == 0) {
		t.Errorf("Empty = %v with %d nodes", scene.Empty, len(scene.Nodes))
	}

	empty, err := Build(&terraform.Plan{}, Options{View: ViewArchitecture})
	if err != nil {
		t.Fatal(err)
	}
	Layout(empty)
	if !empty.Empty || len(empty.Containers) != 0 || empty.Width != 0 || empty.Height != 0 {
		t.Errorf("an empty plan must give an empty scene: %+v", empty)
	}
	def, _ := Build(&terraform.Plan{}, Options{})
	if def.Empty != empty.Empty {
		t.Error("the empty flag must agree between views")
	}
}

func TestFallbackCyclesTerminate(t *testing.T) {
	plan := planFrom(
		item{address: "aws_a.x", refs: []string{"aws_b.y.id"}},
		item{address: "aws_b.y", refs: []string{"aws_a.x.id"}},
		item{address: "aws_subnet.s", refs: []string{"aws_vpc.v.id"}},
		item{address: "aws_vpc.v", refs: []string{"aws_subnet.s.id"}},
	)
	got := archHomes(t, plan, Options{})
	if len(got) != 4 {
		t.Errorf("every resource must be placed, got %v", got)
	}
	if got := homes(archScene(t, "diagram/cycle.json", Options{})); len(got) == 0 {
		t.Error("the cycle fixture must still draw")
	}
}

func TestFallbackDeletedNetworkAndSubnet(t *testing.T) {
	plan := planFrom(
		item{address: "aws_vpc.v", action: "delete"},
		item{address: "aws_subnet.s", action: "delete", refs: []string{"aws_vpc.v.id"}},
	)
	got := archHomes(t, plan, Options{})
	if got["aws_vpc.v"] != "aws_vpc.v" || got["aws_subnet.s"] != "aws_subnet.s" {
		t.Errorf("deleted network is a container and deleted subnet is standalone: %v", got)
	}
}
