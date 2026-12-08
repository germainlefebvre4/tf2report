# Contract: structure and guarantees of the isometric SVG

Applies to `--style isometric`. The flat documents are unchanged (spec 002 to 004 contracts).

## Document

- Root `<svg>` with `xmlns`, `viewBox`, `width`, `height`, `role="img"`,
  `preserveAspectRatio="xMidYMid meet"`, the flat font stack, `<title>` and `<desc>` (counts per
  status, like the flat view).
- No `<script>`, no event handler, no external reference, no `foreignObject`. All text is escaped.
- `transparent`: no background `<rect>`; light palette with a mid-grey grid (`#8b949e`) that shows on a
  light and on a dark page; every text carries a halo.
- Order of drawing: background, legend, grid, slabs (parents first), blocks (back to front), arrows
  (last, so that no head or stem is hidden by the silhouette of a block).
- Same plan, same options: same bytes.

## Elements and classes

| Element | Class and data | Content |
|---------|----------------|---------|
| Legend | `legend` | One entry per status present, same table as the flat views. |
| Grid | `grid` | One `<pattern>` and one polygon; absent when `--grid=false`. |
| Slab | `slab <kind>` and `data-level` | Top face, left and right sides, `<title>` tooltip, label in its header band (the skewed label text carries `data-line`, the middle of its baseline as `x1,y1,x2,y2`, because its bounding box is a large diagonal). A resource-backed slab shows icon, name and status symbol, and the tooltip of the resource. A placeholder is dashed and muted. |
| Block | `block status-<status>` plus `context` for muted, `data-bbox` | Three faces, icon on the top face (`<use>` of a shared `<symbol>`), `<title>` tooltip, `role="img"`, `tabindex="0"`. |
| Block label | `label`, `data-bbox` | At most two lines of 15 characters; absent with `--labels=false`. |
| Arrow | `edge`, `data-from`, `data-to` | Polyline on the isometric axes with a `marker-end` head and a short vertical stem at each end that joins it to the block foot or the header band; stroke width is the option. The head grows with the stroke width but never exceeds 16 px (`maxHeadPx`), so a thick arrow keeps a proportionate head. |

Decoration, no meaning and ignored by the guarantees below: `shadow` polygons (contact shadow of a block,
cast shadow of a top-level slab), a `slab-header` tint on the header band of a slab, a `bevel` path on the
front rim of a block top face, and `edge-casing` polylines (`aria-hidden`, drawn before the arrows) that keep an
arrow readable over slabs and grid.

An arrow may cross the header band of a slab, but never comes within half a text height plus 4 px of the
middle line of the text of a slab label (`data-line`), stems included. The router keeps that clearance and a test
checks it on the output (`TestRoute_NeverCrossesASlabLabel`).

An arrow towards a slab ends on the back edge of its header band: the first at the middle, the next ones up to two
cells beside it, so that two arrow heads never sit on the same point (`TestRoute_EndsAtTheHeaderOfASlab`).

`data-bbox` is `x,y,w,h` in image pixels, written for tests and for tools; consumers can ignore it.

## Guarantees (each is tested on the output)

1. No block, block label, icon or slab label overlaps another one (zero overlaps).
2. No arrow crosses a block label or a slab label.
3. Effective text size is at least 10 px at the natural size; below it, a warning (CLI contract).
4. Proportions of the drawing are never distorted by a size option.
5. Each resource is drawn once, with the same status cues and the same tooltip content as the flat
   views (spec 003 rules, including sensitive values).
6. An icon used by several blocks is defined once.
7. Contrast of text on its background is at least 4.5:1 in the light and dark palettes.
8. The image is complete without scripts or tooltips: every resource name is visible unless
   `--labels=false`, and the legend explains the status cues.
