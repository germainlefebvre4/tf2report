package diagram

// maxChildrenPerRow is how many child containers (subnets) sit side by side
// before the next one starts a new row.
const maxChildrenPerRow = 3

// layoutArchitecture arranges the architecture view: top-level containers are
// stacked vertically from the origin; inside a container the direct nodes come
// first, then the child containers side by side, wrapping after
// maxChildrenPerRow. A backed container reserves a header strip that is the box
// of its backing node. Layout is deterministic and never reads a Detail.
func layoutArchitecture(s *Scene) {
	y := 0
	width := 0
	for i, c := range s.Containers {
		if i > 0 {
			y += RowGap
		}
		sizeArch(c, s.Edges)
		placeArch(c, 0, y)
		y += c.H
		if c.W > width {
			width = c.W
		}
	}
	s.Width, s.Height = width, y
	routeEdges(s)
}

// archHeaderH is the height of the header of a container: a backed container
// shows its resource like a node.
func archHeaderH(c *Container) int {
	if c.Backing != nil {
		return NodeH
	}
	return HeaderH
}

// sizeArch computes W and H of a container and the offsets of its direct nodes
// (relative to the container origin) and of its children (relX, relY).
func sizeArch(c *Container, edges []Edge) {
	hdr := archHeaderH(c)
	nodesW, nodesH := arrangeNodes(c, edges)
	for _, n := range c.Nodes {
		n.Y += hdr - HeaderH
	}
	contentW, contentH := nodesW, nodesH

	rowY := contentH
	if contentH > 0 {
		rowY += RowGap
	}
	rowX, rowH, rowW, inRow := 0, 0, 0, 0
	for _, ch := range c.Children {
		sizeArch(ch, edges)
		if inRow == maxChildrenPerRow {
			rowY += rowH + RowGap
			rowX, rowH, inRow = 0, 0, 0
		}
		ch.relX, ch.relY = ContainerPad+rowX, hdr+ContainerPad+rowY
		rowX += ch.W + ColGap
		inRow++
		if ch.H > rowH {
			rowH = ch.H
		}
		if w := rowX - ColGap; w > rowW {
			rowW = w
		}
	}
	if len(c.Children) > 0 {
		contentH = rowY + rowH
		if rowW > contentW {
			contentW = rowW
		}
	}

	c.W = max(contentW+2*ContainerPad, NodeW)
	c.H = hdr + ContainerPad
	if contentH > 0 {
		c.H += contentH + ContainerPad
	}
}

// placeArch turns relative offsets into absolute coordinates and sets the box of
// the backing node to the header strip.
func placeArch(c *Container, x, y int) {
	c.X, c.Y = x, y
	for _, n := range c.Nodes {
		n.X += x
		n.Y += y
	}
	if c.Backing != nil {
		c.Backing.X, c.Backing.Y, c.Backing.W, c.Backing.H = x, y, c.W, archHeaderH(c)
	}
	for _, ch := range c.Children {
		placeArch(ch, x+ch.relX, y+ch.relY)
	}
}
