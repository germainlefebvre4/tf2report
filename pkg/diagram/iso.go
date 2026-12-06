package diagram

// Floor grid of the isometric style. Everything here is in floor cells: integer
// units along the two floor axes. The package knows nothing about pixels or about
// the projection; the renderer turns cells into pixels.
//
// A resource stands on a SlotCells by SlotCells square of the floor (a slot). Its
// block covers FootprintCells by FootprintCells cells, centered in the slot, so
// every block has the same margin on all sides. The margin is wide on purpose: it
// holds the label of the block (which hangs below its front corner and is wider
// than the block itself) and leaves lattice lines free of any label, so an
// arrow can always travel between two slots without crossing a label.
const (
	// SlotCells is the side of the slot of one resource.
	SlotCells = 6
	// FootprintCells is the side of the footprint of a block.
	FootprintCells = 2
	// FloorPad is the padding between the edge of a floor and its content.
	FloorPad = 1
	// HeaderRows is the depth of the header band along the front-left edge, which
	// holds the label of a floor.
	HeaderRows = 1
	// MaxSlotCols is how many resource slots sit side by side in a floor.
	MaxSlotCols = 5
	// MaxChildCols is how many child floors sit side by side in a floor.
	MaxChildCols = 3
	// MaxTopCols is how many top-level floors sit side by side.
	MaxTopCols = 2
	// FloorGap is the gap between sibling floors.
	FloorGap = 2
	// MinFloorWidth is the narrowest floor, so that a header label of 6 cells fits.
	MinFloorWidth = 6
)

// SlotMargin is the distance between the border of a slot and the footprint of its
// block.
const SlotMargin = (SlotCells - FootprintCells) / 2

// IsoRect is a rectangle of the floor, in cells. GX is the position along the
// first axis (towards the front-right), GY along the second (towards the
// front-left), GW and GD the extent along each.
type IsoRect struct {
	GX, GY, GW, GD int
}

// IsoFloor is a container drawn as a slab.
type IsoFloor struct {
	// Container is the network, subnet, group or placeholder drawn as this slab.
	Container *Container
	// GX, GY, GW, GD are the floor rectangle in cells, absolute.
	GX, GY, GW, GD int
	// Level is the nesting level: 0 for a top-level container, the level of the
	// parent plus 1 otherwise. A slab is as thick as its level is high.
	Level int
	// Header is the header band along the front-left edge, in cells.
	Header IsoRect
	// Parent is the floor this one stands on; nil for a top-level floor.
	Parent *IsoFloor
}

// Content returns the area of the floor that holds slots and child floors: the
// floor minus its padding and its header band.
func (f *IsoFloor) Content() IsoRect {
	return IsoRect{
		GX: f.GX + FloorPad,
		GY: f.GY + FloorPad,
		GW: f.GW - 2*FloorPad,
		GD: f.GD - 2*FloorPad - HeaderRows,
	}
}

// IsoSlot is the place of one resource.
type IsoSlot struct {
	// Node is the resource. It never backs a container.
	Node *Node
	// Floor is the floor the block stands on.
	Floor *IsoFloor
	// GX, GY is the origin of the slot, absolute. The slot is SlotCells by SlotCells.
	GX, GY int
}

// Footprint returns the cells covered by the block of the slot.
func (s IsoSlot) Footprint() IsoRect {
	return IsoRect{GX: s.GX + SlotMargin, GY: s.GY + SlotMargin, GW: FootprintCells, GD: FootprintCells}
}

// IsoScene is the placement of a Scene on a floor grid.
type IsoScene struct {
	// Floors lists every drawn container, parents before children, then in the
	// order of the Scene.
	Floors []IsoFloor
	// Slots lists every drawn resource that does not back a container, ordered by
	// layer, then by address.
	Slots []IsoSlot
	// Width and Depth are the bounding box of the whole floor, in cells.
	Width, Depth int
	// Empty mirrors Scene.Empty: nothing is drawn.
	Empty bool
}
