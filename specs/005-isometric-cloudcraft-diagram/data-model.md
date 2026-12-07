# Data Model: Isometric Cloudcraft-style Diagram

No new input data: the model is derived from the architecture `Scene` (spec 004). Types below are
the new ones; `Scene`, `Container`, `Node` and `Edge` are unchanged.

## pkg/diagram (render-independent, integer cells)

### IsoScene

Filled by `LayoutIso(s *Scene)`, stored in `Scene.Iso` (nil for the flat layouts). Written once.

| Field | Meaning |
|-------|---------|
| `Floors []IsoFloor` | Every drawn container, parents before children, then alphabetical. |
| `Slots []IsoSlot` | Every drawn resource that is not backing a container, in deterministic order. |
| `Width`, `Depth int` | Bounding box of the whole floor, in cells. |
| `Empty bool` | Mirrors `Scene.Empty`. |

### IsoFloor

| Field | Meaning |
|-------|---------|
| `Container *Container` | The container drawn as a slab (network, subnet, group, placeholder). |
| `GX, GY, GW, GD int` | Floor rectangle in cells, absolute. |
| `Level int` | Nesting level: 0 for top-level, parent level plus 1. Elevation is `Level * slab thickness`. |
| `Header` | The header band rectangle in cells, along the front-left edge (one cell deep). |

Rules: a child floor lies inside its parent's content area (padding included); sibling floors do not
overlap; `GW` and `GD` are at least the minimum floor size so a header label fits.

### IsoSlot

| Field | Meaning |
|-------|---------|
| `Node *Node` | The resource. |
| `Floor *IsoFloor` | The floor it stands on. |
| `GX, GY int` | Slot origin in cells, absolute. The slot is `SlotCells` by `SlotCells`. |

Constants (exported, documented): `SlotCells = 6`, `FootprintCells = 2`, `FloorPad = 1`,
`HeaderRows = 1`, `MaxSlotCols = 5`, `MaxChildCols = 3`, `MaxTopCols = 2`, `FloorGap = 2`,
`MinFloorWidth = 6`, `SlotMargin = (SlotCells - FootprintCells) / 2`.

Rules: no two slots overlap; every slot lies inside the content area of its floor; a resource appears
in exactly one slot (the "drawn exactly once" rule of spec 004 holds); the order is `(Layer, address)`.

## pkg/report (everything with pixels or text)

### IsoOptions

| Field | Type | Default | Accepted |
|-------|------|---------|----------|
| `Grid` | bool | true | true, false |
| `Labels` | bool | true | true, false |
| `ArrowWidth` | int | 2 | 1 to 6 |
| `Width` | int | 0 (computed) | 0, or 320 to 20000 |
| `Height` | int | 0 (computed) | 0, or 320 to 20000 |
| `Background` | `Background` | light | transparent, light, dark |

`SVGOptions` gains `Style Style` (`StyleFlat` zero value, `StyleIsometric`), `Iso IsoOptions` and
`OnWarn func(string)`.

### Projection (internal)

`project(gx, gy, z int) Point`, with the constants of R-004. Pure, integer.

### Theme (internal)

Palette per background: floor, slab fills by level, grid line, status faces (top, left, right) indexed by
`diagram.Status`, text, halo, arrow. Built from the flat `statusStyles` table so a status keeps its color
meaning.

### Route (internal)

Polyline of lattice points per edge, with the lane index per segment; consumed by the drawer.

## Config

`config.Config` gains `DiagramStyle string`, `DiagramGrid bool`, `DiagramLabels bool`,
`DiagramArrowWidth int`, `DiagramWidth int`, `DiagramHeight int`, `DiagramBackground string`,
`DiagramViewSet bool` (computed, no key).

## State and validation

No state machine. Validation order in `cmd`: style, view compatibility (R-003), options (R-002), then
the plan file is read. Warnings (R-011) come after the drawing is measured, before the document is
written, and never change the exit status.
