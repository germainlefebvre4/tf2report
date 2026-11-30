# Implementation Plan: Architecture View Grouping

**Branch**: `feat/visual-functional-regroupment` (spec directory `004-architecture-view-grouping`) | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/004-architecture-view-grouping/spec.md`

## Summary

Add a second view to the SVG diagram, selected with a new `--view architecture` option: resources
are no longer grouped by provider and module path but drawn as an architecture. Network resources
(VPC, VNet, GCP network) become containers, subnets are drawn inside their network, resources
attached to a subnet or a network are drawn inside it, and everything else is gathered in labeled
functional groups (compute, data, storage, security and identity, messaging, observability, edge
and DNS, network, other). With no filter the view draws the whole infrastructure of the plan,
unchanged resources muted. The default view and its output stay byte-identical.

The approach keeps the three-way split of specs 002 and 003 and puts the grouping decision in the
layer that does not draw:

1. **Read more of the configuration** (`pkg/terraform`): parse module call inputs and module
   outputs (optional fields, tolerant), and the output name of a `module.X.out` reference. This
   lets references cross module boundaries, which real Terraform code does constantly (a subnet
   is created in a `network` module and consumed through a variable by an `app` module).
2. **Decide where each resource goes** (`pkg/diagram`): classify each resource type into a
   `Kind`, resolve relations through variables and module outputs down to resources, apply the
   placement rule of FR-007 and FR-004a, and build a container tree in the same `Scene` model
   (new container kinds, a container that is backed by a resource, a placeholder container for a
   network that is not drawn). A new flow layout arranges sibling containers side by side.
3. **Say it** (`pkg/report`): the SVG renderer draws the new container kinds (header with icon,
   status cues and tooltip for a resource-backed container; dashed header for a placeholder).
   Geometry code of the default view is untouched.

`cmd/tf2report` and `pkg/config` gain the `--view` flag, the `diagram_view` key and the
`TF2REPORT_DIAGRAM_VIEW` variable. The `Formatter` interface and the other formats do not change.

No new third-party dependency.

## Technical Context

**Language/Version**: Go 1.25 (`go.mod`).

**Primary Dependencies**: none added. Existing: `cobra`, `viper`.

**Storage**: none. Plan JSON in, SVG out.

**Testing**: `go test ./...`. Table-driven tests with `t.Run`. New: unit tests for the kind table,
reference resolution through variables and outputs (including cycles and depth limit), the placement
rule (one subnet, several subnets of one network, several networks, attachment, direct reference
wins, no relation), container tree building, the flow layout (no overlap, determinism) and the view
parsing; golden files for the architecture view of the new fixtures (every diff reviewed, `-update`
convention); a regression test that pins the default view output over the whole existing corpus
(SC-006); the safety matrix and the geometry-equality tests extended to the new view; black-box CLI
tests of the flag, the config key and the environment variable.

**Target Platform**: Linux and macOS (shipped platforms).

**Project Type**: single-binary CLI (`cmd/` + `pkg/`).

**Performance Goals**: 300 resources, with the whole infrastructure drawn, in under 2 s (spec
SC-007). Reference resolution is linear in the number of references times a depth limit of 8;
placement is linear; the flow layout is linear in the number of containers. The existing scale test
(`svg_scale_test.go`) gains an architecture-view case on a generated plan.

**Constraints**: offline and read-only; deterministic output (sorted iteration, no map ranging in
output paths); integer geometry; text escaped; no script, event handler or external resource;
gocyclo limit 15; line length 140; the default view code path must not change behavior.

**Scale/Scope**: 4 user stories, 20 functional requirements. Touches `pkg/terraform` (two optional
fields, one reference field), `pkg/diagram` (about nine small files), `pkg/report` (renderer
branches and option), `pkg/config` (one key) and `cmd/tf2report` (one flag). Four synthetic fixture
plans, docs, `helper.out`.

All Technical Context items are resolved. The open points of the spec (option name and values,
list of attachment kinds, order of groups, readability of arrows on a full infrastructure) are
decided in [research.md](research.md) (R-001 to R-012).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design (below).*

| Principle | Status | Evidence |
|-----------|--------|----------|
| I. Idiomatic Go and Simplicity | Pass | Stdlib only, no `init()`, read-only tables as package variables like `serviceFamilies`. Small functions per concern. Errors: building the architecture cannot fail (it works on already parsed values); an unresolvable reference yields a missing relation, never an error. Only view parsing returns an error. |
| II. Layered Package Architecture | Pass | New optional configuration fields are parsed in `pkg/terraform` (allowed by the 1.1.0 wording). Grouping, placement and layout live in `pkg/diagram` (imports `pkg/terraform` only, no rendering knowledge). Drawing lives in `pkg/report`. `pkg/config` keeps a plain string (no import of `pkg/diagram`); `report.ParseView` converts it. `cmd` holds the flag and wiring only. `Formatter` unchanged. |
| III. Test-Backed Changes | Pass | Each new unit ships table-driven tests, including hostile input (cycles, missing configuration, unknown types). New golden files pin the architecture view; the default-view goldens must not change. |
| IV. Automated Quality Gates | Pass with inherited deviation | `--view` is a CLI change: `docs/github-pages/static/helper.out`, README, `docs/CONFIGURATION.md`, `docs/USAGE.md` and `docs/OUTPUT_FORMATS.md` updated in the same change. The `golangci-lint` v1/v2 configuration issue of spec 001 is unchanged; the interim gate (`gofmt`, `goimports`, `go vet`, pre-commit) applies. |
| V. Conventional Commits and Automated Releases | Pass | `feat:` for the view, `docs:`, `test:`. Additive: new flag, key and variable with a default that keeps today's output; not breaking. `CHANGELOG.md` untouched. |

Technology and Delivery Constraints:

- Offline and read-only: unchanged. No icon, font, script or network access is added.
- Sensitive values: the architecture view adds no new text that carries an attribute value. Group
  and container labels come from addresses and the fixed group names; tooltips reuse spec 003
  unchanged (FR-015).
- Fixtures: all new fixtures are synthetic, hand-written, in `testdata/plans/diagram/` and copied
  to `examples/` (the existing `TestExamples` rule); golden files under
  `pkg/report/testdata/` are test data, not embedded documentation.
- Output formats and filters: unchanged (`markdown`, `text`, `json`, `svg`). The constitution
  lists output formats, not views, so no amendment is needed; Principle II wording "Every output
  format is a Formatter" still holds because the view is an option of the svg Formatter.

**Gate result: PASS** (no new deviation). Re-check after Phase 1: PASS, see below.

### Post-design re-check

The design adds fields to the parsed model (allowed), no package dependency (the `diagram` ->
`terraform` arrow is unchanged, `config` stays free of `diagram`), no new dependency, and keeps the
default path untouched. No deviation to record.

Final re-check against the code (T048): `pkg/diagram` imports only `pkg/terraform` (a test guards that it does not import `pkg/report`), `pkg/config` does not import `pkg/diagram`, `go.mod` and `go.sum` are unchanged, fixtures are synthetic, documentation has no emoji. PASS.

## Project Structure

### Documentation (this feature)

```text
specs/004-architecture-view-grouping/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── cli-contract.md  # Phase 1 output: option, grouping rules, SVG contract
├── checklists/
│   └── requirements.md
└── tasks.md             # Phase 2 output (/speckit-tasks command, not created here)
```

### Source Code (repository root)

```text
pkg/terraform/
├── configuration.go         # EDIT: ModuleCall.Expressions, ConfigModule.Outputs (optional, tolerant)
├── reference.go             # EDIT: Reference.Output (third token of module.X.out), additive
├── configuration_test.go, reference_test.go                   # EDIT

pkg/diagram/
├── scene.go                 # EDIT: View, Options.View, Scene.View, KindNetwork/KindSubnet/KindGroup,
│                            #       Container.Backing/Placeholder/Group, Node.Backs
├── kind.go                  # NEW: ResourceKind, Kind(type), group order and labels, attachment list
├── arch_relations.go        # NEW: relations through variables and module outputs
├── arch_place.go            # NEW: placement rule (FR-004, FR-004a, FR-007)
├── arch_build.go            # NEW: container tree of the architecture view, placeholders
├── arch_layout.go           # NEW: flow layout of sibling containers, resource-backed headers
├── select.go                # EDIT: whole-infrastructure selection for the architecture view
├── build.go                 # EDIT: dispatch on Options.View (default path untouched)
├── routing.go               # EDIT: no change in behavior for the default view; ends on a header
├── arch_edges.go            # NEW: relations to arrows, minus containment-only arrows (R-010)
├── kind_test.go, arch_relations_test.go, arch_place_test.go, arch_build_test.go,
│   arch_layout_test.go, arch_edges_test.go, arch_placeholder_test.go,
│   arch_fallback_test.go, select_test.go                     # NEW / EDIT

pkg/report/
├── view.go                  # NEW: ParseView(string) (diagram.View, error)
├── svg.go                   # EDIT: SVGOptions.View passed to diagram.Options
├── svg_render.go            # EDIT: draw resource-backed headers, placeholder and group containers
├── svg_style.go             # EDIT: styles of the new container kinds
├── view_test.go, svg_arch_test.go, svg_arch_golden_test.go    # NEW
├── testdata/svg_arch_*.golden                                 # NEW

pkg/config/
├── types.go, loader.go      # EDIT: DiagramView string, key diagram_view, default "modules"
├── loader_test.go, types_test.go                              # EDIT

cmd/tf2report/
├── main.go, formatter.go    # EDIT: --view flag, validation before the plan is read, verbose notice
├── view_test.go                                               # NEW
├── examples_test.go         # EDIT: exampleSources lists the four new examples

testdata/plans/diagram/
├── arch-aws.json, arch-azure.json, arch-gcp.json, arch-modules.json   # NEW (synthetic originals)

examples/
├── arch-aws.json, arch-azure.json, arch-gcp.json, arch-modules.json   # NEW (byte copies)
├── README.md                                                  # EDIT

docs/ (README.md, docs/github-pages/docs/{CONFIGURATION,USAGE,OUTPUT_FORMATS}.md,
       docs/github-pages/static/helper.out)                    # EDIT
```

**Structure Decision**: keep the existing single-project layout. The architecture view is an
alternative way of building and laying out the same `Scene`, in `pkg/diagram`, selected by one
option; the renderer only learns to draw three more kinds of container. The default view's build
and layout functions are not edited, which is what makes SC-006 (unchanged output) structural.

## Complexity Tracking

> Fill ONLY if Constitution Check has violations that must be justified.

No violation. One point deserves a note, not a justification: the architecture view needs the
module call inputs and module outputs of the configuration, which spec 002 left out of scope
("resolving module outputs to the resource that produces them"). It is now in scope for this view
only, because containment is otherwise invisible in modular code (R-003). The default view keeps
drawing arrows to module containers as before.
