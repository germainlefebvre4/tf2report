package diagram

import (
	"sort"
	"strings"

	"github.com/germainlefebvre4/tf2report/pkg/terraform"
)

// maxRelationHops bounds how many module boundaries (variables and outputs) a
// reference is followed through.
const maxRelationHops = 8

// archRelation is a dependency between two resources of the configuration:
// config addresses with the full module path, index-free. `to` is always a
// resource, never a module.
type archRelation struct {
	from, to string
}

// moduleCtx is a module body in the tree of the configuration: its index-free
// path, and how it is called by its parent.
type moduleCtx struct {
	path     string
	mod      terraform.ConfigModule
	parent   *moduleCtx
	callName string
}

// child returns the context of the module called name, or nil.
func (m *moduleCtx) child(name string) *moduleCtx {
	call, ok := m.mod.ModuleCalls[name]
	if !ok {
		return nil
	}
	return &moduleCtx{path: joinPath(m.path, "module."+name), mod: call.Module, parent: m, callName: name}
}

// resolveArchRelations walks the configuration and returns the relations between
// resources, following `var.X` through the input expression of the instantiating
// call and `module.C.out` through the output expression of C, up to
// maxRelationHops hops. Locals, data sources and unknown references end a path
// and give no relation. The result is sorted and without duplicates; a plan
// without configuration gives none.
func resolveArchRelations(cfg *terraform.Configuration) []archRelation {
	if cfg == nil {
		return nil
	}
	var rels []archRelation
	walkArch(&moduleCtx{mod: cfg.RootModule}, &rels)
	sort.Slice(rels, func(i, j int) bool {
		if rels[i].from != rels[j].from {
			return rels[i].from < rels[j].from
		}
		return rels[i].to < rels[j].to
	})
	out := rels[:0]
	for i, r := range rels {
		if i == 0 || r != rels[i-1] {
			out = append(out, r)
		}
	}
	return out
}

func walkArch(ctx *moduleCtx, rels *[]archRelation) {
	for _, res := range ctx.mod.Resources {
		if res.Mode == modeData {
			continue
		}
		from := joinPath(ctx.path, res.Type+"."+res.Name)
		for _, ref := range res.References() {
			visited := map[string]bool{}
			for _, to := range followReference(ctx, ref, 0, visited) {
				if to != from {
					*rels = append(*rels, archRelation{from: from, to: to})
				}
			}
		}
	}
	names := make([]string, 0, len(ctx.mod.ModuleCalls))
	for name := range ctx.mod.ModuleCalls {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		walkArch(ctx.child(name), rels)
	}
}

// followReference resolves one reference written in the module ctx to the config
// addresses of the resources it ends at. A visited reference or an exhausted
// depth drops the path.
func followReference(ctx *moduleCtx, ref string, hops int, visited map[string]bool) []string {
	key := ctx.path + "|" + ref
	if visited[key] || hops > maxRelationHops {
		return nil
	}
	visited[key] = true

	if name, ok := variableName(ref); ok {
		if ctx.parent == nil {
			return nil
		}
		call := ctx.parent.mod.ModuleCalls[ctx.callName]
		var out []string
		for _, r := range call.InputReferences(name) {
			out = append(out, followReference(ctx.parent, r, hops+1, visited)...)
		}
		return out
	}
	r := terraform.ParseReference(ref)
	switch r.Kind {
	case terraform.RefResource:
		return []string{joinPath(ctx.path, r.Type+"."+r.Name)}
	case terraform.RefModule:
		if r.Output == "" {
			return nil
		}
		child := ctx.child(r.ModuleCall)
		if child == nil {
			return nil
		}
		var out []string
		for _, o := range child.parent.mod.ModuleCalls[r.ModuleCall].Module.Outputs[r.Output].References() {
			out = append(out, followReference(child, o, hops+1, visited)...)
		}
		return out
	}
	return nil
}

// variableName returns the name of the input variable of a `var.X` reference.
func variableName(ref string) (string, bool) {
	rest, ok := strings.CutPrefix(ref, "var.")
	if !ok || rest == "" {
		return "", false
	}
	if i := strings.IndexAny(rest, ".["); i >= 0 {
		rest = rest[:i]
	}
	return rest, rest != ""
}
