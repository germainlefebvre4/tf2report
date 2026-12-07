package report

import (
	"fmt"
	"strings"
)

// Style selects how the svg format draws the scene.
type Style int

// Styles. StyleFlat, the zero value, is the original rendering.
const (
	StyleFlat Style = iota
	StyleIsometric
)

const (
	styleFlat      = "flat"
	styleIsometric = "isometric"
)

// Background selects the background and the palette of the isometric style.
type Background int

// Backgrounds. BackgroundLight, the zero value, is a white page.
const (
	BackgroundLight Background = iota
	BackgroundDark
	BackgroundTransparent
)

const (
	backgroundLight       = "light"
	backgroundDark        = "dark"
	backgroundTransparent = "transparent"
)

// Accepted ranges of the numeric options.
const (
	minArrowWidth = 1
	maxArrowWidth = 6
	minImageSide  = 320
	maxImageSide  = 20000
)

// IsoOptions are the render options of the isometric style. The zero value is not
// the default: use DefaultIsoOptions or NewIsoOptions.
type IsoOptions struct {
	// Grid shows the floor grid.
	Grid bool
	// Labels shows the resource labels; names stay in the tooltips.
	Labels bool
	// ArrowWidth is the arrow thickness in pixels, 1 to 6.
	ArrowWidth int
	// Width and Height are the size of the image in pixels; 0 means computed.
	Width, Height int
	// Background selects the background and the palette.
	Background Background
}

// DefaultIsoOptions returns the defaults: grid and labels on, arrow width 2, size
// computed from the content, light background.
func DefaultIsoOptions() IsoOptions {
	return IsoOptions{Grid: true, Labels: true, ArrowWidth: 2, Background: BackgroundLight}
}

// orDefault returns the defaults for the zero value (no valid option set has an
// arrow width of 0) and the options themselves otherwise.
func (o IsoOptions) orDefault() IsoOptions {
	if o.ArrowWidth == 0 {
		return DefaultIsoOptions()
	}
	return o
}

// ParseStyle turns a style name into a Style, ignoring case. The empty string is
// the flat style.
func ParseStyle(s string) (Style, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", styleFlat:
		return StyleFlat, nil
	case styleIsometric:
		return StyleIsometric, nil
	default:
		return StyleFlat, fmt.Errorf("invalid style: %s (supported: %s, %s)", s, styleFlat, styleIsometric)
	}
}

// ParseBackground turns a background name into a Background, ignoring case. The
// empty string is the light background.
func ParseBackground(s string) (Background, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", backgroundLight:
		return BackgroundLight, nil
	case backgroundDark:
		return BackgroundDark, nil
	case backgroundTransparent:
		return BackgroundTransparent, nil
	default:
		return BackgroundLight, fmt.Errorf("invalid --background: %s (accepted: %s, %s, %s)",
			s, backgroundTransparent, backgroundLight, backgroundDark)
	}
}

// NewIsoOptions validates the render options. Each error names the option, the
// bad value and the accepted values.
func NewIsoOptions(grid, labels bool, arrowWidth, width, height int, background string) (IsoOptions, error) {
	bg, err := ParseBackground(background)
	if err != nil {
		return IsoOptions{}, err
	}
	if arrowWidth < minArrowWidth || arrowWidth > maxArrowWidth {
		return IsoOptions{}, fmt.Errorf("invalid --arrow-width: %d (accepted: %d to %d)", arrowWidth, minArrowWidth, maxArrowWidth)
	}
	if !validSide(width) {
		return IsoOptions{}, fmt.Errorf("invalid --width: %d (accepted: 0, or %d to %d)", width, minImageSide, maxImageSide)
	}
	if !validSide(height) {
		return IsoOptions{}, fmt.Errorf("invalid --height: %d (accepted: 0, or %d to %d)", height, minImageSide, maxImageSide)
	}
	return IsoOptions{Grid: grid, Labels: labels, ArrowWidth: arrowWidth, Width: width, Height: height, Background: bg}, nil
}

func validSide(v int) bool {
	return v == 0 || (v >= minImageSide && v <= maxImageSide)
}
