package diagram

import (
	"reflect"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// hiddenNetwork is a plan whose network and subnet are filtered out of the changes
// (a type filter keeps only the instance) but still sit in the configuration.
func hiddenNetwork() *terraform.Plan {
	plan := planFrom(
		item{address: "aws_vpc.main"},
		item{address: "aws_subnet.a", refs: []string{"aws_vpc.main.id"}},
		item{address: "aws_instance.i", refs: []string{"aws_subnet.a.id"}},
		item{address: "aws_s3_bucket.b"},
	)
	plan.ResourceChanges = terraform.FilterByType(plan.ResourceChanges, []string{"aws_instance"})
	return plan
}

func TestPlaceholderForHiddenNetworkAndSubnet(t *testing.T) {
	scene, err := Build(hiddenNetwork(), Options{View: ViewArchitecture, TypeFiltered: true})
	if err != nil {
		t.Fatal(err)
	}
	Layout(scene)
	if got, want := homes(scene)["aws_instance.i"], "[aws_vpc.main] > [aws_subnet.a]"; got != want {
		t.Errorf("instance sits in %q, want %q", got, want)
	}
	net := scene.Containers[0]
	if !net.Placeholder || net.Backing != nil || net.Kind != KindNetwork || net.Label != "aws_vpc.main" {
		t.Errorf("unexpected network placeholder: %+v", net)
	}
	if sub := net.Children[0]; !sub.Placeholder || sub.Backing != nil || sub.Kind != KindSubnet {
		t.Errorf("unexpected subnet placeholder: %+v", sub)
	}
	if len(scene.Nodes) != 1 {
		t.Errorf("placeholders are not nodes, got %d nodes", len(scene.Nodes))
	}
}

func TestNoPlaceholderWhenDrawn(t *testing.T) {
	for _, name := range archFixtures {
		s := archScene(t, "diagram/"+name+".json", Options{})
		var walk func(c *Container)
		walk = func(c *Container) {
			if c.Placeholder {
				t.Errorf("%s: unexpected placeholder %s", name, c.Label)
			}
			for _, ch := range c.Children {
				walk(ch)
			}
		}
		for _, c := range s.Containers {
			walk(c)
		}
	}
}

func TestEmptyPlaceholdersAreNotDrawn(t *testing.T) {
	plan := planFrom(
		item{address: "aws_vpc.main"},
		item{address: "aws_vpc.other"},
		item{address: "aws_subnet.a", refs: []string{"aws_vpc.main.id", "aws_vpc.other.id"}},
		item{address: "aws_s3_bucket.b"},
	)
	plan.ResourceChanges = terraform.FilterByType(plan.ResourceChanges, []string{"aws_s3_bucket"})
	scene, err := Build(plan, Options{View: ViewArchitecture, TypeFiltered: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := []string{homes(scene)["aws_s3_bucket.b"]}; !reflect.DeepEqual(got, []string{"group:Storage"}) || len(scene.Containers) != 1 {
		t.Errorf("only the storage group expected, got %v and %d containers", got, len(scene.Containers))
	}
}
