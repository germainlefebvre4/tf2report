package report

import "github.com/germainlefebvre4/tf2report/pkg/diagram"

// faceColors are the three visible faces of a block.
type faceColors struct {
	top, left, right string
}

// isoTheme is a palette of the isometric style. Side faces are darker shades of
// the status color, stored as constants (no color math at run time). Status
// colors keep their meaning in every palette; color is never the only cue.
type isoTheme struct {
	page      string // background of the image; unused when the background is transparent
	slabFill  [3]string
	slabLeft  [3]string
	slabRight [3]string
	slabEdge  string
	grid      string
	text      string
	muted     string
	arrow     string
	badgeFill string
	faces     [5]faceColors // by diagram.Status
	stroke    [5]string     // status stroke and symbol color, by diagram.Status
	halo      string        // color of the halo around texts; empty for none

	// Depth cues. Each is decoration only: no meaning rides on them.
	shadow     string    // cast shadow of blocks and top-level slabs
	shadowOp   string    // opacity of the cast shadow
	headerFill [3]string // tint of the header band of a slab, by level
	bevel      string    // light line along the front rim of a block top face
	bevelOp    string    // opacity of the bevel
	casing     string    // under-stroke of arrows, so they read over slabs and grid
}

// themeLight is also used for the transparent background, with a halo.
var themeLight = isoTheme{
	page:      "#ffffff",
	slabFill:  [3]string{"#f6f8fa", "#eef1f4", "#e6eaee"},
	slabLeft:  [3]string{"#d0d7de", "#c8d0d8", "#c0c8d0"},
	slabRight: [3]string{"#b8c1ca", "#b0bac4", "#a8b2bc"},
	slabEdge:  colorContainer,
	grid:      "#d8dee4",
	text:      colorText,
	muted:     colorMuted,
	arrow:     colorEdge,
	badgeFill: "#ffffff",

	shadow:     "#1f2328",
	shadowOp:   "0.16",
	headerFill: [3]string{"#e4eaf1", "#dce3eb", "#d4dce6"},
	bevel:      "#ffffff",
	bevelOp:    "0.85",
	casing:     "#ffffff",
	faces: [5]faceColors{
		diagram.StatusCreate:  {"#dafbe1", "#94c6a1", "#61a073"},
		diagram.StatusUpdate:  {"#ffe8cc", "#daaa85", "#bf7e52"},
		diagram.StatusDelete:  {"#ffdcd7", "#df9499", "#c8606d"},
		diagram.StatusReplace: {"#eddcff", "#bea3e7", "#9c7ad6"},
		diagram.StatusNoop:    {"#eaeef2", "#bfc4ca", "#a0a7ae"},
	},
	stroke: [5]string{
		diagram.StatusCreate:  "#116329",
		diagram.StatusUpdate:  "#953800",
		diagram.StatusDelete:  "#a40e26",
		diagram.StatusReplace: "#6639ba",
		diagram.StatusNoop:    "#6e7781",
	},
}

var themeDark = isoTheme{
	page:      "#0d1117",
	slabFill:  [3]string{"#161b22", "#1f2630", "#29313d"},
	slabLeft:  [3]string{"#0f1319", "#161b23", "#1e242d"},
	slabRight: [3]string{"#0a0d12", "#10151b", "#171c24"},
	slabEdge:  "#3d4450",
	grid:      "#21262d",
	text:      "#e6edf3",
	muted:     "#8b949e",
	arrow:     "#8b949e",
	badgeFill: "#0d1117",

	shadow:     "#000000",
	shadowOp:   "0.45",
	headerFill: [3]string{"#222b37", "#2b3543", "#364252"},
	bevel:      "#ffffff",
	bevelOp:    "0.22",
	casing:     "#0d1117",
	faces: [5]faceColors{
		diagram.StatusCreate:  {"#0f3d1d", "#0b2e16", "#082210"},
		diagram.StatusUpdate:  {"#4a2a05", "#382004", "#291703"},
		diagram.StatusDelete:  {"#55111b", "#400d14", "#2f090f"},
		diagram.StatusReplace: {"#2e1a52", "#22143e", "#190e2d"},
		diagram.StatusNoop:    {"#21262d", "#191c22", "#121519"},
	},
	stroke: [5]string{
		diagram.StatusCreate:  "#56d364",
		diagram.StatusUpdate:  "#f0883e",
		diagram.StatusDelete:  "#ff7b72",
		diagram.StatusReplace: "#d2a8ff",
		diagram.StatusNoop:    "#8b949e",
	},
}

// themeFor returns the palette of a background. The transparent background uses the
// light palette and gives every text a halo of the opposite color, so that it stays
// readable on a light or a dark page.
func themeFor(b Background) isoTheme {
	switch b {
	case BackgroundDark:
		return themeDark
	case BackgroundTransparent:
		t := themeLight
		t.halo = "#ffffff"
		// A mid grey that shows on a light and on a dark page; the light grid glares on dark.
		t.grid = "#8b949e"
		return t
	default:
		return themeLight
	}
}

// slabLevel clamps a nesting level to the palette.
func slabLevel(level int) int { return min(level, 2) }
