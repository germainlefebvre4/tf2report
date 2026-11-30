package diagram

import (
	"reflect"
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

const awsProvider = "registry.terraform.io/hashicorp/aws"

// item is one resource of an in-test plan: its address, action and references.
type item struct {
	address string
	action  string
	refs    []string
}

// planFrom builds a plan with a resource change and a configuration entry per item.
func planFrom(items ...item) *terraform.Plan {
	plan := &terraform.Plan{Configuration: &terraform.Configuration{}}
	for _, it := range items {
		action := it.action
		if action == "" {
			action = "create"
		}
		plan.ResourceChanges = append(plan.ResourceChanges, rc(it.address, awsProvider, action))
		a := terraform.ParseAddress(it.address)
		plan.Configuration.RootModule.Resources = append(plan.Configuration.RootModule.Resources, res(a.Type, a.Name, it.refs...))
	}
	return plan
}

func archHomes(t *testing.T, plan *terraform.Plan, opts Options) map[string]string {
	t.Helper()

	opts.View = ViewArchitecture
	scene, err := Build(plan, opts)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	Layout(scene)
	return homes(scene)
}

func TestPlacement(t *testing.T) {
	vpc := item{address: "aws_vpc.main"}
	vpc2 := item{address: "aws_vpc.other"}
	subA := item{address: "aws_subnet.a", refs: []string{"aws_vpc.main.id"}}
	subB := item{address: "aws_subnet.b", refs: []string{"aws_vpc.main.id"}}
	subC := item{address: "aws_subnet.c", refs: []string{"aws_vpc.other.id"}}
	tests := []struct {
		name  string
		items []item
		want  map[string]string
	}{
		{"a network is a container", []item{vpc},
			map[string]string{"aws_vpc.main": "aws_vpc.main"}},
		{"a subnet sits in its network", []item{vpc, subA},
			map[string]string{"aws_subnet.a": "aws_vpc.main > aws_subnet.a"}},
		{"a subnet with two networks goes in the first by address", []item{vpc, vpc2,
			{address: "aws_subnet.a", refs: []string{"aws_vpc.other.id", "aws_vpc.main.id"}}},
			map[string]string{"aws_subnet.a": "aws_vpc.main > aws_subnet.a"}},
		{"a subnet with no network is standalone", []item{{address: "aws_subnet.a"}},
			map[string]string{"aws_subnet.a": "aws_subnet.a"}},
		{"one subnet gives that subnet", []item{vpc, subA, subB, {address: "aws_instance.i", refs: []string{"aws_subnet.b.id"}}},
			map[string]string{"aws_instance.i": "aws_vpc.main > aws_subnet.b"}},
		{"several subnets of one network give the network", []item{vpc, subA, subB,
			{address: "aws_lb.l", refs: []string{"aws_subnet.a.id", "aws_subnet.b.id"}}},
			map[string]string{"aws_lb.l": "aws_vpc.main"}},
		{"subnets of different networks give the first network", []item{vpc, vpc2, subA, subC,
			{address: "aws_lb.l", refs: []string{"aws_subnet.c.id", "aws_subnet.a.id"}}},
			map[string]string{"aws_lb.l": "aws_vpc.main"}},
		{"a network reference without subnet gives the network", []item{vpc,
			{address: "aws_security_group.s", refs: []string{"aws_vpc.main.id"}}},
			map[string]string{"aws_security_group.s": "aws_vpc.main"}},
		{"an attachment gives its container, one level only", []item{vpc, subA,
			{address: "aws_network_interface.eni", refs: []string{"aws_subnet.a.id"}},
			{address: "aws_instance.i", refs: []string{"aws_network_interface.eni.id"}},
			{address: "aws_eip.e", refs: []string{"aws_instance.i.id"}}},
			map[string]string{
				"aws_instance.i":            "aws_vpc.main > aws_subnet.a",
				"aws_network_interface.eni": "aws_vpc.main > aws_subnet.a",
				"aws_eip.e":                 "group:Other",
			}},
		{"a direct subnet reference wins over an attachment", []item{vpc, subA, subB,
			{address: "aws_network_interface.eni", refs: []string{"aws_subnet.a.id"}},
			{address: "aws_instance.i", refs: []string{"aws_network_interface.eni.id", "aws_subnet.b.id"}}},
			map[string]string{"aws_instance.i": "aws_vpc.main > aws_subnet.b"}},
		{"a resource that references a non-attachment in a network is not placed in it", []item{vpc,
			{address: "aws_security_group.s", refs: []string{"aws_vpc.main.id"}},
			{address: "aws_lb.l", refs: []string{"aws_security_group.s.id"}},
			{address: "aws_route53_record.r", refs: []string{"aws_lb.l.dns_name"}}},
			map[string]string{"aws_route53_record.r": "group:Edge and DNS", "aws_lb.l": "group:Networking"}},
		{"a counted subnet behaves as several subnets of one network", []item{vpc,
			{address: "aws_subnet.n[0]", refs: []string{"aws_vpc.main.id"}},
			{address: "aws_subnet.n[1]", refs: []string{"aws_vpc.main.id"}},
			{address: "aws_instance.i", refs: []string{"aws_subnet.n"}}},
			map[string]string{"aws_instance.i": "aws_vpc.main"}},
		{"a deleted resource goes to its group", []item{vpc, subA,
			{address: "aws_instance.gone", action: "delete", refs: []string{"aws_subnet.a.id"}}},
			map[string]string{"aws_instance.gone": "group:Compute"}},
		{"a deleted network is still a container, a deleted subnet is standalone", []item{
			{address: "aws_vpc.main", action: "delete"}, {address: "aws_subnet.a", action: "delete", refs: []string{"aws_vpc.main.id"}}},
			map[string]string{"aws_vpc.main": "aws_vpc.main", "aws_subnet.a": "aws_subnet.a"}},
		{"several standalone subnets give the group", []item{
			{address: "aws_subnet.a"}, {address: "aws_subnet.b"},
			{address: "aws_instance.i", refs: []string{"aws_subnet.a.id", "aws_subnet.b.id"}}},
			map[string]string{"aws_instance.i": "group:Compute"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := archHomes(t, planFrom(tt.items...), Options{})
			for addr, want := range tt.want {
				if got[addr] != want {
					t.Errorf("%s sits in %q, want %q", addr, got[addr], want)
				}
			}
		})
	}
}

func TestTypeOf(t *testing.T) {
	for in, want := range map[string]string{
		"aws_vpc.main": "aws_vpc", "module.net.aws_subnet.a": "aws_subnet", "x": "", "": "",
	} {
		if got := typeOf(in); got != want {
			t.Errorf("typeOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPlacementIsDeterministic(t *testing.T) {
	items := []item{{address: "aws_vpc.main"}, {address: "aws_vpc.other"},
		{address: "aws_subnet.a", refs: []string{"aws_vpc.other.id", "aws_vpc.main.id"}},
		{address: "aws_instance.i", refs: []string{"aws_subnet.a.id"}}}
	first := archHomes(t, planFrom(items...), Options{})
	for i := 0; i < 5; i++ {
		if !reflect.DeepEqual(first, archHomes(t, planFrom(items...), Options{})) {
			t.Fatal("placement changed between runs")
		}
	}
	if !strings.Contains(first["aws_instance.i"], "aws_vpc.main") {
		t.Errorf("first network by address expected, got %q", first["aws_instance.i"])
	}
}
