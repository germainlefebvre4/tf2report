package diagram

import "sort"

// isoBox is the size of a container and of its content, in cells, computed
// bottom-up before any position is known.
type isoBox struct {
	c        *Container
	nodes    []*Node
	cols     int // slot columns of the direct resources
	nodesD   int // depth of the block of direct resources
	kids     []*isoBox
	rows     [][]*isoBox // child boxes per row
	contentW int
	contentD int
	w, d     int
}

// LayoutIso places the architecture Scene on a floor grid and fills Scene.Iso.
// It keeps the order of the Scene (it does not regroup): inside a container the
// direct resources come first, ordered by layer then address, in rows of at most
// MaxSlotCols slots; then the child containers, in rows of at most MaxChildCols.
// Top-level containers sit in rows of at most MaxTopCols, stacked along the depth
// axis. Only integers are used; ties are broken alphabetically. The Detail of a
// node is never read.
func LayoutIso(s *Scene) {
	iso := &IsoScene{Empty: s.Empty}
	s.Iso = iso
	if s.Empty || len(s.Containers) == 0 {
		return
	}

	boxes := make([]*isoBox, len(s.Containers))
	total := 0
	for i, c := range s.Containers {
		boxes[i] = sizeIso(c, s.Edges)
		total += countBoxes(boxes[i])
	}
	iso.Floors = make([]IsoFloor, 0, total) // never grows: slots hold pointers into it

	y := 0
	for start := 0; start < len(boxes); start += MaxTopCols {
		end := min(start+MaxTopCols, len(boxes))
		x, rowD := 0, 0
		for _, b := range boxes[start:end] {
			placeIso(iso, b, nil, x, y, 0)
			x += b.w + FloorGap
			rowD = max(rowD, b.d)
		}
		iso.Width = max(iso.Width, x-FloorGap)
		y += rowD + FloorGap
	}
	iso.Depth = y - FloorGap

	sort.SliceStable(iso.Slots, func(i, j int) bool {
		a, b := iso.Slots[i].Node, iso.Slots[j].Node
		if a.Layer != b.Layer {
			return a.Layer < b.Layer
		}
		return a.Address < b.Address
	})
}

func countBoxes(b *isoBox) int {
	n := 1
	for _, k := range b.kids {
		n += countBoxes(k)
	}
	return n
}

// sizeIso computes the size of a container: its resources first, then its child
// containers, with FloorPad on every side and the header band along the front.
func sizeIso(c *Container, edges []Edge) *isoBox {
	b := &isoBox{c: c, nodes: orderIsoNodes(c.Nodes, edges)}
	if n := len(b.nodes); n > 0 {
		b.cols = min(MaxSlotCols, ceilSqrt(n))
		rows := (n + b.cols - 1) / b.cols
		b.contentW = b.cols * SlotCells
		b.nodesD = rows * SlotCells
		b.contentD = b.nodesD
	}
	for _, ch := range c.Children {
		b.kids = append(b.kids, sizeIso(ch, edges))
	}
	if len(b.kids) > 0 {
		if b.contentD > 0 {
			b.contentD += FloorGap
		}
		perRow := balancedCols(len(b.kids), MaxChildCols)
		for start := 0; start < len(b.kids); start += perRow {
			row := b.kids[start:min(start+perRow, len(b.kids))]
			b.rows = append(b.rows, row)
			rowW, rowD := 0, 0
			for _, k := range row {
				rowW += k.w + FloorGap
				rowD = max(rowD, k.d)
			}
			b.contentW = max(b.contentW, rowW-FloorGap)
			b.contentD += rowD + FloorGap
		}
		b.contentD -= FloorGap
	}
	b.w = max(b.contentW+2*FloorPad, MinFloorWidth)
	b.d = b.contentD + 2*FloorPad + HeaderRows
	return b
}

// balancedCols is the number of columns for n items in rows of at most maxCols: the
// fewest rows that fit, then the narrowest rows for that count. Four child floors with
// at most three per row make two rows of two, not a row of three and a lone floor, which
// would leave most of the second row empty.
func balancedCols(n, maxCols int) int {
	rows := (n + maxCols - 1) / maxCols
	return (n + rows - 1) / rows
}

// orderIsoNodes orders the direct resources of a container by layer, then address.
// The layers come from the edges between the resources of the container, so a
// dependency sits before its dependents.
func orderIsoNodes(nodes []*Node, edges []Edge) []*Node {
	if len(nodes) == 0 {
		return nil
	}
	layerNodes(nodes, edges) // sets Node.Layer
	out := append([]*Node(nil), nodes...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Layer != out[j].Layer {
			return out[i].Layer < out[j].Layer
		}
		return out[i].Address < out[j].Address
	})
	return out
}

// placeIso gives absolute positions to a box and everything inside it.
func placeIso(iso *IsoScene, b *isoBox, parent *IsoFloor, gx, gy, level int) {
	iso.Floors = append(iso.Floors, IsoFloor{
		Container: b.c, GX: gx, GY: gy, GW: b.w, GD: b.d, Level: level, Parent: parent,
		Header: IsoRect{GX: gx, GY: gy + b.d - HeaderRows, GW: b.w, GD: HeaderRows},
	})
	floor := &iso.Floors[len(iso.Floors)-1]

	cx, cy := gx+FloorPad, gy+FloorPad
	// The resources are centred across the floor: a lone resource above wide child
	// floors would otherwise sit in a corner with an empty band beside it.
	nx := cx + (b.contentW-b.cols*SlotCells)/2
	for i, n := range b.nodes {
		iso.Slots = append(iso.Slots, IsoSlot{
			Node: n, Floor: floor,
			GX: nx + (i%b.cols)*SlotCells, GY: cy + (i/b.cols)*SlotCells,
		})
	}
	y := cy + b.nodesD
	if b.nodesD > 0 {
		y += FloorGap
	}
	for _, row := range b.rows {
		x, rowD := cx, 0
		for _, k := range row {
			placeIso(iso, k, floor, x, y, level+1)
			x += k.w + FloorGap
			rowD = max(rowD, k.d)
		}
		y += rowD + FloorGap
	}
}
