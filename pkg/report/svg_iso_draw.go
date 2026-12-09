package report

import (
	"strings"
	"unicode/utf8"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

// Header label metrics, in the skewed text space of a slab: the x axis runs along the
// front-left edge, the y axis across the header band (one cell, 32 pixels).
const (
	headerTextX   = 10
	headerBaseY   = 21
	headerIconPad = 26 // icon and gap before the name
	headerIconY   = 6
	headerIconPx  = 20
	headerRight   = 8
	headerAscent  = 10
	// skewAngle is the angle of the front-left edge, rounded to whole degrees
	// (the true slope is atan(16/28), 29.7 degrees).
	skewAngle = 30
)

// Badge of the status symbol, on the top face of a block.
const (
	badgeDX = 44
	badgeDY = 4
	badgeR  = 10
	// iconInset and iconSpan place the icon on the top face, in a square of 8 units
	// that the matrix maps onto the two-cell diamond (7 pixels per unit on each axis).
	iconInset = 1
	iconSpan  = 5
)

// isoDrawer writes the elements of the image. Geometry is computed in local pixels;
// the offset moves it to its place in the document.
type isoDrawer struct {
	b      strings.Builder
	g      *isoGeometry
	scene  *diagram.Scene
	th     isoTheme
	opts   IsoOptions
	chain  map[*diagram.Node]string
	ox, oy int
}

// shift moves a point by a pixel offset.
func shift(p point, dx, dy int) point { return point{p.X + dx, p.Y + dy} }

func (d *isoDrawer) pt(p point) string { return itoa(p.X+d.ox) + "," + itoa(p.Y+d.oy) }

func (d *isoDrawer) bbox(r rectPx) string {
	return itoa(r.X+d.ox) + "," + itoa(r.Y+d.oy) + "," + itoa(r.W) + "," + itoa(r.H)
}

func (d *isoDrawer) poly(fill, stroke, extra string, pts ...point) string {
	parts := make([]string, len(pts))
	for i, p := range pts {
		parts[i] = d.pt(p)
	}
	out := `<polygon points="` + strings.Join(parts, " ") + `" fill="` + fill + `"`
	if stroke != "" {
		out += ` stroke="` + stroke + `"`
	}
	return out + extra + `/>`
}

// haloAttrs is the halo of a text on a transparent background.
func (d *isoDrawer) haloAttrs() string {
	if d.th.halo == "" {
		return ""
	}
	return ` stroke="` + d.th.halo + `" stroke-width="3" stroke-linejoin="round" paint-order="stroke"`
}

// headerLayout is the label of a slab, laid out in text space.
type headerLayout struct {
	name    string
	symbol  string
	icon    bool
	symbolX int   // text-space x of the status symbol, right after the name
	origin  point // screen position of the text-space origin
	right   int   // length of the band in text space
	box     rectPx
	// from and to are the ends of the middle of the text, in pixels. The label runs
	// along a diagonal, so its bounding box is far larger than the text: overlap
	// tests use this segment, thickened by half the text height.
	from, to point
}

func (g *isoGeometry) header(f floorGeo, hasIcon bool) headerLayout {
	c := f.floor.Container
	h := headerLayout{icon: hasIcon, right: f.floor.GW * isoHalfW}
	h.origin = project(f.floor.Header.GX, f.floor.Header.GY, f.zTop)
	name := c.Label
	switch {
	case c.Backing != nil:
		name = c.Backing.Name
		if !c.Backing.Context {
			h.symbol = statusStyles[c.Backing.Status].symbol
		}
	case c.Kind == diagram.KindGroup:
		name += " (" + itoa(len(c.Nodes)) + ")"
	}
	avail := h.right - headerTextX - headerRight
	if hasIcon {
		avail -= headerIconPad
	}
	if h.symbol != "" {
		avail -= textWidth(utf8.RuneCountInString(h.symbol)) + 6
	}
	h.name = truncate(name, max(avail*10/(baseFont*6), 1))

	x0 := headerTextX
	x1 := headerTextX + textWidth(utf8.RuneCountInString(h.name))
	if hasIcon {
		x1 += headerIconPad
	}
	if h.symbol != "" {
		h.symbolX = x1 + 8
		x1 = h.symbolX + textWidth(utf8.RuneCountInString(h.symbol))
	}
	slope := func(x int) int { return x * 4 / 7 }
	top := h.origin.Y + headerBaseY - headerAscent + slope(x0)
	bottom := h.origin.Y + headerBaseY + 3 + slope(x1) + 3
	h.box = rectPx{h.origin.X + x0, top, x1 - x0, bottom - top}
	mid := headerBaseY - headerAscent/2
	h.from = point{h.origin.X + x0, h.origin.Y + mid + slope(x0)}
	h.to = point{h.origin.X + x1, h.origin.Y + mid + slope(x1)}
	return h
}

// headerBox is the bounding box of the label of a floor.
func (g *isoGeometry) headerBox(f floorGeo) rectPx {
	return g.header(f, f.floor.Container.Backing != nil).box
}

func (d *isoDrawer) writeSlab(f *floorGeo) {
	fl := f.floor
	c := fl.Container
	lvl := slabLevel(fl.Level)
	top := slabCorners(fl, f.zTop)
	low := slabCorners(fl, f.zBase)

	class := "slab " + string(c.Kind)
	if c.Placeholder {
		class = "slab placeholder"
	}
	stroke, extra := d.th.slabEdge, ` stroke-width="1"`
	switch {
	case c.Placeholder:
		stroke, extra = d.th.muted, ` stroke-width="1" stroke-dasharray="5 3"`
	case c.Backing != nil:
		st := statusStyles[c.Backing.Status]
		stroke, extra = d.th.stroke[c.Backing.Status], ` stroke-width="`+itoa(st.strokeW)+`"`
		if st.dash != "" {
			extra += ` stroke-dasharray="` + st.dash + `"`
		}
	}
	box := rectPx{top[3].X, top[0].Y, top[1].X - top[3].X, max(low[3].Y, low[2].Y) - top[0].Y}
	d.b.WriteString(`<g class="` + class + `" data-level="` + itoa(fl.Level) + `" data-bbox="` + d.bbox(box) + `">`)
	d.b.WriteString("<title>" + esc(archTooltipText(c, d.scene.ShowValues)) + "</title>")
	if fl.Level == 0 {
		// Cast shadow of a top-level slab on the ground, towards the front-right.
		d.b.WriteString(d.poly(d.th.shadow, "", ` class="shadow" opacity="`+d.th.shadowOp+`"`,
			shift(low[3], 12, 8), shift(low[2], 12, 8), shift(low[1], 12, 8), shift(low[0], 12, 8)))
	}
	d.b.WriteString(d.poly(d.th.slabLeft[lvl], "", "", top[3], top[2], low[2], low[3]))
	d.b.WriteString(d.poly(d.th.slabRight[lvl], "", "", top[2], top[1], low[1], low[2]))
	d.b.WriteString(d.poly(d.th.slabFill[lvl], stroke, extra, top[0], top[1], top[2], top[3]))
	if !c.Placeholder {
		// Header band tint, then the outline again so that the band never eats the edge.
		hd := fl.Header
		d.b.WriteString(d.poly(d.th.headerFill[lvl], "", ` class="slab-header"`,
			project(hd.GX, hd.GY, f.zTop), project(hd.GX+hd.GW, hd.GY, f.zTop),
			project(hd.GX+hd.GW, hd.GY+hd.GD, f.zTop), project(hd.GX, hd.GY+hd.GD, f.zTop)))
		d.b.WriteString(d.poly("none", stroke, extra, top[0], top[1], top[2], top[3]))
	}
	d.writeHeader(f)
	d.b.WriteString("</g>\n")
}

// writeHeader writes the label of a slab, skewed along the front-left edge. A slab
// that is a resource shows its icon, its name and its status symbol.
func (d *isoDrawer) writeHeader(f *floorGeo) {
	c := f.floor.Container
	id, hasIcon := "", false
	if c.Backing != nil {
		id, hasIcon = d.chain[c.Backing]
	}
	h := d.g.header(*f, hasIcon)
	iconColor := d.th.text
	if c.Backing != nil {
		iconColor = d.th.stroke[c.Backing.Status]
	}
	d.b.WriteString(`<g class="slab-label" data-bbox="` + d.bbox(h.box) + `" data-line="` + d.pt(h.from) + `,` + d.pt(h.to) +
		`" transform="translate(` +
		itoa(h.origin.X+d.ox) + ` ` + itoa(h.origin.Y+d.oy) + `) skewY(` + itoa(skewAngle) + `)" color="` + iconColor + `">`)
	x := headerTextX
	if hasIcon {
		d.b.WriteString(`<use href="#icon-` + esc(id) + `" x="` + itoa(x) + `" y="` + itoa(headerIconY) + `" width="` +
			itoa(headerIconPx) + `" height="` + itoa(headerIconPx) + `"/>`)
		x += headerIconPad
	}
	d.b.WriteString(`<text x="` + itoa(x) + `" y="` + itoa(headerBaseY) + `" font-weight="bold" fill="` + d.th.text + `"` +
		d.haloAttrs() + `>` + esc(h.name) + `</text>`)
	if h.symbol != "" {
		d.b.WriteString(`<text x="` + itoa(h.symbolX) + `" y="` + itoa(headerBaseY) + `" font-weight="bold" fill="` +
			d.th.stroke[c.Backing.Status] + `"` + d.haloAttrs() + `>` + esc(h.symbol) + `</text>`)
	}
	d.b.WriteString("</g>")
}

func (d *isoDrawer) writeBlock(s *slotGeo) {
	n := s.slot.Node
	style := statusStyles[n.Status]
	faces := d.th.faces[n.Status]
	stroke := d.th.stroke[n.Status]

	class := "block status-" + n.Status.String()
	symbol := style.symbol
	if n.Context {
		class += " context"
		symbol = ""
	}
	extra := ` stroke-width="` + itoa(style.strokeW) + `" stroke-linejoin="round"`
	if style.dash != "" {
		extra += ` stroke-dasharray="` + style.dash + `"`
	}

	bx, by := s.back.X, s.back.Y
	w, h := isoHalfW*s.slot.Footprint().GW, isoHalfH*s.slot.Footprint().GW
	ground := [4]point{{bx, by}, {bx + w, by + h}, {bx, by + 2*h}, {bx - w, by + h}} // back, right, front, left
	var up [4]point
	for i, p := range ground {
		up[i] = point{p.X, p.Y - blockH}
	}

	d.b.WriteString(`<g class="` + class + `" role="img" tabindex="0" color="` + stroke + `" data-bbox="` + d.bbox(s.box) + `">`)
	d.b.WriteString("<title>" + esc(nodeTooltip(n, d.scene.ShowValues)) + "</title>")
	// Contact shadow on the slab, towards the front-right (light from the top-left).
	d.b.WriteString(d.poly(d.th.shadow, "", ` class="shadow" opacity="`+d.th.shadowOp+`"`,
		shift(ground[0], 10, 5), shift(ground[1], 12, 6), shift(ground[2], 10, 7), shift(ground[3], 6, 6)))
	d.b.WriteString(`<g class="faces"`)
	if style.opacity != "" {
		d.b.WriteString(` opacity="` + style.opacity + `"`)
	}
	d.b.WriteString(">")
	d.b.WriteString(d.poly(faces.left, stroke, extra, up[3], up[2], ground[2], ground[3]))
	d.b.WriteString(d.poly(faces.right, stroke, extra, up[2], up[1], ground[1], ground[2]))
	d.b.WriteString(d.poly(faces.top, stroke, extra, up[0], up[1], up[2], up[3]))
	// Bevel: a light line just inside the front rim of the top face.
	d.b.WriteString(`<path class="bevel" d="M` + d.pt(shift(up[3], 2, 0)) + `L` + d.pt(shift(up[2], 0, -2)) + `L` +
		d.pt(shift(up[1], -2, 0)) + `" fill="none" stroke="` + d.th.bevel + `" stroke-opacity="` + d.th.bevelOp +
		`" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/>`)
	if id, ok := d.chain[n]; ok {
		d.b.WriteString(`<use href="#icon-` + esc(id) + `" x="` + itoa(iconInset) + `" y="` + itoa(iconInset) + `" width="` +
			itoa(iconSpan) + `" height="` + itoa(iconSpan) + `" transform="matrix(7 4 -7 4 ` + itoa(up[0].X+d.ox) + ` ` +
			itoa(up[0].Y+d.oy) + `)"/>`)
	}
	d.b.WriteString("</g>")
	if symbol != "" {
		cx, cy := up[0].X+badgeDX, up[0].Y+badgeDY // top face right corner, inside
		d.b.WriteString(`<g class="badge"><circle cx="` + itoa(cx+d.ox) + `" cy="` + itoa(cy+d.oy) + `" r="` + itoa(badgeR) +
			`" fill="` + d.th.badgeFill + `" stroke="` + stroke + `" stroke-width="1"/><text x="` + itoa(cx+d.ox) + `" y="` +
			itoa(cy+d.oy+4) + `" text-anchor="middle" font-size="10" font-weight="bold" fill="` + stroke + `"` +
			d.haloAttrs() + `>` + esc(symbol) + `</text></g>`)
	}
	if d.opts.Labels {
		d.writeLabel(s)
	}
	d.b.WriteString("</g>\n")
}

// writeLabel writes the name of a block under its front corner, upright, centered,
// on at most two lines. The full name stays in the tooltip.
func (d *isoDrawer) writeLabel(s *slotGeo) {
	d.b.WriteString(`<text class="label" data-bbox="` + d.bbox(s.label) + `" text-anchor="middle" font-weight="bold" fill="` +
		d.th.text + `"` + d.haloAttrs() + `>`)
	for i, line := range s.lines {
		d.b.WriteString(`<tspan x="` + itoa(s.front.X+d.ox) + `" y="` + itoa(s.front.Y+d.oy+labelLineH*(i+1)-2) + `">` + esc(line) + `</tspan>`)
	}
	d.b.WriteString("</text>")
}

// writeEdges writes the arrows: polylines on the isometric axes with a head at the
// dependency, and a vertical stem at each end that joins the arrow to the foot of
// the block or to the header band.
func (d *isoDrawer) writeEdges(routes []isoRoute) {
	d.b.WriteString(`<g class="edges">` + "\n")
	pts := func(r isoRoute) string {
		parts := make([]string, len(r.pts))
		for i, p := range r.pts {
			parts[i] = d.pt(p)
		}
		return strings.Join(parts, " ")
	}
	points := make([]string, len(routes))
	for i, r := range routes {
		points[i] = pts(r)
	}
	// Casings first: a wide under-stroke in the page color keeps every arrow readable
	// where it crosses a slab edge, the grid or another arrow.
	for _, p := range points {
		d.b.WriteString(`<polyline class="edge-casing" aria-hidden="true" points="` + p + `" fill="none" stroke="` + d.th.casing +
			`" stroke-opacity="0.9" stroke-width="` + itoa(d.opts.ArrowWidth+4) + `" stroke-linejoin="round" stroke-linecap="round"/>` + "\n")
	}
	for i, r := range routes {
		d.b.WriteString(`<polyline class="edge" data-from="` + esc(r.from.Address) + `" data-to="` + esc(r.to.Address) +
			`" points="` + points[i] + `" fill="none" stroke="` + d.th.arrow + `" stroke-width="` +
			itoa(d.opts.ArrowWidth) + `" stroke-linejoin="round" marker-end="url(#arrow)" stroke-linecap="round"/>` + "\n")
	}
	d.b.WriteString("</g>\n")
}
