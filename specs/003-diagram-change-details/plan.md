# Implementation Plan: Diagram Change Details

**Branch**: `feat/show-visual-diagram` (spec directory `003-diagram-change-details`) | **Date**: 2026-11-27 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/003-diagram-change-details/spec.md`

## Summary

Make the SVG diagram of spec 002 tell why a resource changes, without making any box wider. Each
drawn resource gets a tooltip (the SVG `<title>` of its group) that shows its complete address,
its status and, for an update, the attributes that change; for a replacement, the reason and the
attributes that force it. Containers get a tooltip with their complete label. Values of changed
attributes are shown only when the user asks for them with a new flag, and never when the plan
marks them sensitive or when their name looks like a secret.

The approach keeps the three-way split of spec 002 and puts the safety decision in the layer that
does not draw:

1. **Read what the plan says** (`pkg/terraform`): parse `replace_paths` (the attributes that force
   a replacement). The parser stays tolerant: a plan without it, or with an unexpected shape,
   still parses.
2. **Decide what may be said** (`pkg/diagram`): `Build` computes, for each update and replace
   node, a render-independent `Detail`: the changed attribute paths, their kind (changed, added,
   removed, known after apply), their sensitivity class and, only when allowed, a shortened
   one-line value. A value that must not be shown is never copied into the `Scene`, so the
   renderer cannot leak it by construction.
3. **Say it** (`pkg/report`): the SVG renderer turns a `Detail` into tooltip text under fixed
   limits (attribute count, total length) and writes it in `<title>`. Layout never reads a
   `Detail`, so no box changes size or position.

`cmd/tf2report` gains the `--show-values` flag (flag only, off by default). The `Formatter`
interface and the other formats do not change.

No new third-party dependency: `encoding/json`, `reflect`, `sort`, `strings`, `unicode` only.

## Technical Context

**Language/Version**: Go 1.25 (`go.mod`).

**Primary Dependencies**: none added. Existing: `cobra`, `viper`.

**Storage**: none. Plan JSON in, SVG out.

**Testing**: `go test ./...`. Table-driven tests with `t.Run`. New: unit tests for the attribute
diff, sensitivity resolution, name masking, value shortening and `replace_paths` parsing; tooltip
composition tests (limits, wording per status); golden files refreshed with the existing `-update`
flag convention (every diff reviewed); a geometry-equality test (layout independent of details); a
rewritten safety matrix that searches every image for every sensitive and name-masked value of the
fixtures, with and without `--show-values`; a black-box CLI test of the flag.

**Target Platform**: Linux and macOS (shipped platforms).

**Project Type**: single-binary CLI (`cmd/` + `pkg/`).

**Performance Goals**: 300 resources, including 300 updates with 30 changed attributes each, in
under 2 s (spec SC-006). The diff is linear in the size of the before and after values of one
resource; tooltip size is bounded (R-008), so the file grows linearly with the node count. The
existing scale test (`svg_scale_test.go`) gains a generated update-heavy plan.

**Constraints**: offline and read-only; deterministic output (sorted paths, no map ranging in
output paths); integer geometry untouched; text escaped; no script, event handler or external
resource; gocyclo limit 15 (the diff walker is split into small functions); line length 140.

**Scale/Scope**: 3 user stories, 19 functional requirements. Touches `pkg/terraform` (one field,
one tolerant type), `pkg/diagram` (one data type and five small files), `pkg/report` (tooltip
composition and two renderer edits) and `cmd/tf2report` (one flag). One synthetic fixture plan, a
few generated plans in tests, docs and `helper.out`.

All Technical Context items are resolved. The open points of the spec (fixed limits, option name,
masking rule, wording of reasons) are decided in [research.md](research.md) (R-004 to R-009).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-checked after Phase 1 design (below).*

| Principle | Status | Evidence |
|-----------|--------|----------|
| I. Idiomatic Go and Simplicity | Pass | Stdlib only, no `init()`, no mutable globals (the masking vocabulary and the reason table are read-only). Small functions per concern. Exported symbols documented. Errors: the detail computation cannot fail (it works on already parsed values); malformed input yields fewer details, never an error. |
| II. Layered Package Architecture | Pass | Parsing of a new optional field stays in `pkg/terraform` (allowed by the 1.1.0 wording: new optional fields keep every valid plan working). Selection of what may be said lives in `pkg/diagram` (imports `pkg/terraform` only, no rendering knowledge). Tooltip text and `<title>` live in `pkg/report`. `cmd` holds the flag and the wiring only. `Formatter` unchanged. |
| III. Test-Backed Changes | Pass | Every new unit ships table-driven tests (success, error and hostile paths); the svg golden files are refreshed and reviewed; the safety matrix is extended (values mode included); the geometry-equality test pins FR-012. The spec 002 safety tests that assert "no attribute value" are rewritten, not deleted (research R-011). |
| IV. Automated Quality Gates | Pass with inherited deviation | `--show-values` is a CLI change: `docs/github-pages/static/helper.out`, README and the pages under `docs/` are regenerated and updated. The `golangci-lint` v1/v2 configuration issue of spec 001 is unchanged; the interim gate (`gofmt`, `goimports`, `go vet`, pre-commit) applies. |
| V. Conventional Commits and Automated Releases | Pass | `feat:` for the tooltips and the flag, `docs:` for documentation, `test:` for fixtures. Additive (new flag, richer `<title>` text, new attributes on existing elements); the visible diagram is unchanged, so it is not breaking. `CHANGELOG.md` untouched. |

Technology and Delivery Constraints:

- Sensitive values: the constitution says the tool MUST NOT echo raw attribute values "beyond what
  the selected report format specifies". The svg format specification is extended by this feature
  (contracts/cli-contract.md): names and causes by default, non-sensitive values on request,
  sensitive and secret-looking values never. No amendment is needed; the specification of the
  format is the place where the rule is decided, and it is part of this change (FR-016, FR-019).
  The spec 002 rule "no attribute value" is superseded explicitly, in spec 002 itself (task).
- Fixtures: all new fixtures are synthetic and hand-written, with invented secret-looking values.
  Example plans live in `examples/`; example outputs are not embedded anywhere (golden files under
  `testdata/` are test data, not documentation).
- Offline and read-only: unchanged. No icon, font or script is added.

**Gate result: PASS** (no new deviation).

## Project Structure

### Documentation (this feature)

```text
specs/003-diagram-change-details/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── cli-contract.md  # Phase 1 output: flag, tooltip grammar, SVG and safety contracts
├── checklists/
│   └── requirements.md
└── tasks.md             # Phase 2 output (/speckit-tasks command, not created here)
```

### Source Code (repository root)

```text
pkg/terraform/
├── types.go                 # EDIT: Change.ReplacePaths (optional, omitted when absent)
├── paths.go                 # NEW: AttributePaths, tolerant UnmarshalJSON (never fails a plan)
├── paths_test.go            # NEW

pkg/diagram/
├── scene.go                 # EDIT: Node.Detail, Options.ShowValues, Scene.ShowValues; reword the "no value" comment
├── detail.go                # NEW: Detail, Attribute, AttrKind, Class; buildDetail (orchestration)
├── detail_diff.go           # NEW: changed paths of an update, path lookup in a value tree
├── detail_sensitive.go      # NEW: sensitivity of a path (plan marks, name masking)
├── detail_value.go          # NEW: one-line, shortened display value; composite summaries
├── detail_reason.go         # NEW: action_reason -> plain words
├── build.go                 # EDIT: candidateNodes fills Node.Detail for update and replace
├── detail_test.go, detail_diff_test.go, detail_sensitive_test.go,
│   detail_value_test.go, detail_reason_test.go                   # NEW
├── layout_test.go           # EDIT: layout ignores Detail (geometry equality)

pkg/report/
├── svg.go                   # EDIT: SVGOptions.ShowValues passed to diagram.Options
├── svg_tooltip.go           # NEW: tooltip text of a node and of a container, fixed limits
├── svg_render.go            # EDIT: <title> from the tooltip, role and tabindex on nodes,
│                            #       <title> on containers; geometry code untouched
├── svg_tooltip_test.go      # NEW
├── svg_safety_test.go, svg_safety_matrix_test.go, safety_test.go  # EDIT: new safety contract
├── svg_scale_test.go        # EDIT: update-heavy plan
└── testdata/svg_*.golden    # REFRESHED (diff = <title> text, role, tabindex only)

cmd/tf2report/
├── main.go                  # EDIT: --show-values flag
├── formatter.go             # EDIT: pass the flag; notice in verbose mode with other formats
├── svg_test.go              # EDIT: flag tests (default off, on, ignored with other formats)

testdata/plans/diagram/
└── change-details.json      # NEW: synthetic plan: updates (plain, sensitive, masked by name,
                             #      unknown, added, removed, nested, long, structured, hostile
                             #      text), replacements (with and without replace_paths, each
                             #      reason), create, delete, long name, count instance, module,
                             #      a resource without any sensitivity marks

docs/, README.md, docs/github-pages/docs/*   # EDIT: tooltips, sensitivity policy, --show-values,
                                             #       limits, warning about shared images
docs/github-pages/static/helper.out          # REGENERATED by the cli-helper hook
specs/002-svg-resource-diagram/              # EDIT: FR-017 and SC-005 marked superseded by 003
```

**Structure Decision**: no new package. The decision of what may be shown is made in
`pkg/diagram` (where the `Scene` is built) so that the renderer only ever receives data that is
allowed to appear in the image; the wording and the limits of a tooltip are an SVG presentation
concern and stay in `pkg/report`. A future isometric renderer reuses the `Detail` as is.

## Complexity Tracking

No constitution violation to justify. One decision worth recording, because it reverses a stated
property of spec 002: the `Scene` used to carry no attribute value at all; it now carries
shortened values for non-sensitive attributes, and only when `--show-values` is given. This is the
intent of the spec (FR-016), the carried values are exactly the ones allowed to appear in the
image, and the sensitive and secret-looking ones are still never copied into the `Scene`.

## Post-Design Constitution Re-check

After Phase 1 (research, data model, contract, quickstart) the table above still holds: the data
model keeps withheld values out of the `Scene` (data-model.md, validation rules V-1 to V-4), the
`Formatter` interface is unchanged, every rule has a planned test (quickstart.md), and no
deviation was added. **Gate result: PASS.**
