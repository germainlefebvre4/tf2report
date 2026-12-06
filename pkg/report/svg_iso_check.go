package report

import "strconv"

// Readability thresholds of the isometric style (research R-011).
const (
	// minTextPx is the smallest text size, in pixels, that the image may show.
	minTextPx = 10
	// comfortablePx is the length of the longest side above which the image is
	// hard to use. Measured on the generated plans: 50 resources give about 4600 pixels and
	// 200 resources about 6400, so the threshold sits between a plan that fits on a screen
	// with zoom and one that needs filtering.
	comfortablePx = 6000
)

// effectiveTextSize is the size of the text on screen, in pixels, at a scale given
// in permille (1000 is the natural size). Integer arithmetic: no float is ever
// written to the document.
func effectiveTextSize(scalePermille int) int {
	return baseFont * scalePermille / 1000
}

// formatScale writes a scale given in permille with two decimals, rounded.
func formatScale(scalePermille int) string {
	c := (scalePermille + 5) / 10
	frac := strconv.Itoa(c % 100)
	if len(frac) < 2 {
		frac = "0" + frac
	}
	return strconv.Itoa(c/100) + "." + frac
}

// readabilityWarnings returns the warnings for an image whose natural size is
// naturalW by naturalH pixels, drawn at a scale given in permille. The text warning
// comes first. An empty result means the image is fine.
func readabilityWarnings(naturalW, naturalH, scalePermille int) []string {
	var out []string
	if baseFont*scalePermille < minTextPx*1000 {
		out = append(out, "isometric image: text is smaller than "+itoa(minTextPx)+" px at the requested size (scale "+
			formatScale(scalePermille)+"); use a larger --width or filter resources with --type or --action")
	}
	if side := max(naturalW, naturalH); side > comfortablePx {
		dim := "wide"
		if naturalH > naturalW {
			dim = "tall"
		}
		out = append(out, "isometric image: "+itoa(side)+" px "+dim+", above the comfortable "+itoa(comfortablePx)+
			" px; use --type, --action or --style flat to reduce it")
	}
	return out
}
