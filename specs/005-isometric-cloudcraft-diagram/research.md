# Research: Isometric Cloudcraft-style Diagram

Decisions for the open points of [spec.md](spec.md). Format: Decision, Rationale, Alternatives.

## R-001: Selection and option names

**Decision**: `--style flat|isometric` (default `flat`), then six render options with flat names:
`--grid` (bool, default on), `--labels` (bool, default on), `--arrow-width` (integer pixels, 1 to 6,
default 2), `--width` and `--height` (integer pixels, 320 to 20000, default 0 meaning computed from
content), `--background transparent|light|dark` (default `light`). Configuration keys
`diagram_style`, `diagram_grid`, `diagram_labels`, `diagram_arrow_width`, `diagram_width`,
`diagram_height`, `diagram_background`; variables `TF2REPORT_DIAGRAM_*`. Precedence is the existing
one. Booleans on the command line use `--grid=false`; the command line wins only if the flag was
given (`Changed`).

**Rationale**: `diagram_view` already uses the `diagram_` prefix, so keys are consistent. A style is
independent from the view, as the spec says. Flat flag names stay short and could later apply to the
flat rendering too. Defaults give a good image with no option (FR-009, User Story 3).

**Alternatives**: `--view isometric` (mixes grouping and drawing, breaks FR-003 independence); one
`--render-options k=v,k=v` flag (compact but not discoverable in `-h`, and hard to validate with a
message that lists accepted values); a new format `svg-iso` (violates the constitution: a format is a
`Formatter`, and this one shares icons, tooltips and filters with `svg`).

## R-002: Where the options are validated

**Decision**: in `cmd`, right after the view, before the plan is read, through
`report.ParseStyle` and `report.NewIsoOptions`. Each error names the option, the bad value and the
accepted values or range, for example `invalid --arrow-width: 9 (accepted: 1 to 6)`. Validation runs
whatever the format, because an invalid value in the configuration file is a mistake worth reporting.
Options given with the flat style or a non-svg format are ignored; a notice goes to standard error
only with `--verbose` (FR-020, User Story 5).

**Rationale**: same pattern as `ParseView` (spec 004 FR-014). One place builds the options.

**Alternatives**: validating in `pkg/config` (would make `config` depend on the allowed values of a
renderer, against the layering).

## R-003: Explicit modules view detection

**Decision**: the spec says the isometric style uses the architecture view when no view is given, and
stops when the modules view is requested explicitly. `diagram_view` has the default `modules`, so the
resolved value cannot tell the two apart. `config.Config` gets a boolean `DiagramViewSet`: true when
the key is present in the file, when `TF2REPORT_DIAGRAM_VIEW` is set, or when `--view` is given.
`cmd` fails with `--style isometric is available on the architecture view only (got view modules)`
only when `DiagramViewSet` is true and the view is `modules`.

**Rationale**: keeps the default value and every existing test of the configuration untouched; no
behavior change for the flat style.

**Alternatives**: change the default of `diagram_view` to empty (touches the loader tests and the 004
docs for a detail that only this feature needs); silently force the architecture view (hides a
mistake, contradicts FR-001).

## R-004: Projection

**Decision**: fixed integer projection. One floor cell is a diamond of 56 px by 32 px: half-width 28,
half-height 16 (slope 29.7 degrees, close enough to the 30 degrees of true isometric, and every
coordinate stays an integer). Screen position of a floor point `(gx, gy)` at elevation `z`:
`x = (gx - gy) * 28`, `y = (gx + gy) * 16 - z`. Elevation unit is the pixel.

**Rationale**: integer geometry is a project constraint (determinism, byte-identical output, no float
formatting). A 2:1 ratio (26.6 degrees) is common in pixel art but looks flatter than Cloudcraft; 28:16
is visually indistinguishable from 30 degrees.

**Alternatives**: exact 30 degrees (needs `tan 30` rounding on every point, hurts determinism across
platforms for no visible gain); a configurable angle (more options, more tests, no user need).

## R-005: Slot, block and slab geometry

**Decision**:

- Resource slot: 6 by 6 cells (implementation: `SlotCells = 6`; 4 was too tight for the label and
  arrow channels, see the note below). Block footprint 2 by 2 cells centered (margin 2 on each side);
  adjacent slots share a channel of four cells.
- Block height 28 px, uniform for all resources (the icon tells the kind). Three visible faces: top
  (status tint), left and right (darker shades of the same status color).
- Slab thickness 8 px per nesting level; a nested slab stands on its parent. A resource block stands on
  the top of the slab of its container.
- Container floor: 1 cell of padding all around its content (`FloorPad = 1`; the slot margin already
  provides the channel), plus a header band of one cell row along the front-left edge for its label.
- Block label: below the front corner of the block, upright, 12 px, centered, at most two lines of 15
  characters (about 108 px). The full name stays in the tooltip.
- Container label: lies on the floor in the header band, skewed along the front-left edge (text
  baseline follows the edge direction, same projection as the floor). Capacity is 4 characters per cell
  of edge length, minus one.

**Implementation note**: the arithmetic below was done for a 4 by 4 slot. With it, the router found no
lane that clears every label for the busiest plans (arrows fell back to straight lines). A 6 by 6 slot
gives every label and every arrow lane room, the fallback count is 0 on the whole corpus (300
resources included), and the image grows by a bounded factor. The geometry and routing tests are the
proof, as this paragraph announced.

**Rationale**: the 4 by 4 slot with a 28 px block leaves each neighbor's label uncovered by
construction: a block spans 64 px of height above its footprint plus 28 px, and the nearest slot in
front is 64 px lower. A label of at most 108 px (15 characters at about 7.2 px) is narrower than the 112 px
footprint diamond, so it cannot reach the block of the slot in front, and it stays inside the 224 px
between slot centers on the same screen row. A 16 character label (115 px) would overlap that block by
about 2 px, which is why the limit is 15. The geometry tests (SC-002) prove it on every fixture, so the numbers can be tuned in
implementation without changing the plan. Labels upright keep them readable (user constraint); only the
container label is skewed, as in Cloudcraft, which is acceptable because it is short and set in its own
band.

**Alternatives**: taller blocks per kind (looks richer, hides neighbors, breaks readability rule 1);
upright container labels (a diamond has no room for horizontal text near its back corner, so labels
would spill off the slab); a 3 by 3 slot (labels would overlap neighbor blocks).

## R-006: Floor placement algorithm

**Decision**: `LayoutIso` reuses the order of the architecture `Scene` (it does not regroup). Inside a
container: direct resources first, ordered by `(Layer, address)`, in rows of `ceil(sqrt(n))` slots
capped at 5 columns and centred across the floor, so a lone resource above wide child floors does not
sit in a corner; then child containers in rows of at most 3, as in `arch_layout.go`. Top level
containers (networks, standalone subnets, groups) are placed in rows of at most 2 along the floor,
rows stacked along the depth axis, with a 2 cell gap. All sizes are integers in cells; ties are broken
alphabetically.

**Rationale**: a roughly square floor gives a balanced diamond. Ordering by layer puts dependents next
to their dependencies, which lowers crossings without a separate optimization. Mirroring the flat
architecture layout keeps reading order identical between flat and isometric views.

**Alternatives**: force-directed or crossing-minimization layout (non-deterministic or costly, and the
spec asks for as few crossings as the layout allows, not zero); a single column (very tall images).

## R-007: Depth order and occlusion

**Decision**: painter's order. Floors by nesting level (parent before child), then slots sorted by
`gx + gy` of the footprint front corner, ties by `gx` then address. Within a block, faces are drawn
left, right, top, then icon. Arrows lie on the floor and blocks stand on slots only, never on channels,
so an arrow cannot be hidden by a block. Implementation deviation: arrows are drawn after the blocks,
not before. A block hides, on screen, every point within its height (28 px) above its footprint, and
that covers arrow heads and stems that stand beside a footprint; drawing the arrows last keeps every
head visible, and the router already keeps arrows out of footprints and labels, so nothing meaningful
is covered.

**Rationale**: footprints never overlap, so this sort is exact (no cyclic overlap exists for
axis-aligned non-overlapping rectangles). Blocks stand on slots only, never on channels, so an arrow
cannot be hidden by a block.

**Alternatives**: z-buffer or SVG filters (cost and file size, not needed).

## R-008: Icons on blocks

**Decision**: the icon lies flat on the top face of the block, with an affine transform that maps the
icon square onto the top face diamond (`matrix` with the projection axes), using the same `<symbol>`
and `<use>` as the flat views (defined once, FR-015). The icon chain, `--icons-dir` precedence and the
sanitizer are unchanged: `iconSet.resolve` is reused as is. A no-op resource keeps its muted opacity.

**Rationale**: this is how Cloudcraft draws icons on blocks, it needs no new asset, and it satisfies
the licence constraint (Q1 of the spec). The top face is 112 by 64 px, large enough for a recognizable
glyph.

**Alternatives**: upright billboard icons (easier to read, but they look like stickers and need
separate depth handling); Cloudcraft artwork (licence unknown, rejected by the spec).

## R-009: Arrow routing

**Decision**: orthogonal arrows on the cell lattice, computed per edge with A* (cost: length plus a
penalty per bend and a larger penalty per crossing of an already routed arrow). Obstacles: block
footprints, label rectangles (tested in screen space, with a 4 px pad) and header bands. Ties are
broken by `(cost, y, x, direction)`, edges are routed in `(from, to)` order, so output is
deterministic. Arrows are drawn at the elevation of the highest slab, so a path that crosses from one
container to another does not need vertical steps; at each end a short vertical stem (at most 8 px per
level of difference) joins the arrow to the foot of the block or to the header band, so that an arrow
never looks detached from the resource it touches. Parallel arrows in one channel use lanes: spacing is
`max(3 * thickness, 6)` px, at most 5 lanes, the next share lane 0. An arrow ends at the edge of the
footprint of the dependency, with a head sized from the thickness. An arrow towards a resource that is a
slab (network, subnet) ends at the middle of the slab header band.

**Rationale**: the channels of R-005 connect every slot, so a path always exists. Penalizing crossings
and bends keeps the drawing calm. Treating label rectangles as obstacles is what guarantees "no arrow
across a label" (FR-008). Search size is a few thousand lattice points, enough for 300 resources inside
the time budget.

**Alternatives**: the flat view's Bezier curves (they cross blocks in perspective); straight diagonals
(break the isometric axes, FR-007); a routing library (new dependency, constitution).

**Fallback**: if no path is found (should not happen), the edge is drawn as a straight polyline and
counted; a test requires zero fallbacks on the corpus.

## R-010: Size options and fitting

**Decision**: the natural size is the bounding box of the drawing plus a margin and the legend,
at scale 1; `width` and `height` of the root element and `viewBox` follow. With one side given, the
other is derived from the proportions. With both given, the `viewBox` is widened or heightened to the
requested aspect, with the drawing centered and `preserveAspectRatio="xMidYMid meet"`, never stretched.
Effective text size is `12 * scale`.

**Rationale**: SVG scales by itself, so the size option is only the root `width`, `height` and `viewBox`,
which is exactly what a consumer needs (document, slide, wiki). No raster output (spec assumption).

**Alternatives**: raster output (needs a rasterizer, offline and dependency constraints); distorting to
fill (violates readability).

## R-011: Readability thresholds and warnings

**Decision**: the minimum readable text size is 10 px effective (base 12 px, so scale 0.83). The
comfortable size is 6000 px on the longest side (measured in the scale test: the reference plans of
about 50 resources already exceed 4000 px with the 6 by 6 slot; constants are named and documented). Warnings, always on standard error (not
only in verbose mode), one line each:
`isometric image: text is smaller than 10 px at the requested size (scale 0.45); use a larger --width or filter resources with --type or --action`, and
`isometric image: 7000 px wide, above the comfortable 6000 px; use --type, --action or --style flat to reduce it`.
The formatter itself never writes to standard error: `SVGOptions` gets an `OnWarn func(string)`, like
`OnSkip`.

**Rationale**: FR-012 and FR-016a. Warnings are facts the user can act on and do not change the exit
status.

**Alternatives**: failing on a too small size (the spec says the image is still produced); silently
clamping the size (hides what the user asked for).

## R-012: Themes, background and contrast

**Decision**: three backgrounds: `light` (white), `dark` (near black), `transparent` (no background
rectangle). Two palettes, light and dark, each with: floor, slab levels, grid line, block faces per
status (top, left, right), text, arrow. `transparent` uses the light palette and gives every text a 3 px
halo of the opposite color (`paint-order: stroke`) so it stays readable on a light or dark page. Status
cues are unchanged in meaning (color, symbol, dash, muted); a no-op block uses the 0.6 opacity of the flat
views. Text against its backing keeps a contrast ratio of at least 4.5:1 in both palettes, verified by a
test that computes it.

**Rationale**: status colors keep their meaning (spec assumption); color is never the only cue (symbol,
border style). The halo avoids asking the user for a text color.

**Alternatives**: a `theme` option separate from the background (two options for one concern);
`prefers-color-scheme` media query in the SVG (not applied in documents, comments and image viewers).

## R-013: Grid

**Decision**: the floor grid is one `<pattern>` of a diamond tile with a thin line, filled in a polygon
that covers the bounding diamond of the floor plus one cell. Off means the pattern and the polygon are
not written at all. Slabs are drawn above the grid, so it only shows around them.

**Rationale**: a pattern keeps the file small for large floors (SC-007) and costs one element to toggle
(User Story 3: nothing else changes).

**Alternatives**: one line per cell row and column (file size grows with the floor).

## R-014: Tests that prove readability

**Decision**: readability is tested on the output, not on the layout code. A test parses the SVG
produced for each example plan and each generated plan, extracts the bounding box of each block, label,
icon and slab label from `class` and `data-*` attributes (see the SVG contract), and asserts: zero
pairwise overlap between labels and blocks of other resources, every label at or above the minimum text
size, and every arrow polyline free of label rectangles. The same helper counts arrow crossings and logs
them, so a regression is visible, without a hard bound beyond zero for labels.

**Rationale**: SC-001 and SC-002 are about the image, so the check reads the image. Putting `data-*`
bounding boxes in the SVG makes the test simple, and they are harmless to consumers.

**Alternatives**: assert only on the layout structures (would not catch projection or text bugs).

## R-012: Arrow head cap and transparent grid (added after review of the rendered images)

**Decision**: the arrow head scales with the stroke width (`markerUnits="strokeWidth"`) but is capped at
12 px: the marker size is `min(4, 12 / width)` stroke widths, so widths 1 to 3 keep the default head and
widths 4 to 6 get a head of 12, 10 and 12 px. On a transparent background the grid is a mid grey
(`#8b949e`) instead of the light grey of the light palette.

**Rationale**: at width 5 the uncapped head measured 20 px and dominated the blocks; the light grid
glared on a dark page. Both changes stay inside their own option (arrow width, background), as FR-010
and SC-004 require.

**Revision (visual polish)**: the head of a thin arrow was too small to read on a full-size diagram (8 px at
the default width). The marker size is now `min(6, 16 / width)` stroke widths: widths 1 and 2 get a head of 6
and 12 px, width 3 gets 15 px, widths 4 to 6 get 16, 15 and 12 px. Cap: 16 px (`maxHeadPx`).
