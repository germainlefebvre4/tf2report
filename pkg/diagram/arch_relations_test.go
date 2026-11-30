package diagram

import (
	"reflect"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

func res(typ, name string, refs ...string) terraform.ConfigResource {
	r := terraform.ConfigResource{Type: typ, Name: name, Mode: "managed", Expressions: map[string]any{}}
	if len(refs) > 0 {
		list := make([]any, len(refs))
		for i, s := range refs {
			list[i] = s
		}
		r.Expressions["x"] = map[string]any{"references": list}
	}
	return r
}

func refs(list ...string) map[string]any {
	items := make([]any, len(list))
	for i, s := range list {
		items[i] = s
	}
	return map[string]any{"references": items}
}

func TestResolveArchRelations(t *testing.T) {
	out := func(list ...string) terraform.ConfigOutput { return terraform.ConfigOutput{Expression: refs(list...)} }
	tests := []struct {
		name string
		cfg  *terraform.Configuration
		want []archRelation
	}{
		{"no configuration", nil, nil},
		{"direct reference", &terraform.Configuration{RootModule: terraform.ConfigModule{
			Resources: []terraform.ConfigResource{res("aws_subnet", "a", "aws_vpc.main.id", "aws_vpc.main"), res("aws_vpc", "main")},
		}}, []archRelation{{"aws_subnet.a", "aws_vpc.main"}}},
		{"var through one module level", &terraform.Configuration{RootModule: terraform.ConfigModule{
			Resources: []terraform.ConfigResource{res("aws_subnet", "a")},
			ModuleCalls: map[string]terraform.ModuleCall{"app": {
				Expressions: map[string]any{"sn": refs("aws_subnet.a.id", "aws_subnet.a")},
				Module:      terraform.ConfigModule{Resources: []terraform.ConfigResource{res("aws_instance", "i", "var.sn")}},
			}},
		}}, []archRelation{{"module.app.aws_instance.i", "aws_subnet.a"}}},
		{"var through two module levels", &terraform.Configuration{RootModule: terraform.ConfigModule{
			Resources: []terraform.ConfigResource{res("aws_subnet", "a")},
			ModuleCalls: map[string]terraform.ModuleCall{"outer": {
				Expressions: map[string]any{"sn": refs("aws_subnet.a.id")},
				Module: terraform.ConfigModule{ModuleCalls: map[string]terraform.ModuleCall{"inner": {
					Expressions: map[string]any{"sn2": refs("var.sn")},
					Module:      terraform.ConfigModule{Resources: []terraform.ConfigResource{res("aws_instance", "i", "var.sn2")}},
				}}},
			}},
		}}, []archRelation{{"module.outer.module.inner.aws_instance.i", "aws_subnet.a"}}},
		{"module output to a list with several resources", &terraform.Configuration{RootModule: terraform.ConfigModule{
			Resources: []terraform.ConfigResource{res("aws_instance", "i", "module.net.ids")},
			ModuleCalls: map[string]terraform.ModuleCall{"net": {Module: terraform.ConfigModule{
				Resources: []terraform.ConfigResource{res("aws_subnet", "a"), res("aws_subnet", "b")},
				Outputs:   map[string]terraform.ConfigOutput{"ids": out("aws_subnet.a.id", "aws_subnet.b.id")},
			}}},
		}}, []archRelation{{"aws_instance.i", "module.net.aws_subnet.a"}, {"aws_instance.i", "module.net.aws_subnet.b"}}},
		{"cycle through variables terminates", &terraform.Configuration{RootModule: terraform.ConfigModule{
			ModuleCalls: map[string]terraform.ModuleCall{"app": {
				Expressions: map[string]any{"x": refs("module.app.loop")},
				Module: terraform.ConfigModule{
					Resources: []terraform.ConfigResource{res("aws_instance", "i", "var.x")},
					Outputs:   map[string]terraform.ConfigOutput{"loop": out("var.x")},
				},
			}},
		}}, nil},
		{"locals and data sources are dropped", &terraform.Configuration{RootModule: terraform.ConfigModule{
			Resources: []terraform.ConfigResource{
				res("aws_instance", "i", "local.x", "data.aws_ami.a.id", "count.index", "var.unset", "module.missing.out", "module.net"),
			},
		}}, nil},
		{"module reference without output is dropped", &terraform.Configuration{RootModule: terraform.ConfigModule{
			Resources:   []terraform.ConfigResource{res("aws_instance", "i", "module.net")},
			ModuleCalls: map[string]terraform.ModuleCall{"net": {}},
		}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveArchRelations(tt.cfg)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("relations = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestResolveArchRelationsDepthLimit(t *testing.T) {
	// A chain of n nested modules, each passing the variable down; the resource sits at the bottom.
	build := func(n int) *terraform.Configuration {
		leaf := terraform.ConfigModule{Resources: []terraform.ConfigResource{res("aws_instance", "i", "var.v")}}
		mod := leaf
		for i := n; i >= 1; i-- {
			expr := refs("var.v")
			if i == 1 {
				expr = refs("aws_subnet.a.id")
			}
			call := terraform.ModuleCall{Expressions: map[string]any{"v": expr}, Module: mod}
			mod = terraform.ConfigModule{ModuleCalls: map[string]terraform.ModuleCall{"m": call}}
		}
		mod.Resources = append(mod.Resources, res("aws_subnet", "a"))
		return &terraform.Configuration{RootModule: mod}
	}
	if got := resolveArchRelations(build(maxRelationHops)); len(got) != 1 {
		t.Errorf("a chain of %d hops must resolve, got %v", maxRelationHops, got)
	}
	if got := resolveArchRelations(build(maxRelationHops + 2)); len(got) != 0 {
		t.Errorf("a chain beyond %d hops must be dropped, got %v", maxRelationHops, got)
	}
}

func TestResolveArchRelationsFixture(t *testing.T) {
	plan, err := terraform.NewParser().ParseFile("../../testdata/plans/diagram/arch-modules.json")
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	got := resolveArchRelations(plan.Configuration)
	want := []archRelation{
		{"module.app.aws_instance.srv", "module.network.aws_subnet.a"},
		{"module.app.aws_instance.srv", "module.network.aws_subnet.b"},
		{"module.app.aws_instance.srv", "module.network.aws_subnet.counted"},
		{"module.network.aws_subnet.a", "module.network.aws_vpc.main"},
		{"module.network.aws_subnet.b", "module.network.aws_vpc.main"},
		{"module.network.aws_subnet.counted", "module.network.aws_vpc.main"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("relations = %v, want %v", got, want)
	}
	if again := resolveArchRelations(plan.Configuration); !reflect.DeepEqual(got, again) {
		t.Error("relations must be deterministic")
	}
}
