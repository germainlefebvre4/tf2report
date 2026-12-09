package report

import (
	"strings"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

// isoSize is the outcome of the size rules: the root attributes and the viewBox.
type isoSize struct {
	outW, outH int // width and height attributes
	vbW, vbH   int // viewBox
	natW, natH int // natural size at scale 1
	shiftX     int // offset of the drawing inside the viewBox, from the natural layout
	scale      int // pixels per viewBox unit, in permille
}

// fitSize applies the size rules (research R-010). Neither side given: the natural
// size. One side: the other follows from the proportions. Both: the viewBox is widened
// or heightened to the requested aspect and the drawing stays centered, never stretched.
func fitSize(natW, natH, reqW, reqH int) isoSize {
	s := isoSize{outW: natW, outH: natH, vbW: natW, vbH: natH, natW: natW, natH: natH, scale: 1000}
	switch {
	case reqW > 0 && reqH > 0:
		s.outW, s.outH = reqW, reqH
		if reqW*natH >= reqH*natW { // wider than the drawing
			s.vbW = (natH*reqW + reqH - 1) / reqH
		} else {
			s.vbH = (natW*reqH + reqW - 1) / reqW
		}
		s.shiftX = (s.vbW - natW) / 2
		s.scale = reqW * 1000 / s.vbW
	case reqW > 0:
		s.outW, s.outH = reqW, (reqW*natH+natW/2)/natW
		s.scale = reqW * 1000 / natW
	case reqH > 0:
		s.outW, s.outH = (reqH*natW+natH/2)/natH, reqH
		s.scale = reqH * 1000 / natH
	}
	return s
}

// renderIso turns a Scene laid out by diagram.LayoutIso into the isometric SVG
// document. The document order is: background, legend, grid, slabs (parents first),
// blocks (back to front), arrows. Arrows come last so that their heads and the stems
// that join them to the blocks are never hidden by a block.
func renderIso(s *diagram.Scene, icons *iconSet, opts IsoOptions, warn func(string)) string {
	d := &isoDrawer{scene: s, th: themeFor(opts.Background), opts: opts, chain: map[*diagram.Node]string{}}
	used := map[string]icon{}
	for _, n := range s.Nodes {
		if id, ic, ok := icons.resolve(n.Family); ok {
			used[id] = ic
			d.chain[n] = id
		}
	}

	var routes []isoRoute
	var bounds rectPx
	empty := s.Empty || s.Iso == nil || len(s.Iso.Floors) == 0
	if !empty {
		d.g = newIsoGeometry(s.Iso)
		routes, _ = routeIso(s, d.g, opts.ArrowWidth)
		bounds = d.g.floorBounds(routes)
	}

	legendW := len(s.Statuses)*legendEntryW + 2*docMargin
	if len(s.Statuses) > 1 {
		legendW += (len(s.Statuses) - 1) * legendGap
	}
	natW := max(bounds.W+2*docMargin, legendW, minDocWidth)
	natH := docMargin + legendHeight + docMargin + bounds.H + docMargin
	if empty {
		natH += 3 * docMargin
	}
	size := fitSize(natW, natH, opts.Width, opts.Height)
	d.ox = size.shiftX + (natW-bounds.W)/2 - bounds.X
	d.oy = docMargin + legendHeight + docMargin - bounds.Y
	if size.vbH > natH {
		d.oy += (size.vbH - natH) / 2
	}

	if warn != nil {
		for _, w := range readabilityWarnings(natW, natH, size.scale) {
			warn(w)
		}
	}

	d.writeRoot(size, used)
	d.writeLegend(size.shiftX + (size.natW-legendW)/2 + docMargin)
	switch {
	case empty:
		d.b.WriteString(`<text x="` + itoa(size.vbW/2) + `" y="` + itoa(size.vbH-2*docMargin) + `" text-anchor="middle" fill="` +
			d.th.text + `" font-size="14"` + d.haloAttrs() + `>No resources to display</text>` + "\n")
	default:
		if opts.Grid {
			d.writeGrid()
		}
		d.b.WriteString(`<g class="slabs">` + "\n")
		for _, f := range d.g.floorOrder() {
			d.writeSlab(f)
		}
		d.b.WriteString("</g>\n" + `<g class="blocks">` + "\n")
		for _, sl := range d.g.depthOrder() {
			d.writeBlock(sl)
		}
		d.b.WriteString("</g>\n")
		d.writeEdges(routes)
	}
	d.b.WriteString("</svg>\n")
	return d.b.String()
}

func (d *isoDrawer) writeRoot(size isoSize, used map[string]icon) {
	d.b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + itoa(size.vbW) + ` ` + itoa(size.vbH) +
		`" width="` + itoa(size.outW) + `" height="` + itoa(size.outH) + `" role="img" preserveAspectRatio="xMidYMid meet"` +
		` font-family="` + esc(fontFamily) + `" font-size="` + itoa(baseFont) + `">` + "\n")
	d.b.WriteString("<title>Terraform plan diagram</title>\n")
	d.b.WriteString("<desc>" + esc(d.describe()) + "</desc>\n")
	d.writeDefs(used)
	if d.opts.Background != BackgroundTransparent {
		d.b.WriteString(`<rect class="background" width="` + itoa(size.vbW) + `" height="` + itoa(size.vbH) +
			`" fill="` + d.th.page + `"/>` + "\n")
	}
}

// describe summarizes the plan with counts per status, like the flat views.
func (d *isoDrawer) describe() string {
	if d.scene.Empty {
		return "No resources to display"
	}
	counts := map[diagram.Status]int{}
	for _, n := range d.scene.Nodes {
		counts[n.Status]++
	}
	parts := make([]string, 0, len(d.scene.Statuses))
	for _, st := range d.scene.Statuses {
		parts = append(parts, statusStyles[st].label+" "+itoa(counts[st]))
	}
	return itoa(len(d.scene.Nodes)) + " resources: " + strings.Join(parts, ", ")
}

// maxHeadScale is the head size, in stroke widths, of a thin arrow.
const maxHeadScale = 6

// maxHeadPx is the largest arrow head, in pixels.
const maxHeadPx = 16

// headSize is the marker size in stroke widths: maxHeadScale for thin
// arrows, then smaller so that the head never exceeds maxHeadPx.
func headSize(arrowWidth int) int {
	if arrowWidth < 1 {
		arrowWidth = 1
	}
	return max(1, min(maxHeadScale, maxHeadPx/arrowWidth))
}

func (d *isoDrawer) writeDefs(used map[string]icon) {
	d.b.WriteString("<defs>\n")
	// markerUnits is strokeWidth: the head grows with the thickness of the arrow, but is
	// capped (headSize) so that a thick arrow does not get an oversized head.
	hs := itoa(headSize(d.opts.ArrowWidth))
	d.b.WriteString(`<marker id="arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="` + hs + `" markerHeight="` + hs + `"` +
		` markerUnits="strokeWidth" orient="auto">` +
		`<path d="M0 0L10 5L0 10z" fill="` + d.th.arrow + `"/></marker>` + "\n")
	if d.opts.Grid {
		d.b.WriteString(`<pattern id="iso-grid" x="0" y="` + itoa(isoHalfH) + `" width="` + itoa(2*isoHalfW) + `" height="` + itoa(2*isoHalfH) +
			`" patternUnits="userSpaceOnUse"><path d="M` + itoa(isoHalfW) + ` 0L` + itoa(2*isoHalfW) + ` ` + itoa(isoHalfH) + `L` +
			itoa(isoHalfW) + ` ` + itoa(2*isoHalfH) + `L0 ` + itoa(isoHalfH) + `z" fill="none" stroke="` + d.th.grid +
			`" stroke-width="1"/></pattern>` + "\n")
	}
	ids := make(map[string]bool, len(used))
	for id := range used {
		ids[id] = true
	}
	for _, id := range sortedKeys(ids) {
		ic := used[id]
		d.b.WriteString(`<symbol id="icon-` + esc(id) + `" viewBox="` + esc(ic.viewBox) + `">` + ic.inner + "</symbol>\n")
	}
	d.b.WriteString("</defs>\n")
}

// writeLegend draws one entry per status present, from the table of the flat views.
func (d *isoDrawer) writeLegend(x int) {
	d.b.WriteString(`<g class="legend">` + "\n")
	for _, st := range d.scene.Statuses {
		style := statusStyles[st]
		d.b.WriteString(`<g transform="translate(` + itoa(x) + ` ` + itoa(docMargin) + `)">`)
		d.b.WriteString(`<rect width="40" height="20" rx="5" fill="` + d.th.faces[st].top + `" stroke="` + d.th.stroke[st] +
			`" stroke-width="` + itoa(style.strokeW) + `"`)
		if style.dash != "" {
			d.b.WriteString(` stroke-dasharray="` + style.dash + `"`)
		}
		if style.opacity != "" {
			d.b.WriteString(` opacity="` + style.opacity + `"`)
		}
		d.b.WriteString("/>")
		if style.symbol != "" {
			d.b.WriteString(`<text x="20" y="14" text-anchor="middle" font-weight="bold" fill="` + d.th.stroke[st] + `"` + d.haloAttrs() + `>` +
				esc(style.symbol) + `</text>`)
		}
		d.b.WriteString(`<text x="48" y="14" fill="` + d.th.text + `"` + d.haloAttrs() + `>` + esc(style.label) + `</text></g>` + "\n")
		x += legendEntryW + legendGap
	}
	d.b.WriteString("</g>\n")
}

// writeGrid draws the floor grid: a diamond pattern over the bounding diamond of the
// floor plus one cell. One polygon, whatever the size of the floor.
func (d *isoDrawer) writeGrid() {
	w, dp := d.g.iso.Width, d.g.iso.Depth
	d.b.WriteString(`<polygon class="grid" points="` + d.pt(project(-1, -1, 0)) + " " + d.pt(project(w+1, -1, 0)) + " " +
		d.pt(project(w+1, dp+1, 0)) + " " + d.pt(project(-1, dp+1, 0)) + `" fill="url(#iso-grid)"/>` + "\n")
}
