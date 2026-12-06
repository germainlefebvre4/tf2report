package report

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

// contrast is the WCAG contrast ratio of two colors written as #rrggbb.
func contrast(t *testing.T, a, b string) float64 {
	t.Helper()

	lum := func(hex string) float64 {
		if len(hex) != 7 || hex[0] != '#' {
			t.Fatalf("bad color %q", hex)
		}
		var c [3]float64
		for i := range c {
			v, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
			if err != nil {
				t.Fatalf("bad color %q: %v", hex, err)
			}
			f := float64(v) / 255
			if f <= 0.03928 {
				c[i] = f / 12.92
			} else {
				c[i] = math.Pow((f+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
	}
	la, lb := lum(a), lum(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func TestContrastFunction(t *testing.T) {
	if got := contrast(t, "#000000", "#ffffff"); math.Abs(got-21) > 0.01 {
		t.Errorf("black on white = %.2f, want 21", got)
	}
	if got := contrast(t, "#777777", "#777777"); math.Abs(got-1) > 0.001 {
		t.Errorf("same color = %.2f, want 1", got)
	}
}

// Text is readable on every face and every slab of the light and dark palettes, and on the page.
func TestIsoTheme_Contrast(t *testing.T) {
	for name, th := range map[string]isoTheme{"light": themeLight, "dark": themeDark} {
		t.Run(name, func(t *testing.T) {
			var backs []string
			backs = append(backs, th.page, th.badgeFill)
			backs = append(backs, th.slabFill[:]...)
			for st := range th.faces {
				backs = append(backs, th.faces[st].top)
			}
			for _, back := range backs {
				if r := contrast(t, th.text, back); r < 4.5 {
					t.Errorf("text %s on %s: %.2f, want at least 4.5", th.text, back, r)
				}
			}
			// The status symbol keeps its color on its badge (the page color) and, except for the
			// unchanged status which has no symbol, on its top face.
			for st := range th.stroke {
				if diagram.Status(st) == diagram.StatusNoop {
					continue
				}
				if r := contrast(t, th.stroke[st], th.badgeFill); r < 4.5 {
					t.Errorf("symbol of status %d on its badge: %.2f", st, r)
				}
			}
		})
	}
}

// The transparent background uses the light palette with a halo on every text.
func TestIsoTheme_TransparentHalo(t *testing.T) {
	th := themeFor(BackgroundTransparent)
	if th.halo == "" || th.text != themeLight.text {
		t.Fatalf("transparent theme = %+v", th)
	}
	doc := renderIsoDoc(t, loadRealPlan(t, "diagram/arch-aws.json"),
		SVGOptions{Iso: isoWith(func(o *IsoOptions) { o.Background = BackgroundTransparent })})
	texts := strings.Count(doc, "<text ")
	if texts == 0 {
		t.Fatal("no text in the document")
	}
	if halos := strings.Count(doc, `stroke="#ffffff" stroke-width="3" stroke-linejoin="round" paint-order="stroke"`); halos != texts {
		t.Errorf("%d texts, %d halos", texts, halos)
	}
	if strings.Contains(doc, `class="background"`) {
		t.Error("a transparent image has no background rectangle")
	}
	for _, bg := range []Background{BackgroundLight, BackgroundDark} {
		if themeFor(bg).halo != "" {
			t.Errorf("background %v has a halo", bg)
		}
	}
}

// Every status keeps a distinct color in every palette, and the symbol, dash and opacity cues come
// from the shared table, so the color is never the only cue.
func TestIsoTheme_StatusMeaning(t *testing.T) {
	for name, th := range map[string]isoTheme{"light": themeLight, "dark": themeDark} {
		seen := map[string]int{}
		for st := range th.faces {
			if prev, ok := seen[th.faces[st].top]; ok {
				t.Errorf("%s: statuses %d and %d share the top color %s", name, prev, st, th.faces[st].top)
			}
			seen[th.faces[st].top] = st
		}
	}
	for st, style := range statusStyles {
		if themeLight.stroke[st] != style.stroke || themeLight.faces[st].top != style.fill {
			t.Errorf("light palette of status %d drifted from the flat table", st)
		}
	}
}
