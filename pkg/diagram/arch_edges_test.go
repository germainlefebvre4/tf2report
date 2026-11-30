package diagram

import (
	"reflect"
	"sort"
	"testing"
)

func TestArchEdgesFixture(t *testing.T) {
	s := archScene(t, "diagram/arch-aws.json", Options{})
	got := edgePairs(s)
	want := []string{
		"aws_db_instance.main -> aws_db_subnet_group.db",
		"aws_db_subnet_group.db -> aws_subnet.private",
		"aws_db_subnet_group.db -> aws_subnet.public",
		"aws_lb.front -> aws_subnet.private",
		"aws_lb.front -> aws_subnet.public",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("edges = %v, want %v", got, want)
	}
	if !sort.StringsAreSorted(got) {
		t.Error("edges must be sorted by (from, to)")
	}
}

func TestArchEdgesDropContainmentAndDeleted(t *testing.T) {
	plan := planFrom(
		item{address: "aws_vpc.main"},
		item{address: "aws_subnet.a", refs: []string{"aws_vpc.main.id"}},
		item{address: "aws_instance.i", refs: []string{"aws_subnet.a.id", "aws_s3_bucket.b.id"}},
		item{address: "aws_s3_bucket.b"},
		item{address: "aws_instance.gone", action: "delete", refs: []string{"aws_s3_bucket.b.id"}},
		item{address: "aws_sqs_queue.q", refs: []string{"aws_instance.gone.id"}},
	)
	s, err := Build(plan, Options{View: ViewArchitecture})
	if err != nil {
		t.Fatal(err)
	}
	got := edgePairs(s)
	want := []string{"aws_instance.i -> aws_s3_bucket.b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("edges = %v, want %v (no containment, none from or to a deleted node)", got, want)
	}
}

func TestArchEdgesNoEdgeToModuleContainer(t *testing.T) {
	for _, name := range archFixtures {
		s := archScene(t, "diagram/"+name+".json", Options{})
		for _, e := range s.Edges {
			if e.ToContainer != nil || e.To == nil {
				t.Errorf("%s: edge from %s ends at a container", name, e.From.Address)
			}
		}
	}
}

func TestArchEdgesEndOnHeaderStrip(t *testing.T) {
	s := archScene(t, "diagram/arch-aws.json", Options{})
	checked := 0
	for _, e := range s.Edges {
		if e.To.Backs == nil {
			continue
		}
		checked++
		end := e.Points[3]
		c := e.To.Backs
		if end.X != c.X+c.W || end.Y != c.Y+NodeH/2 {
			t.Errorf("edge to %s ends at %+v, want the right side of its header strip", e.To.Address, end)
		}
	}
	if checked == 0 {
		t.Error("expected edges that end at a backed node")
	}
}
