package report

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	gridPatternRe = regexp.MustCompile(`(?s)<pattern id="iso-grid".*?</pattern>\n`)
	gridPolygonRe = regexp.MustCompile(`<polygon class="grid"[^\n]*\n`)
	labelRe       = regexp.MustCompile(`(?s)<text class="label".*?</text>`)
	backgroundRe  = regexp.MustCompile(`<rect class="background"[^\n]*\n`)
)

func isoDoc(t *testing.T, change func(*IsoOptions)) string {
	t.Helper()

	return renderIsoDoc(t, loadRealPlan(t, "diagram/arch-aws.json"), SVGOptions{Iso: isoWith(change)})
}

// section returns what lies between two markers of a document.
func section(doc, from, to string) string {
	i := strings.Index(doc, from)
	j := strings.Index(doc, to)
	if i < 0 || j < i {
		return ""
	}
	return doc[i:j]
}

// Each option changes its own aspect of the image and nothing else.
func TestSVGIso_OptionsAreIndependent(t *testing.T) {
	def := isoDoc(t, func(*IsoOptions) {})

	t.Run("grid", func(t *testing.T) {
		got := isoDoc(t, func(o *IsoOptions) { o.Grid = false })
		if strings.Contains(got, "iso-grid") || strings.Contains(got, `class="grid"`) {
			t.Error("no grid expected")
		}
		masked := gridPolygonRe.ReplaceAllString(gridPatternRe.ReplaceAllString(def, ""), "")
		if masked != got {
			t.Error("the grid option changes more than the grid")
		}
	})
	t.Run("labels", func(t *testing.T) {
		got := isoDoc(t, func(o *IsoOptions) { o.Labels = false })
		if strings.Contains(got, `class="label"`) {
			t.Error("no block label expected")
		}
		if !strings.Contains(got, `class="slab-label"`) {
			t.Error("slab labels stay")
		}
		if masked := labelRe.ReplaceAllString(def, ""); masked != got {
			t.Error("the labels option changes more than the block labels")
		}
		if !strings.Contains(got, "<title>aws_instance.web&#xA;") {
			t.Error("names stay in the tooltips")
		}
	})
	t.Run("arrow width", func(t *testing.T) {
		got := isoDoc(t, func(o *IsoOptions) { o.ArrowWidth = 5 })
		edges := parseEdges(t, got)
		if len(edges) == 0 {
			t.Fatal("no arrow")
		}
		if n := strings.Count(got, `stroke-width="5" stroke-linejoin="round" marker-end`); n != len(edges) {
			t.Errorf("%d arrows with width 5, want %d", n, len(edges))
		}
		if strings.Contains(got, `markerUnits="strokeWidth"`) == false {
			t.Error("the head must scale with the width")
		}
		if section(got, `<g class="slabs">`, `<g class="edges">`) != section(def, `<g class="slabs">`, `<g class="edges">`) {
			t.Error("the geometry of blocks and slabs must not change with the arrow width")
		}
	})
	t.Run("background light", func(t *testing.T) {
		got := isoDoc(t, func(o *IsoOptions) { o.Background = BackgroundLight })
		if got != def {
			t.Error("light is the default")
		}
		if !strings.Contains(got, `class="background"`) || !strings.Contains(got, `fill="#ffffff"/>`) {
			t.Error("a white background rectangle is expected")
		}
	})
	t.Run("background transparent", func(t *testing.T) {
		got := isoDoc(t, func(o *IsoOptions) { o.Background = BackgroundTransparent })
		halo := ` stroke="#ffffff" stroke-width="3" stroke-linejoin="round" paint-order="stroke"`
		if strings.Contains(got, `class="background"`) {
			t.Error("no background rectangle expected")
		}
		// The grid is mid grey, so that it shows on a light and on a dark page.
		same := strings.ReplaceAll(strings.ReplaceAll(got, halo, ""), `stroke="`+themeFor(BackgroundTransparent).grid+`"`, `stroke="`+themeLight.grid+`"`)
		if masked := backgroundRe.ReplaceAllString(def, ""); masked != same {
			t.Error("the transparent background changes more than the background, the halos and the grid color")
		}
	})
	t.Run("background dark", func(t *testing.T) {
		got := isoDoc(t, func(o *IsoOptions) { o.Background = BackgroundDark })
		if !strings.Contains(got, `class="background" width=`) || !strings.Contains(got, `fill="#0d1117"/>`) {
			t.Error("the dark rectangle is expected")
		}
		if !strings.Contains(got, themeDark.slabFill[0]) || strings.Contains(got, themeLight.slabFill[0]) {
			t.Error("the dark palette is expected")
		}
		if section(got, `<g class="slabs">`, `<g class="edges">`) == "" {
			t.Fatal("no slabs")
		}
	})
}

func rootSize(t *testing.T, doc string) (w, h, vbw, vbh int, preserve string) {
	t.Helper()

	attrs := assertWellFormed(t, doc)
	w, _ = strconv.Atoi(attrs["width"])
	h, _ = strconv.Atoi(attrs["height"])
	vb := strings.Fields(attrs["viewBox"])
	if len(vb) != 4 {
		t.Fatalf("viewBox = %q", attrs["viewBox"])
	}
	vbw, _ = strconv.Atoi(vb[2])
	vbh, _ = strconv.Atoi(vb[3])
	return w, h, vbw, vbh, attrs["preserveAspectRatio"]
}

func TestSVGIso_Size(t *testing.T) {
	def := isoDoc(t, func(*IsoOptions) {})
	nw, nh, nvw, nvh, _ := rootSize(t, def)
	if nw != nvw || nh != nvh {
		t.Fatalf("natural size %dx%d, viewBox %dx%d", nw, nh, nvw, nvh)
	}

	t.Run("width only derives the height", func(t *testing.T) {
		w, h, vw, vh, _ := rootSize(t, isoDoc(t, func(o *IsoOptions) { o.Width = 1600 }))
		if w != 1600 || vw != nvw || vh != nvh {
			t.Errorf("size %dx%d, viewBox %dx%d", w, h, vw, vh)
		}
		if want := (1600*nh + nw/2) / nw; h != want {
			t.Errorf("height %d, want %d from the proportions", h, want)
		}
	})
	t.Run("height only derives the width", func(t *testing.T) {
		w, h, vw, vh, _ := rootSize(t, isoDoc(t, func(o *IsoOptions) { o.Height = 900 }))
		if h != 900 || vw != nvw || vh != nvh {
			t.Errorf("size %dx%d, viewBox %dx%d", w, h, vw, vh)
		}
		if want := (900*nw + nh/2) / nh; w != want {
			t.Errorf("width %d, want %d from the proportions", w, want)
		}
	})
	t.Run("both fit and center without stretching", func(t *testing.T) {
		for _, size := range [][2]int{{1600, 900}, {900, 1600}, {320, 320}, {20000, 20000}, {100 + 220, 4000}, {4000, 320}} {
			w, h, vw, vh, preserve := rootSize(t, isoDoc(t, func(o *IsoOptions) { o.Width, o.Height = size[0], size[1] }))
			if w != size[0] || h != size[1] {
				t.Errorf("%v: size %dx%d", size, w, h)
			}
			if preserve != "xMidYMid meet" {
				t.Errorf("%v: preserveAspectRatio %q", size, preserve)
			}
			// The viewBox has the requested aspect (within one unit of rounding) and holds the drawing.
			if d := vw*size[1] - vh*size[0]; d < -size[0] || d > size[1]+size[0] {
				t.Errorf("%v: viewBox %dx%d is not the requested aspect", size, vw, vh)
			}
			if vw < nvw || vh < nvh {
				t.Errorf("%v: viewBox %dx%d is smaller than the drawing %dx%d", size, vw, vh, nvw, nvh)
			}
			if vw != nvw && vh != nvh {
				t.Errorf("%v: the drawing is neither full width nor full height", size)
			}
		}
	})
	t.Run("the drawing is not distorted", func(t *testing.T) {
		a := isoDoc(t, func(o *IsoOptions) { o.Width, o.Height = 1600, 900 })
		b := isoDoc(t, func(o *IsoOptions) { o.Width, o.Height = 900, 1600 })
		ba, bb := boxesOfClass(parseBoxes(t, a), "block "), boxesOfClass(parseBoxes(t, b), "block ")
		if len(ba) != len(bb) || len(ba) == 0 {
			t.Fatal("blocks differ")
		}
		for i := range ba {
			if ba[i].W != bb[i].W || ba[i].H != bb[i].H {
				t.Errorf("block %d changes size with the image size", i)
			}
		}
	})
}

// A requested size that pushes the text under the minimum produces the image and the warning.
func TestSVGIso_SizeWarning(t *testing.T) {
	var got []string
	opts := SVGOptions{
		Style: StyleIsometric, Iso: isoWith(func(o *IsoOptions) { o.Width = 500 }),
		OnWarn: func(m string) { got = append(got, m) },
	}
	doc := renderSVG(t, loadRealPlan(t, "diagram/arch-aws.json"), opts)
	assertWellFormed(t, doc)
	if len(got) != 1 || !strings.HasPrefix(got[0], "isometric image: text is smaller than 10 px at the requested size (scale 0.") {
		t.Errorf("warnings = %q", got)
	}
}
