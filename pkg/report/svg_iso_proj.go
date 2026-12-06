package report

import (
	"sort"
	"unicode/utf8"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

// Projection and geometry constants of the isometric style (research R-004,
// R-005). They are named and documented so that they can be tuned: tests assert
// readability properties, not these numbers.
const (
	// isoHalfW and isoHalfH are the half-width and half-height of one floor cell
	// on screen: a diamond of 56 by 32 pixels, a slope of 29.7 degrees, close to
	// the 30 degrees of a true isometric view while every coordinate stays an integer.
	isoHalfW = 28
	isoHalfH = 16
	// blockH is the height of every block, in pixels.
	blockH = 28
	// slabThickness is the thickness of a slab, in pixels. A nested slab stands on
	// its parent, so its elevation is its level times this value.
	slabThickness = 8
	// labelCharsPerLine and labelLines bound the label of a block.
	labelCharsPerLine = 15
	labelLines        = 2
	// baseFont is the font size of every text, in pixels.
	baseFont = 12
	// labelLineH is the distance between two label baselines.
	labelLineH = 14
	// labelPad is the clearance kept between an arrow and a label rectangle.
	labelPad = 4
	// quarter is the number of lattice steps per cell used for arrow lanes.
	quarter = 4
)

// point is a position in pixels.
type point struct{ X, Y int }

// rectPx is a rectangle in pixels.
type rectPx struct{ X, Y, W, H int }

func (r rectPx) right() int  { return r.X + r.W }
func (r rectPx) bottom() int { return r.Y + r.H }

// union returns the smallest rectangle that holds both.
func (r rectPx) union(o rectPx) rectPx {
	x, y := min(r.X, o.X), min(r.Y, o.Y)
	return rectPx{x, y, max(r.right(), o.right()) - x, max(r.bottom(), o.bottom()) - y}
}

// inflate grows the rectangle by pad on every side.
func (r rectPx) inflate(pad int) rectPx {
	return rectPx{r.X - pad, r.Y - pad, r.W + 2*pad, r.H + 2*pad}
}

// overlapsRect tells whether two rectangles share an area (touching is not overlap).
func overlapsRect(a, b rectPx) bool {
	return a.X < b.right() && b.X < a.right() && a.Y < b.bottom() && b.Y < a.bottom()
}

// project turns a floor point and an elevation into pixels:
// x = (gx - gy) * 28, y = (gx + gy) * 16 - z. Pure and integer.
func project(gx, gy, z int) point {
	return point{X: (gx - gy) * isoHalfW, Y: (gx+gy)*isoHalfH - z}
}

// projectQ is project for coordinates in quarter cells; both steps divide exactly.
func projectQ(qx, qy, z int) point {
	return point{X: (qx - qy) * (isoHalfW / quarter), Y: (qx+qy)*(isoHalfH/quarter) - z}
}

// slabTop and blockBase give the elevation of the top of a slab of a level and of
// the foot of a block standing on it.
func slabTop(level int) int { return (level + 1) * slabThickness }

// floorGeo is a floor with its elevation.
type floorGeo struct {
	floor *diagram.IsoFloor
	zBase int // underside of the slab
	zTop  int // upper face of the slab
}

// slotGeo is a block with everything the drawer and the router need.
type slotGeo struct {
	slot  diagram.IsoSlot
	zBase int       // elevation of the foot of the block
	back  point     // back corner of the footprint, at the foot
	front point     // front corner of the footprint, at the foot
	lines []string  // label lines, at most labelLines of labelCharsPerLine runes
	label rectPx    // text rectangle of the label
	box   rectPx    // bounding box of the block (three faces)
	pad   rectPx    // label rectangle with the arrow clearance
	foot  [8][2]int // boundary points of the footprint, where an arrow can start or end
}

// isoGeometry is the scene in pixels, before any translation.
type isoGeometry struct {
	iso      *diagram.IsoScene
	floors   []floorGeo
	slots    []slotGeo
	byNode   map[*diagram.Node]int // node to index in slots
	byBacker map[*diagram.Node]int // backing node to index in floors
	maxLevel int
	zArrow   int
}

func newIsoGeometry(iso *diagram.IsoScene) *isoGeometry {
	g := &isoGeometry{iso: iso, byNode: map[*diagram.Node]int{}, byBacker: map[*diagram.Node]int{}}
	for i := range iso.Floors {
		f := &iso.Floors[i]
		g.floors = append(g.floors, floorGeo{floor: f, zBase: f.Level * slabThickness, zTop: slabTop(f.Level)})
		g.maxLevel = max(g.maxLevel, f.Level)
		if f.Container.Backing != nil {
			g.byBacker[f.Container.Backing] = i
		}
	}
	g.zArrow = slabTop(g.maxLevel)
	for _, s := range iso.Slots {
		g.byNode[s.Node] = len(g.slots)
		g.slots = append(g.slots, newSlotGeo(s))
	}
	return g
}

func newSlotGeo(s diagram.IsoSlot) slotGeo {
	z := slabTop(s.Floor.Level)
	fp := s.Footprint()
	sg := slotGeo{slot: s, zBase: z}
	sg.back = project(fp.GX, fp.GY, z)
	sg.front = project(fp.GX+fp.GW, fp.GY+fp.GD, z)
	sg.box = rectPx{sg.back.X - isoHalfW*fp.GW, sg.back.Y - blockH, 2 * isoHalfW * fp.GW, 2*isoHalfH*fp.GW + blockH}

	sg.lines = wrapLabel(s.Node.Name)
	longest := 0
	for _, l := range sg.lines {
		longest = max(longest, utf8.RuneCountInString(l))
	}
	w := textWidth(longest)
	sg.label = rectPx{sg.front.X - w/2, sg.front.Y + 3, w, len(sg.lines)*labelLineH + 2}
	sg.pad = sg.label.inflate(labelPad)

	x0, y0, x1, y1 := fp.GX, fp.GY, fp.GX+fp.GW, fp.GY+fp.GD
	mx, my := (x0+x1)/2, (y0+y1)/2
	sg.foot = [8][2]int{{x0, y0}, {mx, y0}, {x1, y0}, {x1, my}, {x1, y1}, {mx, y1}, {x0, y1}, {x0, my}}
	return sg
}

// textWidth is the estimated width of n characters at the base font, in pixels
// (a monospace character is 0.6 em wide).
func textWidth(n int) int { return (n*baseFont*6 + 9) / 10 }

// wrapLabel cuts a name into at most labelLines lines of labelCharsPerLine runes.
// The first cut falls after a separator when there is one in range, otherwise at
// the limit; the last line ends with an ellipsis when it is cut. A rune is never split.
func wrapLabel(name string) []string {
	runes := []rune(name)
	if len(runes) <= labelCharsPerLine {
		return []string{name}
	}
	cut := labelCharsPerLine
	for i := labelCharsPerLine - 1; i >= labelCharsPerLine/2; i-- {
		if isSeparator(runes[i-1]) {
			cut = i
			break
		}
	}
	first, rest := string(runes[:cut]), runes[cut:]
	if len(rest) > labelCharsPerLine {
		rest = append(append([]rune(nil), rest[:labelCharsPerLine-1]...), '…')
	}
	return []string{first, string(rest)}
}

func isSeparator(r rune) bool {
	switch r {
	case '_', '-', '.', '[', ']', '/', ' ':
		return true
	}
	return false
}

// depthOrder returns the slots back to front: by the sum of the floor coordinates
// of the front corner of the footprint, then the first coordinate, then the address.
// Footprints never overlap, so this order is exact.
func (g *isoGeometry) depthOrder() []*slotGeo {
	out := make([]*slotGeo, len(g.slots))
	for i := range g.slots {
		out[i] = &g.slots[i]
	}
	key := func(s *slotGeo) (int, int) {
		fp := s.slot.Footprint()
		return fp.GX + fp.GW + fp.GY + fp.GD, fp.GX
	}
	sort.SliceStable(out, func(i, j int) bool {
		si, xi := key(out[i])
		sj, xj := key(out[j])
		if si != sj {
			return si < sj
		}
		if xi != xj {
			return xi < xj
		}
		return out[i].slot.Node.Address < out[j].slot.Node.Address
	})
	return out
}

// floorOrder returns the floors back to front, parents before children: by level,
// then by the position of the back corner.
func (g *isoGeometry) floorOrder() []*floorGeo {
	out := make([]*floorGeo, len(g.floors))
	for i := range g.floors {
		out[i] = &g.floors[i]
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].floor, out[j].floor
		if a.Level != b.Level {
			return a.Level < b.Level
		}
		if a.GX+a.GY != b.GX+b.GY {
			return a.GX+a.GY < b.GX+b.GY
		}
		return a.GX < b.GX
	})
	return out
}

// slabCorners returns the four corners of the upper face of a floor, back, right,
// front, left, in pixels.
func slabCorners(f *diagram.IsoFloor, z int) [4]point {
	return [4]point{
		project(f.GX, f.GY, z), project(f.GX+f.GW, f.GY, z),
		project(f.GX+f.GW, f.GY+f.GD, z), project(f.GX, f.GY+f.GD, z),
	}
}

// floorBounds is the bounding box of every slab, block, label and arrow.
func (g *isoGeometry) floorBounds(routes []isoRoute) rectPx {
	var out rectPx
	have := false
	add := func(r rectPx) {
		if !have {
			out, have = r, true
			return
		}
		out = out.union(r)
	}
	for _, f := range g.floors {
		c := slabCorners(f.floor, f.zTop)
		low := project(f.floor.GX, f.floor.GY+f.floor.GD, f.zBase)
		front := project(f.floor.GX+f.floor.GW, f.floor.GY+f.floor.GD, f.zBase)
		add(rectPx{c[3].X, c[0].Y, c[1].X - c[3].X, max(low.Y, front.Y) - c[0].Y})
		add(g.headerBox(f))
	}
	for _, s := range g.slots {
		add(s.box)
		add(s.label)
	}
	for _, r := range routes {
		for _, p := range r.pts {
			add(rectPx{p.X, p.Y, 0, 0})
		}
	}
	return out
}
