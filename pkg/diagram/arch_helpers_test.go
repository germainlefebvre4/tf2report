package diagram

import (
	"sort"
	"strings"
	"testing"
)

// archScene builds and lays out the architecture view of a fixture of testdata/plans.
func archScene(t *testing.T, fixture string, opts Options) *Scene {
	t.Helper()

	opts.View = ViewArchitecture
	scene, err := Build(loadDiagramFixture(t, fixture), opts)
	if err != nil {
		t.Fatalf("Build %s: %v", fixture, err)
	}
	Layout(scene)
	return scene
}

// homes maps every resource address to where it sits: its group, or the path of
// containers from the top (a backed container is named by its resource, a
// placeholder by its label in brackets). A backed node's entry is the path of
// the container it is the header of.
func homes(s *Scene) map[string]string {
	out := make(map[string]string)
	var walk func(c *Container, path []string)
	walk = func(c *Container, path []string) {
		name := c.Label
		switch {
		case c.Backing != nil:
			name = c.Backing.Address
		case c.Placeholder:
			name = "[" + c.Label + "]"
		case c.Kind == KindGroup:
			name = "group:" + c.Label
		}
		here := append(append([]string(nil), path...), name)
		if c.Backing != nil {
			out[c.Backing.Address] = strings.Join(here, " > ")
		}
		for _, n := range c.Nodes {
			out[n.Address] = strings.Join(here, " > ")
		}
		for _, ch := range c.Children {
			walk(ch, here)
		}
	}
	for _, c := range s.Containers {
		walk(c, nil)
	}
	return out
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func edgePairs(s *Scene) []string {
	var out []string
	for _, e := range s.Edges {
		to := ""
		if e.To != nil {
			to = e.To.Address
		}
		out = append(out, e.From.Address+" -> "+to)
	}
	return out
}
