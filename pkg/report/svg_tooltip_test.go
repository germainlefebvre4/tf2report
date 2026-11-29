package report

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

func tipNode(addr string, status diagram.Status, d *diagram.Detail) *diagram.Node {
	return &diagram.Node{Address: addr, Status: status, Detail: d}
}

func attr(path string, kind diagram.AttrKind, class diagram.Class) diagram.Attribute {
	return diagram.Attribute{Path: path, Kind: kind, Class: class}
}

func manyAttrs(n int, prefix string) []diagram.Attribute {
	var out []diagram.Attribute
	for i := 1; i <= n; i++ {
		out = append(out, attr(fmt.Sprintf("%s%02d", prefix, i), diagram.AttrChanged, diagram.ClassPlain))
	}
	return out
}

func TestNodeTooltip_Grammar(t *testing.T) {
	tests := []struct {
		name string
		node *diagram.Node
		show bool
		want string
	}{
		{"create", tipNode("aws_s3_bucket.a", diagram.StatusCreate, nil), false, "aws_s3_bucket.a\nStatus: create"},
		{"delete", tipNode("aws_s3_bucket.a", diagram.StatusDelete, nil), false, "aws_s3_bucket.a\nStatus: delete"},
		{"no-op context", tipNode("aws_s3_bucket.a", diagram.StatusNoop, nil), false, "aws_s3_bucket.a\nStatus: no-op"},
		{"update no difference", tipNode("a.b", diagram.StatusUpdate, &diagram.Detail{}), false,
			"a.b\nStatus: update\nNo attribute difference is reported by the plan."},
		{"update with tags", tipNode("a.b", diagram.StatusUpdate, &diagram.Detail{Attributes: []diagram.Attribute{
			attr("ami", diagram.AttrUnknown, diagram.ClassPlain),
			attr("tags", diagram.AttrAdded, diagram.ClassPlain),
			attr("monitoring", diagram.AttrRemoved, diagram.ClassPlain),
			attr("license_key", diagram.AttrChanged, diagram.ClassSensitive),
			attr("secret_ami", diagram.AttrUnknown, diagram.ClassSensitive),
			attr("admin_password", diagram.AttrAdded, diagram.ClassMasked),
			attr("plain", diagram.AttrChanged, diagram.ClassPlain),
		}}), false,
			"a.b\nStatus: update\nChanged attributes (7):\n- ami (known after apply)\n- tags (added)\n- monitoring (removed)\n" +
				"- license_key (sensitive)\n- secret_ami (known after apply, sensitive)\n- admin_password (added)\n- plain"},
		{"masked tag only with values", tipNode("a.b", diagram.StatusUpdate, &diagram.Detail{Attributes: []diagram.Attribute{
			attr("admin_password", diagram.AttrAdded, diagram.ClassMasked)}}), true,
			"a.b\nStatus: update\nChanged attributes (1):\n- admin_password (added, masked)"},
		{"replace with paths", tipNode("a.b", diagram.StatusReplace, &diagram.Detail{Reason: "the resource is tainted",
			Attributes: []diagram.Attribute{attr("ami", diagram.AttrChanged, diagram.ClassPlain)}}), false,
			"a.b\nStatus: replace\nReason: the resource is tainted\nForces replacement (1):\n- ami"},
		{"replace without paths", tipNode("a.b", diagram.StatusReplace, &diagram.Detail{Reason: "the plan gives no reason"}), false,
			"a.b\nStatus: replace\nReason: the plan gives no reason\nThe plan gives no attribute that forces the replacement."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nodeTooltip(tt.node, tt.show); got != tt.want {
				t.Errorf("nodeTooltip() =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestNodeTooltip_Values(t *testing.T) {
	val := func(kind diagram.AttrKind, class diagram.Class, old, nw string) diagram.Attribute {
		return diagram.Attribute{Path: "x", Kind: kind, Class: class, Old: old, New: nw}
	}
	tests := []struct {
		name string
		a    diagram.Attribute
		show bool
		want string
	}{
		{"changed", val(diagram.AttrChanged, diagram.ClassPlain, `"a"`, `"b"`), true, `- x: "a" -> "b"`},
		{"added", val(diagram.AttrAdded, diagram.ClassPlain, "", `"b"`), true, `- x (added): "b"`},
		{"removed", val(diagram.AttrRemoved, diagram.ClassPlain, `"a"`, ""), true, `- x (removed): "a"`},
		{"unknown with old", val(diagram.AttrUnknown, diagram.ClassPlain, `"a"`, ""), true, `- x (known after apply): "a" -> known after apply`},
		{"unknown without old", val(diagram.AttrUnknown, diagram.ClassPlain, "", ""), true, `- x (known after apply)`},
		{"sensitive never", val(diagram.AttrChanged, diagram.ClassSensitive, `"a"`, `"b"`), true, `- x (sensitive)`},
		{"masked never", val(diagram.AttrChanged, diagram.ClassMasked, `"a"`, `"b"`), true, `- x (masked)`},
		{"values hidden when not requested", val(diagram.AttrChanged, diagram.ClassPlain, `"a"`, `"b"`), false, `- x`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := attributeLine(tt.a, tt.show); got != tt.want {
				t.Errorf("attributeLine() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNodeTooltip_Limits(t *testing.T) {
	t.Run("exactly 10 attributes", func(t *testing.T) {
		got := nodeTooltip(tipNode("a.b", diagram.StatusUpdate, &diagram.Detail{Attributes: manyAttrs(10, "p")}), false)
		if strings.Contains(got, "more") || strings.Count(got, "\n- ") != 10 {
			t.Errorf("10 attributes should all be listed without 'more':\n%s", got)
		}
	})
	t.Run("11 attributes", func(t *testing.T) {
		got := nodeTooltip(tipNode("a.b", diagram.StatusUpdate, &diagram.Detail{Attributes: manyAttrs(11, "p")}), false)
		if !strings.HasSuffix(got, "\nand 1 more") || !strings.Contains(got, "- p10") || strings.Contains(got, "- p11") {
			t.Errorf("11 attributes should list 10 then 'and 1 more':\n%s", got)
		}
	})
	t.Run("budget stops the list before 10", func(t *testing.T) {
		long := strings.Repeat("segment.", 40) // 320 runes per path
		var attrs []diagram.Attribute
		for i := 0; i < 30; i++ {
			attrs = append(attrs, attr(fmt.Sprintf("%s%02d", long, i), diagram.AttrChanged, diagram.ClassPlain))
		}
		got := nodeTooltip(tipNode("a.b", diagram.StatusUpdate, &diagram.Detail{Attributes: attrs}), false)
		if n := utf8.RuneCountInString(got); n > maxTooltipRunes {
			t.Errorf("tooltip has %d runes, want at most %d", n, maxTooltipRunes)
		}
		listed := strings.Count(got, "\n- ")
		if listed >= 10 || listed == 0 {
			t.Errorf("listed %d attributes, want between 1 and 9", listed)
		}
		if !strings.HasSuffix(got, fmt.Sprintf("\nand %d more", 30-listed)) {
			t.Errorf("want 'and %d more' at the end:\n%s", 30-listed, got[len(got)-40:])
		}
		if strings.Contains(got, "…") || strings.Contains(got, "...") {
			t.Errorf("a path was shortened")
		}
	})
	t.Run("long address stays complete", func(t *testing.T) {
		addr := "aws_instance." + strings.Repeat("x", 1700)
		got := nodeTooltip(tipNode(addr, diagram.StatusUpdate, &diagram.Detail{Attributes: manyAttrs(3, "p")}), false)
		if !strings.HasPrefix(got, addr+"\n") {
			t.Fatal("address was cut")
		}
		if strings.Contains(got, "\n- ") || !strings.HasSuffix(got, "and 3 more") {
			t.Errorf("no attribute should be listed and the count should be given:\n%s", got[len(addr):])
		}
	})
}

func TestContainerTooltip(t *testing.T) {
	tests := []struct {
		name string
		c    *diagram.Container
		want string
	}{
		{"provider", &diagram.Container{Kind: diagram.KindProvider, Label: "aws"}, "aws"},
		{"module", &diagram.Container{Kind: diagram.KindModule, Label: "module.subnets[0]", Path: "module.net.module.subnets[0]"},
			"module.net.module.subnets[0]"},
		{"module without path", &diagram.Container{Kind: diagram.KindModule, Label: "module.x"}, "module.x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := containerTooltip(tt.c); got != tt.want {
				t.Errorf("containerTooltip() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNodeTooltip_Deterministic(t *testing.T) {
	d := &diagram.Detail{Attributes: manyAttrs(25, "attribute_")}
	n := tipNode("aws_instance.a", diagram.StatusUpdate, d)
	if first, second := nodeTooltip(n, true), nodeTooltip(n, true); first != second {
		t.Errorf("two tooltips of the same node differ")
	}
}
