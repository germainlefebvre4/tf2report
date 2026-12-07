---

description: "Task list for the isometric Cloudcraft-style diagram feature"
---

# Tasks: Isometric Cloudcraft-style Diagram

**Input**: Design documents from `specs/005-isometric-cloudcraft-diagram/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli-contract.md, contracts/svg-isometric-contract.md, quickstart.md

**Tests**: INCLUDED. The constitution (Principle III) requires tests in the same change: table-driven,
`t.Run`, success and error paths, golden-pinned output per representative plan, `t.Helper()` and
`t.Cleanup()`. Within each story, write the tests first and see them fail.

**Organization**: grouped by user story so each story is implemented, tested and demonstrated on its
own. Story order is the spec priority order (US1 P1, US2 P1, US3 P2, US4 P2, US5 P2). Until US3 adds the
render option flags, US1 and US2 are exercised through the Go API (`SVGOptions`) and the `--style` flag
added in Phase 2.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1 to US5, only inside the story phases
- Every task names the exact file(s). Paths follow `plan.md` (Source Code section).

## Conventions that apply to every task

- Go style per `.github/instructions/go.instructions.md`; run `gofmt` and `goimports` (local prefix
  `github.com/germainlefebvre4/tf2report`); wrap errors with `fmt.Errorf("...: %w", err)`; document
  exported symbols starting with the symbol name; comments in English; no `init()`.
- Standard library only. No new entry in `go.mod`.
- Keep each function under the gocyclo limit of 15 (split routing and drawing into small helpers); lines
  at most 140 characters.
- Fixtures are synthetic. The four existing plans `testdata/plans/diagram/arch-aws.json`, `arch-azure.json`,
  `arch-gcp.json`, `arch-modules.json` (also in `examples/`) are the reference corpus; generated plans
  (about 10, 50, 200 and 300 resources) are built in test code, no new file is committed for them.
- Output must be deterministic: no map iteration on any output path (sort first), no timestamps, integer
  geometry only (no `float` on any value written to the document).
- The flat code paths MUST NOT change behavior: do not edit `renderScene`, `writeContainer`,
  `writeArchContainer`, `writeEdges`, `writeNode`, `Layout`, `layoutArchitecture` or `routeEdges`. Add new
  functions and dispatch in `SVGFormatter.Format`. The existing golden files MUST NOT change.
- `pkg/diagram` MUST NOT import `pkg/report` and MUST NOT know about pixels, projection or text.
  Layout and routing MUST NOT read `Node.Detail`.
- Constants named in `research.md` (projection 28 by 16, slot 6 by 6 cells, block height 28 px, slab
  thickness 8 px, label 15 characters on at most 2 lines, minimum text 10 px, comfortable size 6000 px (raised from 4000 by measurement, see R-011))
  are named, documented constants; tests assert the readability properties, not the numbers, so a constant
  can be tuned without changing a test.
- Commit per logical group with Conventional Commits: `feat:` code, `test:` tests, `docs:` documentation.
  Never edit `CHANGELOG.md`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green baseline and the test helpers every story relies on.

- [X] T001 Run `make test` and `gofmt -l .` on the current tree and note the result; the existing svg golden files in `pkg/report/testdata/` are the reference that must stay unchanged all along this feature
- [X] T002 [P] Create the shared test helpers in `pkg/report/svg_iso_helpers_test.go`: `isoPlan(n int) *terraform.Plan` (a plan with one VPC, three subnets and `n` resources spread over subnets, a bucket, a queue and an IAM role, with `configuration` references so that edges exist; reuse the style of `archScalePlan` in `pkg/report/svg_scale_test.go`), `parseBoxes(t, doc)` returning every element with a `data-bbox` attribute as `{class, id, x, y, w, h}`, and `overlaps(a, b)`; helpers call `t.Helper()`; also confirm that `assertGolden`, `assertWellFormed` and `assertDeterministic` in `pkg/report/svg_helpers_test.go` can be reused unchanged (no edit expected); the helper `renderIsoDoc` is added by T008 (named differently from the production function `renderIso`, because both live in `package report`), once `SVGOptions.Style` exists, so that this file compiles in Phase 1

**Checkpoint**: baseline green; `isoPlan(10)`, `isoPlan(50)` and `isoPlan(200)` build plans that the architecture view accepts.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: types, options, configuration and the `--style` switch that every story depends on. After this
phase `--style isometric` is accepted, validated and dispatched to a renderer that returns a minimal valid
document.

**CRITICAL**: no user story work can begin until this phase is complete.

- [X] T003 [P] Create `pkg/diagram/iso.go`: the types `IsoScene` (`Floors []IsoFloor`, `Slots []IsoSlot`, `Width, Depth int`, `Empty bool`), `IsoFloor` (`Container *Container`, `GX, GY, GW, GD int`, `Level int`, `Header` rectangle in cells) and `IsoSlot` (`Node *Node`, `Floor *IsoFloor`, `GX, GY int`), and the exported documented constants `SlotCells = 4`, `FootprintCells = 2`, `FloorPad = 2`, `HeaderRows = 1`, `MaxSlotCols = 5`, `MaxChildCols = 3`, `MaxTopCols = 2`, `FloorGap = 2`; add the field `Iso *IsoScene` to `Scene` in `pkg/diagram/scene.go` (nil for the flat layouts, documented); also add a documented stub `LayoutIso(s *Scene)` in `pkg/diagram/iso_layout.go` that sets `s.Iso` to an `IsoScene` with `Empty` true and no floor, so that Phase 2 compiles; T017 replaces the body
- [X] T004 [P] Extend `pkg/config/types.go` and `pkg/config/loader.go`: fields `DiagramStyle string` (`diagram_style`, default `flat`), `DiagramGrid bool` (`diagram_grid`, default true), `DiagramLabels bool` (`diagram_labels`, default true), `DiagramArrowWidth int` (`diagram_arrow_width`, default 2), `DiagramWidth int` (`diagram_width`, default 0), `DiagramHeight int` (`diagram_height`, default 0), `DiagramBackground string` (`diagram_background`, default `light`), set in `NewConfig` and with `SetDefault` so that `TF2REPORT_DIAGRAM_*` variables work; add the computed `DiagramViewSet bool` (no `mapstructure` key), true when `diagram_view` is in the configuration file (`v.InConfig("diagram_view")`) or `TF2REPORT_DIAGRAM_VIEW` is set (`os.LookupEnv`); `pkg/config` MUST NOT import `pkg/diagram` or `pkg/report`
- [X] T005 [P] Extend `pkg/config/loader_test.go` with table-driven tests: defaults of every new key; each key read from a file; each read from its environment variable; environment over file; `DiagramViewSet` false with defaults only, true with the key in the file, true with the variable, false when only `diagram_style` is set
- [X] T006 [P] Create `pkg/report/iso_options.go`: `Style` (`StyleFlat` zero value, `StyleIsometric`), `Background` (`BackgroundLight` zero value, `BackgroundDark`, `BackgroundTransparent`), `IsoOptions` with the fields and defaults `Grid` true, `Labels` true, `ArrowWidth` 2, `Width` 0, `Height` 0, `Background` light; `ParseStyle(s string) (Style, error)` (case-insensitive, empty is flat, error `invalid style: <v> (supported: flat, isometric)`); `ParseBackground`; `NewIsoOptions(grid, labels bool, arrowWidth, width, height int, background string) (IsoOptions, error)` enforcing verbatim: arrow width "1 to 6", width and height "0, or 320 to 20000", background "transparent, light, dark", each error shaped `invalid --arrow-width: 9 (accepted: 1 to 6)` and `invalid --background: pink (accepted: transparent, light, dark)`; no I/O
- [X] T007 [P] Create `pkg/report/iso_options_test.go`: table-driven tests of `ParseStyle`, `ParseBackground` and `NewIsoOptions` for every accepted value, both bounds (1, 6, 0, 320, 20000), just outside each bound (0, 7, 319, 20001), negative values, unknown background, mixed case; assert the exact message text of the contract
- [X] T008 Extend `pkg/report/svg.go`: add `Style Style`, `Iso IsoOptions` and `OnWarn func(string)` to `SVGOptions` (the formatter never writes to standard error itself); in `Format`, when `Style` is `StyleIsometric`, force `View` to `diagram.ViewArchitecture`, build the scene as today, call `diagram.LayoutIso` instead of `diagram.Layout`, then `renderIso`; the flat branch stays byte for byte as today; add a temporary `renderIso` stub in `pkg/report/svg_iso.go` that writes a minimal valid `<svg>` with `<title>` and `<desc>` (replaced in US1) Also add the test helper `renderIsoDoc(t, plan, opts)` to `pkg/report/svg_iso_helpers_test.go`: it calls `NewSVGFormatter` with `Style: StyleIsometric`, asserts the error is nil and returns the document.
- [X] T009 Extend `cmd/tf2report/main.go`: flag `--style` (help `style of the svg diagram: flat or isometric (isometric uses the architecture view)`), override `cfg.DiagramStyle` when given, call `report.ParseStyle` right after `report.ParseView` and before the plan is read; if the style is isometric, `cfg.DiagramView` is `modules` and `cfg.DiagramViewSet` is true (set it to true when `--view` was given, with `cmd.Flags().Changed("view")`), stop with `--style isometric is available on the architecture view only (got view modules)`; if the view was not set explicitly, use the architecture view; pass `style` through `svgFlags` in `cmd/tf2report/formatter.go` and into `report.SVGOptions`
- [X] T010 [P] Create `cmd/tf2report/iso_test.go` (black-box, same helpers as `cmd/tf2report/svg_test.go`): `--style isometric` on `examples/arch-aws.json` exits 0 and prints a well-formed SVG; `--style cubist` exits 1 with `invalid style: cubist (supported: flat, isometric)` before the plan is read (use a missing plan file to prove it); `--style isometric --view modules` exits 1 with the architecture-only message; `--style isometric` with the key `diagram_view: modules` in a config file exits 1; `--style isometric` with no view works and `diagram_view: architecture` works; the style from `diagram_style` in a file and from `TF2REPORT_DIAGRAM_STYLE`, flag over environment over file

**Checkpoint**: `go test ./pkg/config ./pkg/report ./cmd/...` green; the flat outputs and goldens are unchanged; `tf2report -f svg --style isometric` returns a minimal valid document.

---

## Phase 3: User Story 1 - Get an isometric picture of my infrastructure (Priority: P1) MVP

**Goal**: the architecture scene drawn as nested slabs and blocks with icons, names, status cues, tooltips
and orthogonal arrows, in a deterministic image.

**Independent Test**: run `tf2report -p examples/arch-aws.json -f svg --style isometric` and open the image:
the network is a slab, subnets are slabs on it, resources are blocks standing on their container with icon,
name and status cues, dependencies are arrows on the isometric axes; two runs give identical bytes.

### Tests for User Story 1

- [X] T011 [P] [US1] Create `pkg/diagram/iso_layout_test.go`: table-driven tests of `LayoutIso` on scenes built with `Build(plan, Options{View: ViewArchitecture})` from the four reference plans and from small hand-made plans: every drawn resource has exactly one slot (the "drawn exactly once" rule), no two slots overlap (integer rectangle test on `SlotCells` by `SlotCells`), every slot lies inside the content area of its floor (floor minus `FloorPad` and the header band), a child floor lies inside its parent, sibling floors do not overlap and are `FloorGap` apart, a backed container (network, subnet) is a floor and its backing node has no slot, direct resources are ordered by `(Layer, address)` in rows of at most `MaxSlotCols`, child floors in rows of at most `MaxChildCols`, top-level floors in rows of at most `MaxTopCols`, an empty scene gives `Empty` and no floor, one resource and no container gives one floor, two runs give identical results, the function does not read `Node.Detail`
- [X] T012 [P] [US1] Create `pkg/report/svg_iso_proj_test.go`: tests of `project(gx, gy, z)` with the constants of research R-004 (`x = (gx - gy) * 28`, `y = (gx + gy) * 16 - z`): origin, one step on each axis, elevation, negative results, integer exactness, and the depth sort key (`gx + gy` of the footprint front corner, ties by `gx` then address) that never ties for two different slots
- [X] T013 [P] [US1] Create `pkg/report/svg_iso_route_test.go`: tests of the lattice routing on hand-made obstacle layouts: a path exists between any two slots of one floor and of two floors, a path never enters a block footprint, never enters a label rectangle (with the 4 px pad), uses fewer bends when equal length paths exist, equal inputs give identical polylines (run 20 times), edges are routed in `(from, to)` order, parallel arrows in one channel get distinct lanes spaced `max(3 * thickness, 6)` px with at most 5 lanes, an arrow towards a slab ends at the middle of its header band, the fallback straight polyline is counted and the counter is zero on the four reference plans Add a case where two resources depend on each other (a cycle in the edges): routing finishes, both arrows are drawn or one is dropped by the same rule as the architecture `Scene`, and the output is deterministic.
- [X] T014 [P] [US1] Create `pkg/report/svg_iso_test.go`: tests on `renderIsoDoc(t, plan, SVGOptions{Style: StyleIsometric})` for the four reference plans and `isoPlan(10)`: well formed XML (`assertWellFormed`), root attributes (`viewBox`, `width`, `height`, `role="img"`, `<title>`, `<desc>` with counts per status), no `<script>`, no `on*` attribute, no external reference, the drawing order of the contract (legend, grid, slabs parents first, arrows, blocks back to front), one `block` per resource and none for the backing resources of networks and subnets, slabs for networks, subnets and groups with the labels of the architecture view (group labels in the fixed order), each block has the class `status-<status>` and the status cues (symbol, dash, muted opacity and `context` class for unchanged), the tooltip of each block and slab is byte for byte the text of `nodeTooltip` and `containerTooltip` of the flat architecture view for the same plan, the number of arrows equals the number of edges of the architecture `Scene`, no arrow for containment, a plan with nothing to show gives a valid image with `No resources to display` and exit status 0, a type filter that leaves a container empty draws no slab for it except the placeholder of the architecture view (same containers as the flat architecture view for the same filters), deterministic output (`assertDeterministic`) Add a cycle case: a hand-made plan where two resources reference each other and `diagram/arch-modules.json` (variable cycle): the image is produced without failure or endless processing.
- [X] T015 [P] [US1] Create `pkg/report/svg_iso_golden_test.go`: golden files `pkg/report/testdata/svg_iso_aws.golden`, `svg_iso_azure.golden`, `svg_iso_gcp.golden`, `svg_iso_modules.golden` from `diagram/arch-*.json` with `SVGOptions{Style: StyleIsometric}`, using `assertGolden` and the `-update` convention; review every produced image in a browser before committing it
- [X] T016 [P] [US1] Extend the safety and accessibility tests to the isometric style (FR-006, FR-019): in `pkg/report/svg_safety_matrix_test.go` add the option sets `isometric`, `isometric + type filter`, `isometric + show values`, `isometric + hostile pack` (`SVGOptions{Style: StyleIsometric, ...}`) so that the existing checks apply: well formed, deterministic, no attribute value at all without `ShowValues`, no withheld or sensitive value with it; create `pkg/report/svg_iso_a11y_test.go` asserting for every block and slab: `<title>` tooltip, `role` and `tabindex` on blocks, the root `<title>` and `<desc>`, no executable content (reuse `checkExecutable` from `pkg/report/svg_a11y_test.go`), and that with labels shown every resource name is visible as text (the image is complete without tooltips or scripts)

### Implementation for User Story 1

- [X] T017 [US1] Replace the stub of `LayoutIso(s *Scene)` (created in T003) in `pkg/diagram/iso_layout.go` with the real implementation: reuse the order of the architecture `Scene` (do not regroup); size each floor bottom-up in cells (content area = direct resource rows, then child rows, plus `FloorPad` on every side and `HeaderRows` along the front-left edge, minimum width so a header label of 6 cells fits), place top-level floors in rows of at most `MaxTopCols` with `FloorGap`, fill `Scene.Iso` (`Floors` parents first then alphabetical, `Slots` in `(Layer, address)` order, `Width`, `Depth`, `Empty`); integer arithmetic only, ties broken alphabetically; the file imports nothing outside `pkg/diagram`
- [X] T018 [P] [US1] Create `pkg/report/svg_iso_proj.go`: the named constants `isoHalfW = 28`, `isoHalfH = 16`, `blockH = 28`, `slabThickness = 8`, `labelCharsPerLine = 15`, `labelLines = 2`, `baseFont = 12`, the pure `project(gx, gy, z int) point`, `floorBounds` (bounding box of every slab and block in pixels, with the label rectangles), and the depth-order function used by the drawer
- [X] T019 [P] [US1] Create `pkg/report/svg_iso_theme.go`: the `isoTheme` struct (floor, slab fill per level, slab side shades, grid line, status faces top, left and right indexed by `diagram.Status` derived from the flat `statusStyles` table so the color meaning is unchanged, text, halo, arrow) and the light palette as a package variable; the dark and transparent palettes are added in US3; side faces are darker shades of the status stroke color, computed once and stored as constants (no runtime color math)
- [X] T020 [US1] Implement routing in `pkg/report/svg_iso_route.go`: `routeIso(scene *diagram.Scene, geo isoGeometry) []isoRoute` with A* on the cell lattice (cost = length + bend penalty + crossing penalty for already routed arrows; obstacles = block footprints, label rectangles tested in screen space with a 4 px pad, header bands; tie-break `(cost, y, x, direction)`), edges in `(from, to)` order, lane assignment per channel with spacing `max(3 * thickness, 6)` and at most 5 lanes (later arrows share lane 0), end at the edge of the dependency footprint or at the middle of a slab header band, the straight polyline fallback with a counter; functions kept small for gocyclo 15
- [X] T021 [US1] Implement drawing in `pkg/report/svg_iso_draw.go`: `writeIsoSlab` (top face, left and right sides at `slabThickness * level`, status stroke and dash for a resource-backed slab with icon, name and status symbol skewed along the front-left edge, group and placeholder slabs with their label and count, label truncated to 4 characters per cell of edge length minus one, `<title>` from `containerTooltip` or `nodeTooltip` of the backing node, `class="slab <kind>"`, `data-level`, `data-bbox`), `writeIsoBlock` (left, right and top faces with the status tint, dash and opacity, the icon via `<use>` of the shared `<symbol>` with a `matrix` that maps the icon square onto the top face, `role="img"`, `tabindex="0"`, `<title>` from `nodeTooltip`, `class="block status-<status>"` plus `context`, `data-bbox`), `writeIsoLabel` (upright, centered below the front corner, at most two lines of 15 characters, ellipsis when cut, `class="label"`, `data-bbox`), `writeIsoEdges` (polyline on the isometric axes, `stroke-linejoin="round"`, `marker-end`, `data-from`, `data-to`); every text goes through `esc` Arrows get a short vertical stem at each end (at most 8 px per level of elevation difference) that joins the arrow elevation to the foot of the block or to the header band, with `class="edge"` kept on the whole polyline.
- [X] T022 [US1] Replace the stub in `pkg/report/svg_iso.go` with `renderIso(s *diagram.Scene, icons *iconSet, opts IsoOptions, warn func(string)) string`: resolve the icon chain per node like `renderScene` (reuse `iconSet.resolve`, one `<symbol>` per family in `<defs>`), the `<marker>` for arrow heads, the root element (`xmlns`, `viewBox`, `width`, `height`, `role="img"`, font stack, `<title>`, `<desc>` with counts per status, `preserveAspectRatio="xMidYMid meet"`), the white background rectangle (the `light` default), the legend of the flat views reused for the statuses present, then slabs, arrows and blocks in the order of the contract; the empty scene prints `No resources to display`
- [X] T023 [US1] Run T011 to T016 until green; generate the golden files of T015 with `go test ./pkg/report -run Iso -update`, open each image in a browser and review it against the contract; check that no flat golden changed (`git status pkg/report/testdata`)

**Checkpoint**: User Story 1 works end to end through the Go API and `--style isometric`; goldens pinned; flat goldens untouched.

---

## Phase 4: User Story 2 - Stay readable, whatever the size of the plan (Priority: P1)

**Goal**: readability is a tested property of the image: no overlap, minimum text size, no arrow across a
label, proportions kept, a warning instead of silent degradation.

**Independent Test**: produce the image for plans of about 10, 50 and 200 resources and run the geometry
tests: zero overlap, zero arrow across a label, labels at or above 10 px effective.

### Tests for User Story 2

- [X] T024 [P] [US2] Create `pkg/report/svg_iso_geometry_test.go`: for the four reference plans and `isoPlan(10)`, `isoPlan(50)`, `isoPlan(200)`, parse the output with `parseBoxes` and assert: zero overlap between any two block labels, between a block label and a block of another resource, between a block and an icon of another block, and between slab labels and blocks; every block label and slab label has a font size of at least 10 px times the scale (read from `font-size` and the `viewBox`-to-`width` ratio); no arrow polyline segment intersects a label rectangle (segment-rectangle test, integer); no block is hidden by another (the depth order of the contract holds for every pair of overlapping bounding boxes); count the arrow crossings per plan and compare each count with the ceiling in a package variable `isoCrossingCeiling` (map plan name to maximum, initially empty: while a plan has no ceiling its count is only logged with `t.Logf`)
- [X] T025 [P] [US2] Create `pkg/report/svg_iso_scale_test.go`: `isoPlan(50)` renders in under 2 s and under 2 MB (SC-007), `isoPlan(300)` in under 5 s, both well formed, every resource drawn once, no arrow fallback used, the 300 resource image triggers the comfortable-size warning when it exceeds 4000 px and the 50 resource image does not, a plan of one resource gives a readable image, a plan with 40 resources in one subnet grows the slab instead of overlapping blocks
- [X] T026 [P] [US2] Create `pkg/report/svg_iso_theme_test.go`: a function that computes the WCAG contrast ratio of two hex colors, asserts at least 4.5:1 for the text color against every status top face and slab fill in the light palette (the dark and transparent palettes are covered in T036)
- [X] T027 [P] [US2] Create `pkg/report/svg_iso_hostile_test.go`: resource, container, module and icon names with `<`, `>`, `&`, quotes, control characters, a 300 character name, a name of only special characters, and `hostilePlan()` from `pkg/report/svg_helpers_test.go`: the image is well formed, labels are shortened to two lines of 15 characters, the full name is in the tooltip, no overlap; unknown resource types and unknown providers get a generic block with its generic icon and stay readable (spec User Story 2 scenario 6)
- [X] T028 [P] [US2] Create `pkg/report/svg_iso_check_test.go`: table-driven tests of the readability checks, `effectiveTextSize(scale)` (12 times the scale) and the two warnings: text under 10 px at a requested size gives exactly the message of the CLI contract with the scale value, an image above 4000 px on its longest side gives the comfortable-size message with the real width, neither warning when the image is fine, both can appear together, warnings go to `OnWarn` only and never to a writer, the image is still produced

### Implementation for User Story 2

- [X] T029 [US2] Create `pkg/report/svg_iso_check.go`: constants `minTextPx = 10` and `comfortablePx = 4000`, `effectiveTextSize` and `checkReadable(widthPx, heightPx, scalePermille int)` (the scale is an integer ratio in permille: no float is ever written to the document), and `warnings(...) []string` returning the two messages of the CLI contract; wire it in `renderIso` so that `OnWarn` is called once per message before the document is written, in a fixed order
- [X] T030 [US2] Tune the constants of `pkg/report/svg_iso_proj.go` and the spacing of `pkg/diagram/iso.go` until T024 and T025 pass on every plan (slot size, margins, block height, label placement); if a numeric constant changes, update its value in `research.md` R-005 in the same commit
- [X] T031 [US2] Make long labels and hostile names safe in `pkg/report/svg_iso_draw.go`: label wrapping at 15 characters on at most 2 lines, no wrap inside a multi-byte rune (use `utf8`), ellipsis on the second line, slab labels truncated to the capacity of the header band, the full name only in `<title>`
- [X] T032 [US2] Verify the lane-exhaustion case of the router in `pkg/report/svg_iso_route.go`: when lanes run out the arrows share lane 0 but keep the no-label-crossing guarantee; add a regression case to `pkg/report/svg_iso_route_test.go` with 8 parallel dependencies in one channel at `ArrowWidth` 6
- [X] T033 [US2] Run T024 to T028 until green; fill `isoCrossingCeiling` in `pkg/report/svg_iso_geometry_test.go` with the arrow crossing counts measured on the reference plans (the ceiling is only ever lowered afterwards, and a raise needs a reviewed reason in the commit message)

**Checkpoint**: User Stories 1 and 2 are both green; the geometry tests prove the readability rules on every plan size.

---

## Phase 5: User Story 3 - Tune the rendering the way Cloudcraft does (Priority: P2)

**Goal**: grid, labels, arrow width, image size and background are options with defaults, ranges,
validation and an effect limited to their own aspect of the image.

**Independent Test**: produce the image with the defaults, then once per option with a non-default value,
and compare: only the matching aspect changes.

### Tests for User Story 3

- [X] T034 [P] [US3] Create `pkg/report/svg_iso_options_test.go`: for each option, render the default and the changed image on `examples/arch-aws.json` and assert the diff is limited to its aspect: `Grid` false removes the `grid` pattern and polygon and nothing else; `Labels` false removes every `class="label"` of blocks, keeps slab labels, keeps the tooltips with names; `ArrowWidth` N sets `stroke-width="N"` on every arrow and scales the head, and the geometry of blocks is identical; `Background` transparent has no background rectangle, dark has the dark rectangle and palette, light the white one; no other byte differs (compare with the changed aspect masked)
- [X] T035 [US3] Extend `pkg/report/svg_iso_options_test.go` with size tests: `Width` only derives the height from the proportions of the drawing, `Height` only derives the width, both fit and center the drawing without stretching (`preserveAspectRatio="xMidYMid meet"`, the `viewBox` widened or heightened to the requested aspect), the ratio `width/height` of the root equals the requested one, the drawing ratio is unchanged, a size far from the proportions (100 by 4000 within range) still centers, sizes at the bounds 320 and 20000, and a requested size that pushes text under 10 px produces the image plus exactly the warning of the CLI contract
- [X] T036 [P] [US3] Extend `pkg/report/svg_iso_theme_test.go` with the contrast test for the dark palette (text on every dark top face and slab fill, at least 4.5:1) and for the transparent background (light palette text with a halo of the opposite color: assert the halo attributes `stroke`, `stroke-width="3"` and `paint-order="stroke"` on every text element) Also add the option sets `isometric + dark background` and `isometric + transparent background` to `pkg/report/svg_safety_matrix_test.go` so that the value rules apply to every palette.
- [X] T037 [P] [US3] Extend `cmd/tf2report/iso_test.go` with option tests: each of `--grid=false`, `--labels=false`, `--arrow-width 4`, `--width 1600`, `--height 900`, `--background dark` changes the output as expected; each invalid value exits 1 before the plan is read with the exact message (`invalid --arrow-width: 9 (accepted: 1 to 6)`, `invalid --width: 100 (accepted: 0, or 320 to 20000)`, `invalid --background: pink (accepted: transparent, light, dark)`); the keys `diagram_grid`, `diagram_labels`, `diagram_arrow_width`, `diagram_width`, `diagram_height`, `diagram_background` from a file; the same through `TF2REPORT_DIAGRAM_*`; precedence flag over environment over file over default; `--grid=false` on the flag wins over `diagram_grid: true` in the file, and an absent `--grid` does not override `diagram_grid: false` Also: an invalid value with `-f markdown` still exits 1 with the same message (FR-013 applies whatever the format).

### Implementation for User Story 3

- [X] T038 [US3] Add the dark and transparent palettes to `pkg/report/svg_iso_theme.go` (same structure as the light palette, status color meaning unchanged, color never the only cue) and the halo function for the transparent background; the choice of palette comes from `IsoOptions.Background`
- [X] T039 [US3] Implement the grid in `pkg/report/svg_iso.go`: one `<pattern>` of a diamond tile (56 by 32 px) and one polygon covering the floor bounding diamond plus one cell, `class="grid"`, drawn above the background and below the slabs; with `Grid` false neither the pattern nor the polygon is written
- [X] T040 [US3] Implement labels, arrow width and background in `pkg/report/svg_iso_draw.go` and `pkg/report/svg_iso.go`: `Labels` false skips `writeIsoLabel` only; the arrow `stroke-width` is `ArrowWidth` and the `<marker>` is sized from it (`markerUnits="strokeWidth"`) with lane spacing from T020; the background rectangle follows `Background`, none for transparent
- [X] T041 [US3] Implement size fitting in `pkg/report/svg_iso_proj.go` and `pkg/report/svg_iso.go`: natural size = bounding box plus margin and legend at scale 1; `Width` only or `Height` only derive the other side by integer rounding of the proportions; both given widen or heighten the `viewBox` to the requested aspect with the drawing centered; root `width` and `height` are the requested or natural values; scale for `effectiveTextSize` = requested over natural
- [X] T042 [US3] Wire the options in `cmd/tf2report/main.go` and `cmd/tf2report/formatter.go`: flags `--grid` (bool, default true), `--labels` (bool, default true), `--arrow-width` (int), `--width` (int), `--height` (int), `--background` (string) with the help texts of the CLI contract; override the matching `cfg.Diagram*` field only when the flag was given (`cmd.Flags().Changed`); build `report.IsoOptions` with `report.NewIsoOptions` right after the style and before the plan is read (also when the format is not svg, so an invalid value is reported); pass them in `report.SVGOptions.Iso`; connect `OnWarn` to standard error, always on, one line per warning
- [X] T043 [US3] Run T034 to T037 until green; confirm with `go run ./cmd/tf2report -h` that the six new flags (next to `--style`) and their help texts appear

**Checkpoint**: each option works alone, is validated before the plan is read, follows the configuration precedence and has no side effect on the other aspects.

---

## Phase 6: User Story 4 - Recognize resources by service icons on blocks (Priority: P2)

**Goal**: blocks carry the service icon chosen like in the flat views, user icons win, unknown types get a
generic icon, an icon is defined once, and no asset without a licence notice is embedded.

**Independent Test**: render a plan with AWS, Azure, GCP and Kubernetes resources and an unknown type, with
and without `--icons-dir`, and check the icon of each block.

### Tests for User Story 4

- [X] T044 [P] [US4] Create `pkg/report/svg_iso_icons_test.go`: a block of each known family (AWS, Azure, GCP, Kubernetes fixtures) uses the symbol `icon-<family>` chosen by the same chain as the flat view (compare the `<use href>` of the same resource in both styles); an unknown type gets the generic symbol and no error; a user pack from `t.TempDir()` wins over the embedded icon for its family and not for the others; a user icon with a `<script>`, an event handler or an external reference is rejected and the embedded icon is used (same validation as `specs/002` FR-016) and `OnSkip` is called; a missing icon directory returns the actionable error of spec 002 before any output; 20 blocks of one family give exactly one `<symbol>` and 20 `<use>`; the document growth for 10 more blocks is bounded like in `TestSVG_IconDefinedOnce`; the `<use>` of a block carries the top-face `matrix` transform and a resource muted as no-op keeps its opacity
- [X] T045 [P] [US4] Create `pkg/report/icons_notice_test.go` (SC-008): every file under `pkg/report/icons/vendor/aws`, `azure`, `gcp` and `k8s` belongs to a provider named in `pkg/report/icons/vendor/NOTICE.md`, and the test fails when a new vendor directory or provider appears without an entry; also assert that no file whose name contains `cloudcraft` exists under `pkg/report/icons/` (FR-016)

### Implementation for User Story 4

- [X] T046 [US4] Verify and, if needed, fix `pkg/report/svg_iso_draw.go` so that the block icon uses `iconSet.resolve(node.Family)` and the single `<defs>` of `renderIso` for every family used (including icons from the user pack); the affine `matrix` maps the 24 by 24 symbol viewBox onto the top face diamond and is computed from the projection constants (no float)
- [X] T047 [US4] Make the empty-chain case explicit in `pkg/report/svg_iso_draw.go`: when `resolve` finds nothing (cannot happen with the built-in generic glyph, but guard it) the block is drawn without an icon and stays readable, with a test case added to `pkg/report/svg_iso_icons_test.go`
- [X] T048 [US4] Run T044 and T045 until green; if `NOTICE.md` needs a sentence about the isometric blocks (shapes drawn by tf2report, icons unchanged), add it to `pkg/report/icons/vendor/NOTICE.md`

**Checkpoint**: icons on blocks behave like in the flat views, the licence gate is automated.

---

## Phase 7: User Story 5 - Keep the flat views and every other format unchanged (Priority: P2)

**Goal**: no existing output changes; options without effect are ignored without failing.

**Independent Test**: produce every existing output on the existing example plans with the same options
before and after the change and compare byte for byte.

### Tests for User Story 5

- [X] T049 [P] [US5] Create `pkg/report/svg_iso_unchanged_test.go` (SC-006): for every plan of `examples/` and `testdata/plans/`, the output of markdown, text, json and svg (default view and architecture view) with no style equals the output with `Style: StyleFlat` explicit, and equals the golden files already committed; with isometric render options set and `Style` flat, the output is identical to the output without them
- [X] T050 [P] [US5] Extend `cmd/tf2report/iso_test.go` with black-box tests: `-f markdown`, `text` and `json` with `--style isometric`, `--grid=false`, `--arrow-width 3`, `--width 800`, `--background dark` give exactly the same output as without them and exit 0; without `--verbose` nothing is written to standard error; with `--verbose` one notice per given option, exact texts `--style is ignored: it only applies to the svg format`, `--grid is ignored: it only applies to the isometric style` (for svg with the flat style) and so on for each option; the existing `TestCLI_ExistingFormatsUnchanged` still passes Valid values only; add the case `--arrow-width 9 -f markdown`, which exits 1 with `invalid --arrow-width: 9 (accepted: 1 to 6)` (an invalid value is never ignored).
- [X] T051 [US5] Extend `cmd/tf2report/iso_test.go` with the view cases: isometric with no view uses the architecture view and equals the output of `--view architecture` for the grouping (same containers and resources); `--style flat --view architecture` is the unchanged flat architecture view of spec 004

### Implementation for User Story 5

- [X] T052 [US5] Add the verbose notices in `cmd/tf2report/formatter.go`: for a format other than svg, one line per given isometric option and for `--style`; for svg with the flat style, one line per given render option; only in verbose mode; a failed write to standard error has no recovery (same pattern as the existing notices)
- [X] T053 [US5] Confirm that `SVGFormatter.Format` in `pkg/report/svg.go` takes the flat branch unchanged when `Style` is `StyleFlat`, and run `go test ./...` to confirm that no existing golden changed (`git diff --stat pkg/report/testdata` shows only added files)
- [X] T054 [US5] Run T049 to T051 until green

**Checkpoint**: nothing existing moved; every ignored option is reported only in verbose mode.

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: documentation, reference image, quality gates and the quickstart.

- [X] T055 [P] Update `README.md`: the isometric style, the style and the six render options with defaults and ranges, an example command, the readability rules, the large-plan warning and the licence statement for the icons; no emoji
- [X] T056 [P] Update `docs/OUTPUT_FORMATS.md` and `docs/github-pages/docs/output-formats.md`: the isometric style section (what is drawn, the slab and block language, the options table, the size rules, the warnings, the architecture-view-only rule, `--icons-dir` and `--show-values` combinations), no emoji
- [X] T057 [P] Update `docs/CONFIGURATION.md`, `docs/github-pages/docs/configuration.md`, `docs/USAGE.md`, `docs/github-pages/docs/usage.md` and `tf2report.yaml.example` with the seven keys, the seven variables `TF2REPORT_DIAGRAM_*` and the precedence
- [X] T058 Regenerate `docs/github-pages/static/helper.out` with `go run ./cmd/tf2report -h > docs/github-pages/static/helper.out` (the `cli-helper` pre-commit hook does the same) and commit the result
- [X] T059 Extend `scripts/svg-doc.sh` with a third output `docs/github-pages/static/img/svg-isometric.svg` generated from `examples/arch-aws.json` with `--style isometric`, update the usage comment of the script and the `svg-doc` target comment in `Makefile`, run `make svg-doc`, open the three images in a browser and reference the isometric one from `docs/github-pages/docs/output-formats.md` (generated, not hand-written, like `svg-architecture.svg`)
- [X] T060 [P] Extend `scripts/svg-samples.sh` so the sample gallery also produces the isometric image of every sample plan that the architecture view accepts
- [X] T061 Run the 100-run determinism check of `quickstart.md` section 6 on `examples/arch-aws.json` (one distinct hash) and the timing check (under 2 s for the 50 resource plan, SC-007); fix any non-determinism found (a map range or an unstable sort) in the file concerned and add a regression test
- [X] T062 Run the full quality gate: `gofmt -l .` empty, `goimports -local github.com/germainlefebvre4/tf2report -l .` empty, `go vet ./...`, `go test ./...`, `pre-commit run --all-files`, plus a check that `go.mod` and `go.sum` are unchanged and that `pkg/diagram` does not import `pkg/report` (a test in `pkg/diagram` guards it, extend it if it exists) and `pkg/config` imports neither Add an offline guard (FR-021): no non-test file of `pkg/diagram`, `pkg/report`, `pkg/config` or `cmd/tf2report` imports `net`, `net/http` or `os/exec`.
- [X] T063 Walk through `specs/005-isometric-cloudcraft-diagram/quickstart.md` sections 1 to 6 by hand with the built binary, open the produced images in a browser (light, dark and transparent over a dark page), and fix any gap between the documented and the observed behavior Also check by hand: arrow ends look attached to their blocks (stems), and ask one person who does not know the project to name the network, the subnets and the changing resources of the 10-resource reference image in under 2 minutes (SC-003). (Done by the agent: the sections 1 to 6 commands and the visual check in headless Chrome. NOT done: the SC-003 test with a person, which only a human can run.)
- [X] T064 Re-check the Constitution Check of `plan.md` against the code and record the result under "Post-design re-check" (add a "Final re-check against the code" paragraph like spec 004): layering, no new dependency, no new asset, flat paths untouched, synthetic fixtures, no emoji in the docs; do not edit `CHANGELOG.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: no dependency.
- **Foundational (Phase 2)**: depends on Setup; BLOCKS all user stories.
- **US1 (Phase 3)**: depends on Phase 2. MVP.
- **US2 (Phase 4)**: depends on US1 (it measures and tunes the US1 output).
- **US3 (Phase 5)**: depends on US1 (options change the US1 drawing); independent of US2 except that the size warning of T035 uses `svg_iso_check.go` from T029, so run T029 first.
- **US4 (Phase 6)**: depends on US1 (blocks and icons); independent of US2 and US3.
- **US5 (Phase 7)**: T049 depends on Phase 2 only; T050 to T052 depend on US3 (T042), which adds the flags that they test and report on.
- **Polish (Phase 8)**: depends on the stories that are in scope.

### Within Each Story

- Tests first and failing, then implementation, then the "run until green" task.
- Types and options before layout, layout before routing, routing before drawing, drawing before the
  document.

### Parallel Opportunities

- Phase 1: T001 and T002 are independent of each other.
- Phase 2: T003, T004, T005, T006, T007 and T010 touch different files; T008 and T009 follow T006.
- US1 tests T011 to T016 are all in different files; T018 and T019 are parallel; T017, T020, T021 and T022
  follow in that order.
- US2 tests T024 to T028 in parallel; US3 tests T034 to T037 mostly in parallel (T034 and T035 share a file,
  so sequential); US4 tests T044 and T045; US5 tests T049 to T051 (T050 and T051 share a file).
- Documentation tasks T055 to T057 and T060 in parallel.

### Parallel Example: User Story 1

```bash
# Launch the tests of User Story 1 together:
Task: "Layout tests in pkg/diagram/iso_layout_test.go"
Task: "Projection tests in pkg/report/svg_iso_proj_test.go"
Task: "Routing tests in pkg/report/svg_iso_route_test.go"
Task: "Structure tests in pkg/report/svg_iso_test.go"

# Then the independent implementation files:
Task: "Projection constants in pkg/report/svg_iso_proj.go"
Task: "Light palette in pkg/report/svg_iso_theme.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 and 2)

1. Phase 1 and Phase 2.
2. Phase 3 (US1) and stop to validate with `quickstart.md` section 1.
3. Phase 4 (US2): the feature is only releasable once readability is proven, because the spec makes it a
   hard constraint ("doit etre et rester lisible"); US1 alone is a demo, US1 plus US2 is the MVP.

### Incremental Delivery

1. Setup, Foundational, US1, US2: MVP (isometric image with defaults, readable at every size).
2. US3: options. 3. US4: icon guarantees and licence gate. 4. US5: unchanged-output guarantees.
5. Polish: docs, reference image, gates.
6. Each story adds value without breaking the previous ones; the flat goldens never change.

### Suggested pull requests

- PR 1: Phases 1 to 3 (`feat: add isometric svg style`).
- PR 2: Phase 4 (`feat: guarantee isometric readability`).
- PR 3: Phases 5 to 7 (`feat: add isometric render options`).
- PR 4: Phase 8 (`docs: document the isometric style`).

---

## Notes

- [P] tasks = different files, no dependencies.
- [Story] label maps a task to its user story for traceability.
- The spec requirement coverage: FR-001, FR-002 (T009, T049, T053); FR-003 to FR-005 and FR-007 (T011, T014, T017 to
  T022); FR-006 (T014, T016, T021); FR-008, FR-009, FR-012 (T024 to T030); FR-010, FR-011, FR-013, FR-014 (T034 to T042); FR-015, FR-016
  (T044 to T048); FR-017 (T014, T061); FR-018 (T014); FR-019 (T014, T016, T021); FR-020 (T050, T052); FR-021
  (conventions, T062); FR-022 (T055 to T059).
- Verify tests fail before implementing; commit after each task or logical group.
- Avoid: editing the flat code paths, floats in output values, map iteration on output paths.

## Phase 9: Convergence

- [ ] T065 Measure the distance between every arrow and every slab label on the isometric corpus (aws, azure, gcp, modules, iso10, iso50), then move the arrival point of an arrow on a slab header band away from the label text, or raise the label margin of the router above the 4 px used today, so that no arrow end or run lies within a documented clearance of a slab label; extend `svg_iso_geometry_test.go` with that clearance and regenerate the isometric goldens per FR-008, US2/AC4 (partial)
- [X] T066 Record the arrow head cap (`maxHeadPx` 12 px, `headSize`) and the mid-grey grid of the transparent background in `contracts/svg-isometric-contract.md` and `research.md`, or remove them if they are not wanted, per FR-007, FR-010 (unrequested)
