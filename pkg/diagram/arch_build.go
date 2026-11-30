package diagram

import (
	"sort"
	"strconv"
)

// buildArchitecture groups the nodes in the container tree of the architecture
// view: network containers with their subnets, standalone subnets, then the
// functional groups in the fixed order. Every node sits in exactly one container,
// as a member or as the header of the container it backs. Ids are assigned
// depth-first after sorting.
func buildArchitecture(nodes []*Node, rels []archRelation) []*Container {
	nodes = sortedNodes(nodes)
	p := newPlacer(nodes, rels)

	// Networks first, then subnets (which need their network), then the rest.
	for _, n := range nodes {
		if Kind(n.Type) == ResNetwork {
			p.addContainer(n.ConfigAddress, backedContainer(KindNetwork, n), nil)
		}
	}
	for _, n := range nodes {
		if Kind(n.Type) == ResSubnet {
			var parent *Container
			if n.Status != StatusDelete {
				parent = p.networkOf(n.ConfigAddress)
			}
			p.addContainer(n.ConfigAddress, backedContainer(KindSubnet, n), parent)
		}
	}
	groups := make(map[ResourceKind]*Container)
	for _, n := range nodes {
		if k := Kind(n.Type); k == ResNetwork || k == ResSubnet {
			continue
		}
		if c := p.placeNode(n); c != nil {
			c.Nodes = append(c.Nodes, n)
			continue
		}
		k := Kind(n.Type)
		g := groups[k]
		if g == nil {
			g = &Container{Kind: KindGroup, Label: k.Label(), Group: k}
			groups[k] = g
		}
		g.Nodes = append(g.Nodes, n)
	}

	out := sortTop(prunePlaceholders(p.top))
	for _, k := range groupOrder {
		if g := groups[k]; g != nil {
			out = append(out, g)
		}
	}
	next := 0
	for _, c := range out {
		sortArchContainer(c, &next)
	}
	return out
}

// backedContainer makes the container a network or subnet node is the header of.
func backedContainer(kind ContainerKind, n *Node) *Container {
	c := &Container{Kind: kind, Label: n.Name, Backing: n}
	n.Backs = c
	return c
}

// sortTop orders the top-level containers: networks by address, then standalone
// subnets by address.
func sortTop(top []*Container) []*Container {
	out := append([]*Container(nil), top...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind == KindNetwork
		}
		return sortKey(out[i]) < sortKey(out[j])
	})
	return out
}

func sortArchContainer(c *Container, next *int) {
	*next++
	c.ID = "c" + strconv.Itoa(*next)
	sort.Slice(c.Nodes, func(i, j int) bool { return c.Nodes[i].Address < c.Nodes[j].Address })
	sort.Slice(c.Children, func(i, j int) bool { return sortKey(c.Children[i]) < sortKey(c.Children[j]) })
	for _, ch := range c.Children {
		sortArchContainer(ch, next)
	}
}

// prunePlaceholders drops the placeholder containers that ended up holding
// nothing: a placeholder exists only for a drawn resource that sits in it.
func prunePlaceholders(list []*Container) []*Container {
	out := list[:0:0]
	for _, c := range list {
		c.Children = prunePlaceholders(c.Children)
		if c.Placeholder && len(c.Nodes) == 0 && len(c.Children) == 0 {
			continue
		}
		out = append(out, c)
	}
	return out
}
