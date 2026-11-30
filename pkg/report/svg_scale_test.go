package report

import (
	"fmt"
	"html"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

const scaleBudget = 2 * time.Second

// diagramScalePlan builds an in-memory plan of n resources over three providers and several
// nested modules, each module chaining its resources through configuration references.
func diagramScalePlan(n int) *terraform.Plan {
	types := []string{"aws_instance", "azurerm_subnet", "google_compute_instance", "aws_s3_bucket", "random_pet"}
	actions := [][]string{{"create"}, {"update"}, {"delete"}, {"delete", "create"}, {"no-op"}}
	const modules = 6

	plan := &terraform.Plan{FormatVersion: "1.2", Configuration: &terraform.Configuration{}}
	calls := map[string]terraform.ModuleCall{}
	for i := range n {
		typ := types[i%len(types)]
		mod := fmt.Sprintf("m%d", i%modules)
		name := fmt.Sprintf("r%d", i)
		plan.ResourceChanges = append(plan.ResourceChanges, terraform.ResourceChange{
			Address:      fmt.Sprintf("module.%s.%s.%s", mod, typ, name),
			Mode:         "managed",
			Type:         typ,
			Name:         name,
			ProviderName: "registry.terraform.io/hashicorp/" + providerOf(typ),
			Change:       terraform.Change{Actions: actions[(i/len(types))%len(actions)]},
		})
		call := calls[mod]
		res := terraform.ConfigResource{Mode: "managed", Type: typ, Name: name}
		if i >= modules {
			prev := i - modules
			res.Expressions = map[string]any{"dep": map[string]any{"references": []any{
				fmt.Sprintf("%s.r%d", types[prev%len(types)], prev),
			}}}
		}
		call.Module.Resources = append(call.Module.Resources, res)
		calls[mod] = call
	}
	plan.Configuration.RootModule.ModuleCalls = calls
	return plan
}

func providerOf(typ string) string {
	for i := range typ {
		if typ[i] == '_' {
			return typ[:i]
		}
	}
	return typ
}

// crossProductPlan builds groups of count-expanded resources where every instance of b depends on
// every instance of a, so the edges grow with the square of the count.
func crossProductPlan(groups, count int) *terraform.Plan {
	plan := &terraform.Plan{FormatVersion: "1.2", Configuration: &terraform.Configuration{}}
	for g := range groups {
		a := terraform.ConfigResource{Mode: "managed", Type: "aws_instance", Name: fmt.Sprintf("a%d", g)}
		b := terraform.ConfigResource{Mode: "managed", Type: "aws_subnet", Name: fmt.Sprintf("b%d", g),
			Expressions: map[string]any{"x": map[string]any{"references": []any{"aws_instance." + a.Name}}}}
		plan.Configuration.RootModule.Resources = append(plan.Configuration.RootModule.Resources, a, b)
		for i := range count {
			for _, c := range []terraform.ConfigResource{a, b} {
				plan.ResourceChanges = append(plan.ResourceChanges, terraform.ResourceChange{
					Address:      fmt.Sprintf("%s.%s[%d]", c.Type, c.Name, i),
					Mode:         "managed",
					Type:         c.Type,
					Name:         c.Name,
					ProviderName: "registry.terraform.io/hashicorp/aws",
					Change:       terraform.Change{Actions: []string{"create"}},
				})
			}
		}
	}
	return plan
}

func assertScale(t *testing.T, plan *terraform.Plan, opts SVGOptions) {
	t.Helper()

	start := time.Now()
	first := renderSVG(t, plan, opts)
	if elapsed := time.Since(start); elapsed > scaleBudget {
		t.Errorf("render took %v, budget is %v", elapsed, scaleBudget)
	}
	assertWellFormed(t, first)
	if second := renderSVG(t, plan, opts); first != second {
		t.Errorf("two renders of the same plan differ")
	}
}

func TestScale_300Resources(t *testing.T) {
	assertScale(t, diagramScalePlan(300), SVGOptions{})
}

func TestScale_300ResourcesWithEdges(t *testing.T) {
	tests := []struct {
		name string
		plan *terraform.Plan
		opts SVGOptions
	}{
		{"cross product", crossProductPlan(10, 15), SVGOptions{}},
		{"module chain", diagramScalePlan(300), SVGOptions{}},
		{"type filter", filterType(diagramScalePlan(300), "aws_instance"), SVGOptions{TypeFiltered: true}},
		{"action filter", filterAction(diagramScalePlan(300), terraform.ActionCreate, terraform.ActionNoOp),
			SVGOptions{ActionFiltered: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "cross product" && len(tt.plan.ResourceChanges) != 300 {
				t.Fatalf("cross product plan has %d resources, want 300", len(tt.plan.ResourceChanges))
			}
			assertScale(t, tt.plan, tt.opts)
		})
	}
}

func filterType(plan *terraform.Plan, types ...string) *terraform.Plan {
	plan.ResourceChanges = terraform.FilterByType(plan.ResourceChanges, types)
	return plan
}

func filterAction(plan *terraform.Plan, actions ...terraform.ActionType) *terraform.Plan {
	plan.ResourceChanges = terraform.FilterByAction(plan.ResourceChanges, actions)
	return plan
}

// updateHeavyPlan makes n updated resources with attrs changed attributes each.
func updateHeavyPlan(n, attrs int) *terraform.Plan {
	plan := &terraform.Plan{}
	for i := 0; i < n; i++ {
		before := map[string]interface{}{}
		after := map[string]interface{}{}
		for a := 0; a < attrs; a++ {
			key := "attribute_with_a_rather_long_name_" + itoa(a)
			before[key] = "synthetic-plain-old-value-" + itoa(a)
			after[key] = "synthetic-plain-new-value-" + itoa(a)
		}
		name := "r" + itoa(i)
		plan.ResourceChanges = append(plan.ResourceChanges, terraform.ResourceChange{
			Address: "aws_instance." + name, Mode: "managed", Type: "aws_instance", Name: name,
			ProviderName: "registry.terraform.io/hashicorp/aws",
			Change:       terraform.Change{Actions: []string{"update"}, Before: before, After: after},
		})
	}
	return plan
}

// TestScale_UpdateHeavy pins SC-006: 300 updates of 30 attributes render within the budget, every
// tooltip stays within its bound and the document stays small.
func TestScale_UpdateHeavy(t *testing.T) {
	for _, show := range []bool{false, true} {
		t.Run(fmt.Sprintf("show=%v", show), func(t *testing.T) {
			plan := updateHeavyPlan(300, 30)
			opts := SVGOptions{ShowValues: show}
			assertScale(t, plan, opts)
			doc := renderSVG(t, plan, opts)
			if len(doc) > 600*1024 {
				t.Errorf("document is %d bytes, want at most %d", len(doc), 600*1024)
			}
			for _, m := range titleElement.FindAllString(doc, -1) {
				if n := utf8.RuneCountInString(xmlUnescape(m)); n > maxTooltipRunes+len("<title></title>") {
					t.Fatalf("a title has %d runes, want at most %d", n, maxTooltipRunes)
				}
			}
		})
	}
}

func xmlUnescape(s string) string { return html.UnescapeString(s) }

// archScalePlan builds 300 resources: one network, 20 subnets, mixed kinds, with relations that go
// through two module levels (a variable passed from the root to a module that passes it down).
func archScalePlan() *terraform.Plan {
	const subnets, total = 20, 300
	plan := &terraform.Plan{FormatVersion: "1.2", Configuration: &terraform.Configuration{}}
	add := func(addr, typ, name string, refs ...string) terraform.ConfigResource {
		plan.ResourceChanges = append(plan.ResourceChanges, terraform.ResourceChange{
			Address: addr, Mode: "managed", Type: typ, Name: name, ProviderName: "registry.terraform.io/hashicorp/aws",
			Change: terraform.Change{Actions: []string{"create"}},
		})
		r := terraform.ConfigResource{Mode: "managed", Type: typ, Name: name}
		if len(refs) > 0 {
			list := make([]any, len(refs))
			for i, s := range refs {
				list[i] = s
			}
			r.Expressions = map[string]any{"x": map[string]any{"references": list}}
		}
		return r
	}
	root := &plan.Configuration.RootModule
	root.Resources = append(root.Resources, add("aws_vpc.main", "aws_vpc", "main"))
	for i := range subnets {
		name := fmt.Sprintf("s%d", i)
		root.Resources = append(root.Resources, add("aws_subnet."+name, "aws_subnet", name, "aws_vpc.main.id"))
	}
	kinds := []string{"aws_instance", "aws_s3_bucket", "aws_sqs_queue", "aws_iam_role", "aws_db_instance"}
	inner := terraform.ConfigModule{}
	for i := 0; len(plan.ResourceChanges) < total; i++ {
		name := fmt.Sprintf("r%d", i)
		typ := kinds[i%len(kinds)]
		inner.Resources = append(inner.Resources, add("module.outer.module.inner."+typ+"."+name, typ, name, "var.subnet"))
	}
	calls := map[string]terraform.ModuleCall{}
	calls["outer"] = terraform.ModuleCall{
		Expressions: map[string]any{"subnet_id": map[string]any{"references": []any{"aws_subnet.s0.id"}}},
		Module: terraform.ConfigModule{ModuleCalls: map[string]terraform.ModuleCall{"inner": {
			Expressions: map[string]any{"subnet": map[string]any{"references": []any{"var.subnet_id"}}},
			Module:      inner,
		}}},
	}
	root.ModuleCalls = calls
	return plan
}

// TestScale_ArchitectureView renders 300 resources in the architecture view within the budget.
func TestScale_ArchitectureView(t *testing.T) {
	plan := archScalePlan()
	if n := len(plan.ResourceChanges); n != 300 {
		t.Fatalf("plan has %d resources, want 300", n)
	}
	assertScale(t, plan, SVGOptions{View: diagram.ViewArchitecture})
}
