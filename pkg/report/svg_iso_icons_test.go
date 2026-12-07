package report

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

var (
	flatIconRe = regexp.MustCompile(`(?s)<g class="node [^"]*"[^>]*><title>([^&<]*)[^>]*>.*?<use href="#(icon-[^"]*)"`)
	isoIconRe  = regexp.MustCompile(`(?s)<g class="block [^"]*"[^>]*><title>([^&<]*)[^>]*>.*?<use href="#(icon-[^"]*)"`)
	symbolRe   = regexp.MustCompile(`<symbol id="(icon-[^"]*)"`)
)

func iconByResource(re *regexp.Regexp, doc string) map[string]string {
	out := map[string]string{}
	for _, m := range re.FindAllStringSubmatch(doc, -1) {
		out[m[1]] = m[2]
	}
	return out
}

func symbolIDs(doc string) []string {
	var out []string
	for _, m := range symbolRe.FindAllStringSubmatch(doc, -1) {
		out = append(out, m[1])
	}
	sort.Strings(out)
	return out
}

// A block uses the icon that the flat view picks for the same resource, with and without a user pack.
func TestSVGIso_IconsLikeTheFlatView(t *testing.T) {
	fixtures := []string{"diagram/arch-aws.json", "diagram/arch-azure.json", "diagram/arch-gcp.json", "diagram/kubernetes.json"}
	for _, pack := range []string{"", testdataIcons("valid")} {
		for _, fx := range fixtures {
			t.Run(fx+" "+pack, func(t *testing.T) {
				plan := loadRealPlan(t, fx)
				flat := renderSVG(t, plan, SVGOptions{View: archOpts.View, IconsDir: pack})
				iso := renderIsoDoc(t, plan, SVGOptions{IconsDir: pack})
				flatIcons, isoIcons := iconByResource(flatIconRe, flat), iconByResource(isoIconRe, iso)
				if len(isoIcons) == 0 {
					t.Fatal("no block has an icon")
				}
				for addr, id := range isoIcons {
					if flatIcons[addr] != id {
						t.Errorf("%s: block icon %s, flat icon %s", addr, id, flatIcons[addr])
					}
				}
				if a, b := strings.Join(symbolIDs(flat), ","), strings.Join(symbolIDs(iso), ","); a != b {
					t.Errorf("symbols differ:\n%s\n%s", a, b)
				}
			})
		}
	}
}

// A user icon wins for its family only; a hostile pack is rejected and the embedded icon stays.
func TestSVGIso_UserPack(t *testing.T) {
	plan := loadRealPlan(t, "diagram/arch-aws.json")
	plain := renderIsoDoc(t, plan, SVGOptions{})
	withPack := renderIsoDoc(t, plan, SVGOptions{IconsDir: testdataIcons("valid")})
	if plain == withPack {
		t.Error("a valid pack must change the icons")
	}
	var skipped []string
	hostile := renderIsoDoc(t, plan, SVGOptions{
		IconsDir: testdataIcons("hostile"),
		OnSkip:   func(f, _ string) { skipped = append(skipped, f) },
	})
	if len(skipped) == 0 {
		t.Error("OnSkip was not called for the hostile icons")
	}
	if hostile != plain {
		t.Error("a hostile pack must leave the embedded icons in place")
	}
	if strings.Contains(hostile, "<script") || strings.Contains(hostile, "onload") {
		t.Error("hostile content reached the document")
	}
}

func TestSVGIso_MissingIconDirectory(t *testing.T) {
	var sb strings.Builder
	err := NewSVGFormatter(SVGOptions{Style: StyleIsometric, IconsDir: "/does/not/exist"}).Format(isoPlan(2), nil, &sb)
	if err == nil || !strings.Contains(err.Error(), "/does/not/exist") {
		t.Errorf("error = %v, want one naming the directory", err)
	}
	if sb.Len() != 0 {
		t.Error("nothing may be written before the error")
	}
}

// An icon used by several blocks is defined once.
func TestSVGIso_IconDefinedOnce(t *testing.T) {
	doc := renderIsoDoc(t, isoPlan(20), SVGOptions{})
	if n := strings.Count(doc, `<symbol id="icon-aws-ec2"`); n != 1 {
		t.Errorf("%d definitions of icon-aws-ec2, want 1", n)
	}
	if n := strings.Count(doc, `<use href="#icon-aws-ec2"`); n < 20 {
		t.Errorf("%d uses of icon-aws-ec2, want at least 20", n)
	}
	more := renderIsoDoc(t, isoPlan(30), SVGOptions{})
	// Ten more blocks add blocks and arrows, never icon definitions: growth stays bounded.
	if growth := len(more) - len(doc); growth > 10*4000 {
		t.Errorf("10 more blocks add %d bytes", growth)
	}
	// The icon lies on the top face with a matrix transform; a muted block keeps its opacity.
	if !strings.Contains(doc, `transform="matrix(7 4 -7 4 `) {
		t.Error("the icon is not mapped onto the top face")
	}
	if !strings.Contains(doc, `<g class="faces" opacity="0.6">`) {
		t.Error("a no-op block keeps its opacity")
	}
}
