package report

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

// groupInfo is what the accessibility tests read from one <g class="node|container ..."> group.
type groupInfo struct {
	class      string
	role       string
	tabindex   string
	firstChild string // name of the first child element
	title      string // text of the first child when it is a title
}

// readGroups decodes the document and returns its node and container groups, in order, and
// fails on any event handler, script or external reference.
func readGroups(t *testing.T, doc string) (nodes, containers []groupInfo) {
	t.Helper()

	dec := xml.NewDecoder(strings.NewReader(doc))
	var pending *groupInfo
	var kind string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return nodes, containers
		}
		if err != nil {
			t.Fatalf("document is not well-formed: %v", err)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			checkExecutable(t, el)
			if pending != nil && pending.firstChild == "" {
				pending.firstChild = el.Name.Local
				if el.Name.Local == "title" {
					var text string
					if err := dec.DecodeElement(&text, &el); err != nil {
						t.Fatal(err)
					}
					pending.title = text
				}
				flush(pending, kind, &nodes, &containers)
				pending = nil
				continue
			}
			if el.Name.Local == "g" {
				g := groupInfo{}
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
				if strings.HasPrefix(g.class, "node ") || strings.HasPrefix(g.class, "container ") {
					kind = strings.SplitN(g.class, " ", 2)[0]
					pending = &g
				}
			}
		}
	}
}

func flush(g *groupInfo, kind string, nodes, containers *[]groupInfo) {
	if kind == "node" {
		*nodes = append(*nodes, *g)
	} else {
		*containers = append(*containers, *g)
	}
}

func checkExecutable(t *testing.T, el xml.StartElement) {
	t.Helper()

	if el.Name.Local == "script" {
		t.Errorf("document contains a <script>")
	}
	for _, a := range el.Attr {
		name := strings.ToLower(a.Name.Local)
		if strings.HasPrefix(name, "on") {
			t.Errorf("element <%s> has the event handler %s", el.Name.Local, name)
		}
		if name == "href" && !strings.HasPrefix(a.Value, "#") {
			t.Errorf("element <%s> has an external href %q", el.Name.Local, a.Value)
		}
	}
}

// TestSVG_Accessibility pins FR-015 and FR-013: every node is a named, focusable image whose name is its
// tooltip; every container has a title; nothing executable.
func TestSVG_Accessibility(t *testing.T) {
	for _, name := range geometryFixtures(t) {
		for _, show := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				opts := SVGOptions{ShowValues: show}
				doc := renderSVG(t, loadRealPlan(t, name), opts)
				scene := sceneOf(t, name, opts)
				nodes, containers := readGroups(t, doc)
				if len(nodes) != len(scene.Nodes) {
					t.Fatalf("%d node groups, want %d", len(nodes), len(scene.Nodes))
				}
				for i, g := range nodes {
					if g.role != "img" || g.tabindex != "0" || g.firstChild != "title" {
						t.Errorf("node %d: role=%q tabindex=%q first child=%q", i, g.role, g.tabindex, g.firstChild)
					}
					if want := nodeTooltip(scene.Nodes[i], show); g.title != want {
						t.Errorf("node %d: title %q, want %q", i, g.title, want)
					}
				}
				for i, g := range containers {
					if g.firstChild != "title" || g.title == "" {
						t.Errorf("container %d has no title as first child", i)
					}
				}
			})
		}
	}
}
