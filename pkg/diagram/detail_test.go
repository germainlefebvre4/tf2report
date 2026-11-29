package diagram

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

func detailLines(d *Detail) []string {
	var out []string
	for _, a := range d.Attributes {
		out = append(out, fmt.Sprintf("%s:%s:%s", a.Path, a.Kind, a.Class))
	}
	return out
}

func builtDetails(t *testing.T, opts Options) map[string]*Node {
	t.Helper()
	plan := loadDiagramFixture(t, "diagram/change-details.json")
	scene, err := Build(plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	byAddr := make(map[string]*Node)
	for _, n := range scene.Nodes {
		byAddr[n.Address] = n
	}
	return byAddr
}

func TestBuild_DetailAttributes(t *testing.T) {
	many := make([]string, 0, 12)
	for i := 1; i <= 12; i++ {
		many = append(many, fmt.Sprintf("attr%02d:changed:plain", i))
	}
	tests := []struct {
		address string
		reason  string
		want    []string
	}{
		{"aws_instance.web", "", []string{
			"admin_password:changed:masked", "ami:unknown:plain", "description:changed:plain", "ebs_block_device[3]:added:plain",
			"instance_type:changed:plain", "license_key:changed:sensitive", "monitoring:removed:plain", "notes:changed:plain",
			"root_block_device[0].volume_size:changed:plain", "tags:added:plain",
		}},
		{"aws_db_instance.main", "", []string{"password:changed:sensitive", "username:changed:plain"}},
		{"aws_instance.forced", "the change cannot be applied in place", []string{
			"ami:changed:plain", "root_block_device[0].volume_type:changed:plain",
		}},
		{"aws_instance.tainted", "the resource is tainted", nil},
		{"aws_instance.noreason", "the plan gives no reason", nil},
		{"aws_lambda_function.legacy", "", []string{"api_token:changed:masked", "memory_size:changed:plain"}},
		{"aws_instance.many", "", many},
		{"aws_subnet.private[2]", "", []string{"cidr_block:changed:plain"}},
		{"module.net.aws_vpc.main", "", []string{"cidr_block:changed:plain"}},
	}
	nodes := builtDetails(t, Options{})
	for _, tt := range tests {
		t.Run(tt.address, func(t *testing.T) {
			n := nodes[tt.address]
			if n == nil || n.Detail == nil {
				t.Fatalf("node %s has no Detail", tt.address)
			}
			if n.Detail.Reason != tt.reason {
				t.Errorf("Reason = %q, want %q", n.Detail.Reason, tt.reason)
			}
			if got := detailLines(n.Detail); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("attributes = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBuild_NoDetailForOtherStatuses(t *testing.T) {
	nodes := builtDetails(t, Options{})
	for _, addr := range []string{"aws_s3_bucket.created", "aws_s3_bucket.gone", "aws_subnet.shared"} {
		t.Run(addr, func(t *testing.T) {
			n := nodes[addr]
			if n == nil {
				t.Fatalf("node %s missing", addr)
			}
			if n.Detail != nil {
				t.Errorf("Detail = %+v, want nil", n.Detail)
			}
		})
	}
}

func TestBuild_ReplaceReasonNeverEmpty(t *testing.T) {
	for addr, n := range builtDetails(t, Options{}) {
		if n.Status == StatusReplace && (n.Detail == nil || n.Detail.Reason == "") {
			t.Errorf("%s: replace node without reason", addr)
		}
		if n.Status == StatusUpdate && n.Detail != nil && n.Detail.Reason != "" {
			t.Errorf("%s: update node has a reason", addr)
		}
	}
}

func TestBuild_NoValuesWithoutShowValues(t *testing.T) {
	for addr, n := range builtDetails(t, Options{}) {
		if n.Detail == nil {
			continue
		}
		for _, a := range n.Detail.Attributes {
			if a.Old != "" || a.New != "" {
				t.Errorf("%s %s: value in the Scene without ShowValues: %q -> %q", addr, a.Path, a.Old, a.New)
			}
		}
	}
}

func TestBuild_ReplacePathMissingOnBothSides(t *testing.T) {
	plan := planOf(rc("aws_instance.x", awsProv, "delete", "create"))
	plan.ResourceChanges[0].Change.ReplacePaths = terraform.AttributePaths{{{Key: "ghost"}}, {{Key: "a"}, {Index: 1, IsIndex: true}}}
	scene, err := Build(plan, Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := detailLines(scene.Nodes[0].Detail)
	want := []string{"a[1]:changed:plain", "ghost:changed:plain"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("attributes = %v, want %v", got, want)
	}
}

func TestBuild_InstancesOfARepeatedResourceHaveOwnDetail(t *testing.T) {
	nodes := builtDetails(t, Options{})
	n := nodes["aws_subnet.private[2]"]
	if n == nil || n.Detail == nil || !strings.HasSuffix(n.Address, "[2]") {
		t.Fatalf("instance node missing or without Detail: %+v", n)
	}
}

func attrByPath(t *testing.T, n *Node, path string) Attribute {
	t.Helper()
	if n == nil || n.Detail == nil {
		t.Fatalf("node without Detail")
	}
	for _, a := range n.Detail.Attributes {
		if a.Path == path {
			return a
		}
	}
	t.Fatalf("attribute %s not found", path)
	return Attribute{}
}

func TestBuild_ShowValues(t *testing.T) {
	nodes := builtDetails(t, Options{ShowValues: true})
	web := nodes["aws_instance.web"]
	tests := []struct {
		name             string
		node             *Node
		path             string
		wantOld, wantNew string
	}{
		{"changed", web, "instance_type", `"synthetic-plain-small"`, `"synthetic-plain-large"`},
		{"nested", web, "root_block_device[0].volume_size", "8", "20"},
		{"added map is a summary", web, "tags", "", "{2 keys}"},
		{"removed", web, "monitoring", "true", ""},
		{"list element added", web, "ebs_block_device[3]", "", "{1 key}"},
		{"unknown keeps old, empty new", web, "ami", `"synthetic-plain-ami-old"`, ""},
		{"sensitive has no value", web, "license_key", "", ""},
		{"masked has no value", web, "admin_password", "", ""},
		{"masked without any plan mark", nodes["aws_lambda_function.legacy"], "api_token", "", ""},
		{"plain next to a masked one", nodes["aws_lambda_function.legacy"], "memory_size", "128", "256"},
		{"replace forcing attribute", nodes["aws_instance.forced"], "ami", `"synthetic-plain-ami-1"`, `"synthetic-plain-ami-2"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := attrByPath(t, tt.node, tt.path)
			if a.Old != tt.wantOld || a.New != tt.wantNew {
				t.Errorf("%s: Old/New = %q/%q, want %q/%q", tt.path, a.Old, a.New, tt.wantOld, tt.wantNew)
			}
		})
	}
}

func TestBuild_ShowValuesNeverCopiesWithheldValues(t *testing.T) {
	for addr, n := range builtDetails(t, Options{ShowValues: true}) {
		if n.Detail == nil {
			continue
		}
		for _, a := range n.Detail.Attributes {
			if a.Class != ClassPlain && (a.Old != "" || a.New != "") {
				t.Errorf("%s %s (%s): value copied: %q -> %q", addr, a.Path, a.Class, a.Old, a.New)
			}
			if a.Kind == AttrUnknown && a.New != "" {
				t.Errorf("%s %s: unknown attribute has a new value", addr, a.Path)
			}
			for _, v := range []string{a.Old, a.New} {
				if strings.Contains(v, "SYNTHETIC-SECRET") || strings.ContainsAny(v, "\n\r\t") {
					t.Errorf("%s %s: bad value %q", addr, a.Path, v)
				}
			}
		}
	}
}
