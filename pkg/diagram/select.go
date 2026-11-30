package diagram

import "github.com/germainlefebvre4/tf2report/pkg/terraform"

// hidesNoop reports whether no-op resources are left out: without an action
// filter, except in the architecture view with no type filter, which draws the
// whole infrastructure.
func hidesNoop(opts Options) bool {
	if opts.ActionFiltered {
		return false
	}
	return !(opts.View == ViewArchitecture && !opts.TypeFiltered)
}

// Select returns the resource changes that are drawn as nodes.
//
// Data sources and `read` actions are never drawn. Without an action filter only
// create, update, delete and replace are drawn; with an action filter everything
// left in the (already filtered) plan is drawn, including no-op. The architecture
// view with no filter at all draws no-op resources too (FR-017). Dependency
// context is added later by Build.
func Select(plan *terraform.Plan, opts Options) []terraform.ResourceChange {
	var out []terraform.ResourceChange
	for _, rc := range plan.ResourceChanges {
		if !drawable(rc) {
			continue
		}
		if hidesNoop(opts) && rc.Change.GetPrimaryAction() == terraform.ActionNoOp {
			continue
		}
		out = append(out, rc)
	}
	return out
}

// modeData is the mode of a data source resource.
const modeData = "data"

// drawable reports whether a change can ever be a node (managed, not read).
func drawable(rc terraform.ResourceChange) bool {
	return rc.Mode != modeData && rc.Change.GetPrimaryAction() != terraform.ActionRead
}

// statusOf maps the primary action of a change to a Status.
func statusOf(rc terraform.ResourceChange) Status {
	switch rc.Change.GetPrimaryAction() {
	case terraform.ActionCreate:
		return StatusCreate
	case terraform.ActionUpdate:
		return StatusUpdate
	case terraform.ActionDelete:
		return StatusDelete
	case terraform.ActionReplace:
		return StatusReplace
	default:
		return StatusNoop
	}
}
