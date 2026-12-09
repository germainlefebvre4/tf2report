package report

import (
	"container/heap"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

// Costs of the lattice search. A step costs routeStep; a bend and a visit of a
// point that another arrow already uses cost more, which keeps arrows short, calm
// and apart.
const (
	routeStep            = 10
	routeBend            = 8
	routeCrossing        = 12
	maxLanes             = 5
	noDirection          = 4
	unreachableMax int32 = 1 << 30
)

// isoRoute is the path of one arrow, in pixels.
type isoRoute struct {
	from, to *diagram.Node
	// pts is the polyline, from the foot of the dependent to the foot of the
	// dependency, with the vertical stems at both ends.
	pts []point
	// fallback tells that no path was found and the arrow is a straight line.
	fallback bool
}

type laneKey struct{ axis, fixed, k int }

type router struct {
	g      *isoGeometry
	w, d   int // lattice points along each axis
	lane   int // lane spacing in quarter cells
	blockP []bool
	blockH []bool // unit segment from a point along +gx
	blockV []bool // unit segment from a point along +gy
	occ    []int32
	lanes  map[laneKey]bool
	hdr    [][2]point   // middle line of the label of each floor, in pixels, by index in g.floors
	ended  map[int]bool // slab ports an arrow already starts or ends on

	best  []int32
	prev  []int32
	gen   []uint32
	epoch uint32

	fallbacks int
}

// routeIso routes every edge of the scene on the cell lattice, in (from, to)
// order, and returns the arrows and the number of straight-line fallbacks.
func routeIso(s *diagram.Scene, g *isoGeometry, arrowWidth int) ([]isoRoute, int) {
	r := newRouter(g, arrowWidth)
	var out []isoRoute
	for _, e := range s.Edges {
		if e.To == nil {
			continue
		}
		out = append(out, r.route(e.From, e.To))
	}
	return out, r.fallbacks
}

func newRouter(g *isoGeometry, arrowWidth int) *router {
	r := &router{g: g, w: g.iso.Width + 1, d: g.iso.Depth + 1, lanes: map[laneKey]bool{}, ended: map[int]bool{}}
	n := r.w * r.d
	r.blockP = make([]bool, n)
	r.blockH = make([]bool, n)
	r.blockV = make([]bool, n)
	r.occ = make([]int32, n)
	r.best = make([]int32, n*5)
	r.prev = make([]int32, n*5)
	r.gen = make([]uint32, n*5)
	// Lane spacing is max(3 * thickness, 6) pixels; one quarter cell is about 6.9
	// pixels apart on screen, so the spacing in quarters rounds up.
	spacing := max(3*arrowWidth, 6)
	r.lane = (spacing*10 + 68) / 69
	for _, f := range g.floors {
		h := g.header(f, f.floor.Container.Backing != nil)
		r.hdr = append(r.hdr, [2]point{h.from, h.to})
	}
	r.markObstacles()
	return r
}

func (r *router) idx(gx, gy int) int { return gx*r.d + gy }

func (r *router) inside(gx, gy int) bool { return gx >= 0 && gy >= 0 && gx < r.w && gy < r.d }

// markObstacles blocks the points of every footprint, the header bands, and the
// unit segments that touch a label rectangle (tested on screen at the elevation
// of the arrows, with the clearance of labelPad).
func (r *router) markObstacles() {
	// A header band is crossed freely, except where the text of its label is: a segment
	// that goes through the depth of the band is blocked only when it comes close to the
	// middle line of the text. Its two long edges stay free, so that a corridor runs along
	// each and a port in the middle of the band can always be reached.
	for i, f := range r.g.floors {
		h := f.floor.Header
		for gx := h.GX; gx <= h.GX+h.GW; gx++ {
			for gy := h.GY; gy < h.GY+h.GD; gy++ {
				if r.inside(gx, gy) && segsWithin(project(gx, gy, r.g.zArrow), project(gx, gy+1, r.g.zArrow), r.hdr[i][0], r.hdr[i][1], headerClear) {
					r.blockV[r.idx(gx, gy)] = true
				}
			}
		}
	}
	for i := range r.g.slots {
		s := &r.g.slots[i]
		fp := s.slot.Footprint()
		r.blockRect(fp.GX, fp.GY, fp.GX+fp.GW, fp.GY+fp.GD)

		cx, cy := fp.GX+fp.GW, fp.GY+fp.GD
		for gx := cx - 8; gx <= cx+8; gx++ {
			for gy := cy - 8; gy <= cy+8; gy++ {
				if !r.inside(gx, gy) {
					continue
				}
				a := project(gx, gy, r.g.zArrow)
				if r.inside(gx+1, gy) && segHitsRect(a, project(gx+1, gy, r.g.zArrow), s.pad) {
					r.blockH[r.idx(gx, gy)] = true
				}
				if r.inside(gx, gy+1) && segHitsRect(a, project(gx, gy+1, r.g.zArrow), s.pad) {
					r.blockV[r.idx(gx, gy)] = true
				}
			}
		}
	}
}

func (r *router) blockRect(x0, y0, x1, y1 int) {
	for gx := x0; gx <= x1; gx++ {
		for gy := y0; gy <= y1; gy++ {
			if r.inside(gx, gy) {
				r.blockP[r.idx(gx, gy)] = true
			}
		}
	}
}

// route finds the path of one arrow, or draws a straight line when there is none.
func (r *router) route(from, to *diagram.Node) isoRoute {
	out := isoRoute{from: from, to: to}
	starts, zFrom := r.ports(from)
	goals, zTo := r.ports(to)
	path := r.search(starts, goals)
	if path == nil {
		r.fallbacks++
		out.fallback = true
		out.pts = r.fallbackLine(from, to)
		return out
	}
	if _, ok := r.g.byBacker[from]; ok {
		r.ended[path[0]] = true
	}
	if _, ok := r.g.byBacker[to]; ok {
		r.ended[path[len(path)-1]] = true
	}
	verts := r.corners(path)
	out.pts = r.assemble(verts, zFrom, zTo)
	for _, p := range path {
		r.occ[p]++
	}
	return out
}

// ports lists the lattice points where an arrow can start or end on a node, and the
// elevation of its foot. A resource offers the boundary of its footprint, minus the
// points whose vertical stem would cross a label. A slab offers the middle of its
// header band.
func (r *router) ports(n *diagram.Node) ([][2]int, int) {
	if i, ok := r.g.byNode[n]; ok {
		s := &r.g.slots[i]
		var out [][2]int
		for _, p := range s.foot {
			if r.stemClear(p[0], p[1], s.zBase) {
				out = append(out, p)
			}
		}
		return out, s.zBase
	}
	if i, ok := r.g.byBacker[n]; ok {
		f := r.g.floors[i]
		return r.slabPorts(f), f.zTop
	}
	return nil, 0
}

// slabPortReach is how many cells either side of the middle of a header band an arrow
// may end, when the middle is taken.
const slabPortReach = 2

// slabPorts lists the points where an arrow can end on a slab: the middle of the back
// edge of its header band, or, when an arrow already ends there, the nearest free points
// beside it. Two arrows to the same slab then end side by side instead of one on top of
// the other, where their heads would merge. When every point is taken the middle is shared.
func (r *router) slabPorts(f floorGeo) [][2]int {
	fl := f.floor
	y, mid := fl.GY+fl.GD-diagram.HeaderRows, fl.GX+fl.GW/2
	if !r.ended[r.idx(mid, y)] {
		return [][2]int{{mid, y}}
	}
	var free [][2]int
	for k := 1; k <= slabPortReach; k++ {
		for _, x := range []int{mid - k, mid + k} {
			if x > fl.GX && x < fl.GX+fl.GW && !r.ended[r.idx(x, y)] {
				free = append(free, [2]int{x, y})
			}
		}
	}
	if len(free) == 0 {
		return [][2]int{{mid, y}}
	}
	return free
}

// stemClear tells whether the vertical stem at a point, from the foot at zBase up to
// the elevation of the arrows, is free of every label.
func (r *router) stemClear(gx, gy, zBase int) bool {
	a, b := project(gx, gy, zBase), project(gx, gy, r.g.zArrow)
	for i := range r.g.slots {
		if segHitsRect(a, b, r.g.slots[i].pad) {
			return false
		}
	}
	return true
}

type searchItem struct {
	f, g int32
	s    int32
}

type searchHeap struct {
	items []searchItem
	d     int
}

func (h *searchHeap) Len() int { return len(h.items) }
func (h *searchHeap) Less(i, j int) bool {
	a, b := h.items[i], h.items[j]
	if a.f != b.f {
		return a.f < b.f
	}
	// Ties: y, x, direction, so that the result never depends on insertion order.
	pa, pb := int(a.s)/5, int(b.s)/5
	if ya, yb := pa%h.d, pb%h.d; ya != yb {
		return ya < yb
	}
	if xa, xb := pa/h.d, pb/h.d; xa != xb {
		return xa < xb
	}
	return a.s < b.s
}
func (h *searchHeap) Swap(i, j int) { h.items[i], h.items[j] = h.items[j], h.items[i] }
func (h *searchHeap) Push(x any)    { h.items = append(h.items, x.(searchItem)) }
func (h *searchHeap) Pop() any {
	n := len(h.items)
	it := h.items[n-1]
	h.items = h.items[:n-1]
	return it
}

var (
	stepDX = [4]int{1, -1, 0, 0}
	stepDY = [4]int{0, 0, 1, -1}
)

// search runs A* from any start to any goal and returns the lattice points of the
// path, or nil. The path never enters an obstacle point except a goal.
func (r *router) search(starts, goals [][2]int) []int {
	if len(starts) == 0 || len(goals) == 0 {
		return nil
	}
	r.epoch++
	isGoal := make(map[int]bool, len(goals))
	for _, p := range goals {
		isGoal[r.idx(p[0], p[1])] = true
	}
	h := &searchHeap{d: r.d}
	for _, p := range starts {
		s := r.idx(p[0], p[1])*5 + noDirection
		if r.relax(s, 0, -1) {
			heap.Push(h, searchItem{f: heuristic(goals, p[0], p[1]), g: 0, s: int32(s)})
		}
	}
	for h.Len() > 0 {
		it := heap.Pop(h).(searchItem)
		s := int(it.s)
		if r.best[s] != it.g {
			continue
		}
		if p, dir := s/5, s%5; isGoal[p] && dir != noDirection {
			return r.trace(s)
		}
		r.expand(h, it, isGoal, goals)
	}
	return nil
}

// relax records a better cost for a state and tells whether it was better.
func (r *router) relax(s int, g int32, from int32) bool {
	if r.gen[s] == r.epoch && r.best[s] <= g {
		return false
	}
	r.gen[s], r.best[s], r.prev[s] = r.epoch, g, from
	return true
}

// heuristic is the Manhattan distance to the nearest goal, which never overestimates.
func heuristic(goals [][2]int, gx, gy int) int32 {
	best := unreachableMax
	for _, p := range goals {
		if d := int32(abs(gx-p[0])+abs(gy-p[1])) * routeStep; d < best {
			best = d
		}
	}
	return best
}

// expand pushes the neighbors of a state: a step along each axis, unless it hits an
// obstacle point (a goal excepted) or a blocked segment.
func (r *router) expand(h *searchHeap, it searchItem, isGoal map[int]bool, goals [][2]int) {
	s := int(it.s)
	p, dir := s/5, s%5
	gx, gy := p/r.d, p%r.d
	for nd := range 4 {
		nx, ny := gx+stepDX[nd], gy+stepDY[nd]
		if !r.inside(nx, ny) || r.segBlocked(p, nd) {
			continue
		}
		q := r.idx(nx, ny)
		if r.blockP[q] && !isGoal[q] { // a goal is always enterable
			continue
		}
		g := it.g + routeStep
		if dir != noDirection && dir != nd {
			g += routeBend
		}
		if r.occ[q] > 0 && !isGoal[q] {
			g += routeCrossing
		}
		if ns := q*5 + nd; r.relax(ns, g, int32(s)) {
			heap.Push(h, searchItem{f: g + heuristic(goals, nx, ny), g: g, s: int32(ns)})
		}
	}
}

// segBlocked tells whether the unit segment leaving point p in direction d touches a label.
func (r *router) segBlocked(p, d int) bool {
	switch d {
	case 0:
		return r.blockH[p]
	case 1:
		return p-r.d >= 0 && r.blockH[p-r.d]
	case 2:
		return r.blockV[p]
	default:
		return p-1 >= 0 && r.blockV[p-1]
	}
}

func (r *router) trace(s int) []int {
	var rev []int
	for ; s >= 0; s = int(r.prev[s]) {
		rev = append(rev, s/5)
	}
	out := make([]int, len(rev))
	for i, p := range rev {
		out[len(rev)-1-i] = p
	}
	return out
}

// corners keeps the first point, the last point and every point where the path turns.
func (r *router) corners(path []int) [][2]int {
	pt := func(p int) [2]int { return [2]int{p / r.d, p % r.d} }
	out := [][2]int{pt(path[0])}
	for i := 1; i < len(path)-1; i++ {
		a, b, c := pt(path[i-1]), pt(path[i]), pt(path[i+1])
		if b[0]-a[0] != c[0]-b[0] || b[1]-a[1] != c[1]-b[1] {
			out = append(out, b)
		}
	}
	return append(out, pt(path[len(path)-1]))
}

// run is a straight piece of a path: it varies along axis (0 is gx, 1 is gy) on a
// fixed line, between two lattice coordinates.
type run struct {
	axis, line, lo, hi int
}

func runsOf(verts [][2]int) []run {
	var out []run
	for i := 0; i+1 < len(verts); i++ {
		a, b := verts[i], verts[i+1]
		if a[1] == b[1] {
			out = append(out, run{0, a[1], min(a[0], b[0]), max(a[0], b[0])})
		} else {
			out = append(out, run{1, a[0], min(a[1], b[1]), max(a[1], b[1])})
		}
	}
	return out
}

// assemble turns the lattice corners into the polyline in pixels. Parallel arrows on
// one line take distinct lanes, shifted by quarter cells; the lanes are used only when
// the whole polyline stays clear of labels and footprints, otherwise every run keeps
// the lattice line, which is clear by construction.
func (r *router) assemble(verts [][2]int, zFrom, zTo int) []point {
	runs := runsOf(verts)
	offs := make([]int, len(runs))
	for i, rn := range runs {
		offs[i] = r.pickLane(rn, i == 0 || i == len(runs)-1)
	}
	q := laneVertices(verts, runs, offs)
	if !r.polyClear(q) {
		offs = make([]int, len(runs))
		q = laneVertices(verts, runs, offs)
	}
	for i, rn := range runs {
		for k := rn.lo; k < rn.hi; k++ {
			r.lanes[laneKey{rn.axis, quarter*rn.line + offs[i], k}] = true
		}
	}
	pts := make([]point, 0, len(q)+2)
	first, last := verts[0], verts[len(verts)-1]
	if zFrom != r.g.zArrow {
		pts = append(pts, project(first[0], first[1], zFrom))
	}
	for _, p := range q {
		pts = append(pts, projectQ(p[0], p[1], r.g.zArrow))
	}
	if zTo != r.g.zArrow {
		pts = append(pts, project(last[0], last[1], zTo))
	}
	return pts
}

// pickLane chooses the first lane, in the order 0, +1, -1, +2, -2, whose cells nobody
// uses and that stays clear of obstacles. The first and last runs touch a port and
// stay on the lattice line.
func (r *router) pickLane(rn run, atPort bool) int {
	if atPort {
		return 0
	}
	for i := range maxLanes {
		off := ((i + 1) / 2) * r.lane
		if i%2 == 0 {
			off = -off
		}
		if i == 0 {
			off = 0
		}
		if r.laneFree(rn, off) && (off == 0 || r.runClear(rn, off)) {
			return off
		}
	}
	return 0
}

func (r *router) laneFree(rn run, off int) bool {
	for k := rn.lo; k < rn.hi; k++ {
		if r.lanes[laneKey{rn.axis, quarter*rn.line + off, k}] {
			return false
		}
	}
	return true
}

func (r *router) runClear(rn run, off int) bool {
	a, b := runEnds(rn, off)
	return r.segClear(a, b)
}

func runEnds(rn run, off int) ([2]int, [2]int) {
	if rn.axis == 0 {
		return [2]int{quarter * rn.lo, quarter*rn.line + off}, [2]int{quarter * rn.hi, quarter*rn.line + off}
	}
	return [2]int{quarter*rn.line + off, quarter * rn.lo}, [2]int{quarter*rn.line + off, quarter * rn.hi}
}

// laneVertices computes the vertices in quarter cells. A vertex between two runs
// takes its x from the run along gy and its y from the run along gx, so corners stay
// exact; the first and last vertices get a short jog back to the port.
func laneVertices(verts [][2]int, runs []run, offs []int) [][2]int {
	n := len(verts)
	var out [][2]int
	add := func(p [2]int) {
		if len(out) == 0 || out[len(out)-1] != p {
			out = append(out, p)
		}
	}
	vertex := func(i int) [2]int {
		x, y := quarter*verts[i][0], quarter*verts[i][1]
		for _, ri := range []int{i - 1, i} {
			if ri < 0 || ri >= len(runs) {
				continue
			}
			if runs[ri].axis == 0 {
				y += offs[ri]
			} else {
				x += offs[ri]
			}
		}
		return [2]int{x, y}
	}
	add([2]int{quarter * verts[0][0], quarter * verts[0][1]})
	for i := range n {
		add(vertex(i))
	}
	add([2]int{quarter * verts[n-1][0], quarter * verts[n-1][1]})
	return out
}

// polyClear checks every segment of a polyline in quarter cells.
func (r *router) polyClear(q [][2]int) bool {
	for i := 0; i+1 < len(q); i++ {
		if !r.segClear(q[i], q[i+1]) {
			return false
		}
	}
	return true
}

// segClear tells whether an axis-aligned segment, in quarter cells, avoids the label
// rectangles (on screen), the inside of the footprints and the text of the slab labels.
func (r *router) segClear(a, b [2]int) bool {
	pa, pb := projectQ(a[0], a[1], r.g.zArrow), projectQ(b[0], b[1], r.g.zArrow)
	for i := range r.g.slots {
		s := &r.g.slots[i]
		if segHitsRect(pa, pb, s.pad) {
			return false
		}
		fp := s.slot.Footprint()
		if segInsideCells(a, b, fp.GX, fp.GY, fp.GX+fp.GW, fp.GY+fp.GD) {
			return false
		}
	}
	for _, line := range r.hdr {
		if segsWithin(pa, pb, line[0], line[1], headerClear) {
			return false
		}
	}
	return true
}

// segInsideCells tells whether an axis-aligned segment in quarter cells enters the
// open rectangle given in cells.
func segInsideCells(a, b [2]int, x0, y0, x1, y1 int) bool {
	lx, hx := min(a[0], b[0]), max(a[0], b[0])
	ly, hy := min(a[1], b[1]), max(a[1], b[1])
	return lx < quarter*x1 && hx > quarter*x0 && ly < quarter*y1 && hy > quarter*y0
}

// fallbackLine draws a straight line between the centers of two nodes at the
// elevation of the arrows. It happens only when the lattice has no path.
func (r *router) fallbackLine(from, to *diagram.Node) []point {
	return []point{r.center(from), r.center(to)}
}

func (r *router) center(n *diagram.Node) point {
	if i, ok := r.g.byNode[n]; ok {
		fp := r.g.slots[i].slot.Footprint()
		return project(fp.GX+fp.GW/2, fp.GY+fp.GD/2, r.g.zArrow)
	}
	if i, ok := r.g.byBacker[n]; ok {
		f := r.g.floors[i].floor
		return project(f.GX+f.GW/2, f.GY+f.GD-diagram.HeaderRows, r.g.zArrow)
	}
	return point{}
}

// segHitsRect tells whether the segment from a to b touches the rectangle (touching
// the border counts). Integer arithmetic only.
func segHitsRect(a, b point, rc rectPx) bool {
	if max(a.X, b.X) < rc.X || min(a.X, b.X) > rc.right() || max(a.Y, b.Y) < rc.Y || min(a.Y, b.Y) > rc.bottom() {
		return false
	}
	// The segment misses the rectangle when the four corners lie strictly on one
	// side of its line.
	side := func(p point) int {
		v := (b.X-a.X)*(p.Y-a.Y) - (b.Y-a.Y)*(p.X-a.X)
		switch {
		case v > 0:
			return 1
		case v < 0:
			return -1
		}
		return 0
	}
	s := side(point{rc.X, rc.Y}) + side(point{rc.right(), rc.Y}) + side(point{rc.X, rc.bottom()}) + side(point{rc.right(), rc.bottom()})
	return s != 4 && s != -4
}

// headerClear is the clearance kept between an arrow and the middle line of the text of a
// slab label: half a text height and the same pad as for the label of a block.
const headerClear = baseFont/2 + labelPad

// segsWithin tells whether two segments come within d pixels of each other.
func segsWithin(a, b, p, q point, d int) bool {
	if segsCross(a, b, p, q) {
		return true
	}
	lim := float64(d * d)
	return pointSegDist2(a, p, q) <= lim || pointSegDist2(b, p, q) <= lim ||
		pointSegDist2(p, a, b) <= lim || pointSegDist2(q, a, b) <= lim
}

// segsCross tells whether two segments share a point (touching counts).
func segsCross(a, b, p, q point) bool {
	orient := func(u, v, w point) int {
		x := (v.X-u.X)*(w.Y-u.Y) - (v.Y-u.Y)*(w.X-u.X)
		switch {
		case x > 0:
			return 1
		case x < 0:
			return -1
		}
		return 0
	}
	onSeg := func(u, v, w point) bool {
		return min(u.X, v.X) <= w.X && w.X <= max(u.X, v.X) && min(u.Y, v.Y) <= w.Y && w.Y <= max(u.Y, v.Y)
	}
	o1, o2, o3, o4 := orient(a, b, p), orient(a, b, q), orient(p, q, a), orient(p, q, b)
	if o1 != o2 && o3 != o4 {
		return true
	}
	return (o1 == 0 && onSeg(a, b, p)) || (o2 == 0 && onSeg(a, b, q)) ||
		(o3 == 0 && onSeg(p, q, a)) || (o4 == 0 && onSeg(p, q, b))
}

// pointSegDist2 is the square of the distance from a point to a segment.
func pointSegDist2(pt, a, b point) float64 {
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	px, py := float64(pt.X-a.X), float64(pt.Y-a.Y)
	l2 := dx*dx + dy*dy
	t := 0.0
	if l2 > 0 {
		t = max(0, min(1, (px*dx+py*dy)/l2))
	}
	ex, ey := px-t*dx, py-t*dy
	return ex*ex + ey*ey
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
