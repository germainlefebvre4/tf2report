package report

import (
	"strings"
	"testing"
)

func TestEffectiveTextSize(t *testing.T) {
	tests := []struct{ scale, want int }{
		{1000, 12}, {833, 9}, {834, 10}, {2000, 24}, {450, 5}, {0, 0},
	}
	for _, tc := range tests {
		if got := effectiveTextSize(tc.scale); got != tc.want {
			t.Errorf("effectiveTextSize(%d) = %d, want %d", tc.scale, got, tc.want)
		}
	}
}

func TestFormatScale(t *testing.T) {
	for in, want := range map[int]string{1000: "1.00", 450: "0.45", 455: "0.46", 5: "0.01", 1500: "1.50", 833: "0.83", 2000: "2.00"} {
		if got := formatScale(in); got != want {
			t.Errorf("formatScale(%d) = %q, want %q", in, got, want)
		}
	}
}

// smallText is the warning for text below the minimum size at the given scale.
func smallText(scale string) string {
	return "isometric image: text is smaller than 10 px at the requested size (scale " + scale +
		"); use a larger --width or filter resources with --type or --action"
}

func TestReadabilityWarnings(t *testing.T) {
	tests := []struct {
		name        string
		w, h, scale int
		want        []string
	}{
		{"fine", 2000, 1000, 1000, nil},
		{"scale at the limit is fine", 2000, 1000, 834, nil},
		{"text too small", 2000, 1000, 450, []string{smallText("0.45")}},
		{"too large", 7000, 3000, 1000, []string{
			"isometric image: 7000 px wide, above the comfortable 6000 px; use --type, --action or --style flat to reduce it"}},
		{"too tall", 3000, 7000, 1000, []string{
			"isometric image: 7000 px tall, above the comfortable 6000 px; use --type, --action or --style flat to reduce it"}},
		{"both, text first", 7000, 3000, 300, []string{
			smallText("0.30"),
			"isometric image: 7000 px wide, above the comfortable 6000 px; use --type, --action or --style flat to reduce it"}},
		{"exactly the comfortable size", 6000, 3000, 1000, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := readabilityWarnings(tc.w, tc.h, tc.scale)
			if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// Warnings go to OnWarn only, in a fixed order, and the image is still produced.
func TestSVGIso_Warnings(t *testing.T) {
	plan := isoPlan(10)
	var got []string
	opts := SVGOptions{
		Style: StyleIsometric, Iso: isoWith(func(o *IsoOptions) { o.Width = 400 }),
		OnWarn: func(m string) { got = append(got, m) },
	}
	doc := renderSVG(t, plan, opts)
	assertWellFormed(t, doc)
	if len(got) != 1 || !strings.HasPrefix(got[0], "isometric image: text is smaller than 10 px at the requested size (scale 0.") {
		t.Errorf("warnings = %q", got)
	}
	for _, w := range got {
		if strings.Contains(doc, w) {
			t.Error("a warning must never be written to the document")
		}
	}

	got = nil
	opts.Iso = DefaultIsoOptions()
	renderSVG(t, plan, opts)
	if len(got) != 0 {
		t.Errorf("no warning expected at the natural size of 10 resources, got %q", got)
	}
}

func TestHeadSize(t *testing.T) {
	for w, want := range map[int]int{0: 6, 1: 6, 2: 6, 3: 5, 4: 4, 5: 3, 6: 2} {
		if got := headSize(w); got != want {
			t.Errorf("headSize(%d) = %d, want %d", w, got, want)
		}
		if px := headSize(w) * max(w, 1); px > maxHeadPx {
			t.Errorf("width %d: head of %d px, above %d", w, px, maxHeadPx)
		}
	}
}
