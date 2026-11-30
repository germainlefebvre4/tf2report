package diagram

// archEdges returns the arrows of the architecture view: the relations between
// drawn nodes, expanded to every instance, minus those that only repeat
// containment (an arrow to the subnet or network that holds the node, or to the
// network of that subnet). Edges from or to a deleted node, from a node not
// drawn, and self edges are dropped. The result is sorted and deduplicated.
func archEdges(rels []archRelation, byConfig map[string][]*Node, roots []*Container) []Edge {
	holders := holderSets(roots)
	var edges []Edge
	for _, r := range rels {
		for _, f := range byConfig[r.from] {
			if f.Status == StatusDelete {
				continue
			}
			for _, t := range byConfig[r.to] {
				if t == f || t.Status == StatusDelete || holders[f][t] {
					continue
				}
				edges = append(edges, Edge{From: f, To: t})
			}
		}
	}
	return finalizeEdges(edges)
}

// holderSets maps each node to the set of backing nodes of the containers that
// hold it, from its own container up to the top level.
func holderSets(roots []*Container) map[*Node]map[*Node]bool {
	out := make(map[*Node]map[*Node]bool)
	var walk func(c *Container, chain []*Node)
	walk = func(c *Container, chain []*Node) {
		inner := chain
		if c.Backing != nil {
			if _, ok := out[c.Backing]; !ok {
				out[c.Backing] = setOf(chain)
			}
			inner = append(append([]*Node(nil), chain...), c.Backing)
		}
		for _, n := range c.Nodes {
			out[n] = setOf(inner)
		}
		for _, ch := range c.Children {
			walk(ch, inner)
		}
	}
	for _, c := range roots {
		walk(c, nil)
	}
	return out
}

func setOf(list []*Node) map[*Node]bool {
	m := make(map[*Node]bool, len(list))
	for _, n := range list {
		m[n] = true
	}
	return m
}
