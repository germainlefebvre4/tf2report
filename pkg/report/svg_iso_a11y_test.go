package report

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/germainlefebvre4/tf2report/pkg/diagram"
)

// isoGroup is a block or a slab read from the document.
type isoGroup struct {
	class, role, tabindex, firstChild, title string
}

func readIsoGroups(t *testing.T, doc string) (blocks, slabs []isoGroup) {
	t.Helper()

	dec := xml.NewDecoder(strings.NewReader(doc))
	var pending *isoGroup
	var isBlock bool
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return blocks, slabs
		}
		if err != nil {
			t.Fatalf("document is not well-formed: %v", err)
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		checkExecutable(t, el)
		if pending != nil {
			pending.firstChild = el.Name.Local
			if el.Name.Local == "title" {
				if err := dec.DecodeElement(&pending.title, &el); err != nil {
					t.Fatal(err)
				}
			}
			if isBlock {
				blocks = append(blocks, *pending)
			} else {
				slabs = append(slabs, *pending)
			}
			pending = nil
			continue
		}
		if el.Name.Local != "g" {
			continue
		}
		g := isoGroup{}
		for _, a := range el.Attr {
			switch a.Name.Local {
			case "class":
				g.class = a.Value
			case "role":
				g.role = a.Value
			case "tabindex":
				g.tabindex = a.Value
			}
		}
		switch {
		case strings.HasPrefix(g.class, "block "):
			pending, isBlock = &g, true
		case strings.HasPrefix(g.class, "slab "):
			pending, isBlock = &g, false
		}
	}
}

// Every block is a named, focusable image whose name is its tooltip; every slab has a title;
// nothing is executable; every resource name is visible as text when labels are shown.
func TestSVGIso_Accessibility(t *testing.T) {
	for name, plan := range isoStructurePlans(t) {
		for _, show := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				doc := renderIsoDoc(t, plan, SVGOptions{ShowValues: show})
				assertNoExecutable(t, doc)
				blocks, slabs := readIsoGroups(t, doc)
				scene := isoScene(t, plan, diagram.Options{ShowValues: show})
				diagram.LayoutIso(scene)
				if len(blocks) != len(scene.Iso.Slots) || len(slabs) != len(scene.Iso.Floors) {
					t.Fatalf("%d blocks and %d slabs, want %d and %d", len(blocks), len(slabs), len(scene.Iso.Slots), len(scene.Iso.Floors))
				}
				for _, b := range blocks {
					if b.role != "img" || b.tabindex != "0" || b.firstChild != "title" || b.title == "" {
						t.Errorf("block %q: role=%q tabindex=%q first child=%q", b.class, b.role, b.tabindex, b.firstChild)
					}
				}
				for _, s := range slabs {
					if s.firstChild != "title" || s.title == "" {
						t.Errorf("slab %q has no title as first child", s.class)
					}
				}
				for _, sl := range scene.Iso.Slots {
					n := sl.Node.Name
					if utf8.RuneCountInString(n) <= labelCharsPerLine && !strings.Contains(doc, ">"+esc(n)+"</tspan>") {
						t.Errorf("the name %q of a resource is not visible as text", n)
					}
				}
			})
		}
	}
}
