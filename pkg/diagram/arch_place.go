package diagram

import (
	"sort"
	"strings"
)

// placer decides where each resource goes in the architecture view: the
// networks and subnets are containers, the other resources sit in a subnet, in a
// network or in a functional group (research R-006). It works on index-free
// config addresses, so every instance of a resource is placed alike.
type placer struct {
	refs   map[string][]string     // from config address -> referenced config addresses, sorted
	byCfg  map[string][]*Node      // config address -> nodes drawn, sorted by address
	conts  map[string][]*Container // config address -> network and subnet containers
	parent map[*Container]*Container
	top    []*Container // networks and standalone subnets, unsorted
}

func newPlacer(nodes []*Node, rels []archRelation) *placer {
	p := &placer{
		refs:   make(map[string][]string),
		byCfg:  indexByConfig(nodes),
		conts:  make(map[string][]*Container),
		parent: make(map[*Container]*Container),
	}
	for _, r := range rels {
		p.refs[r.from] = append(p.refs[r.from], r.to)
	}
	return p
}

// typeOf returns the resource type of an index-free config address: the second
// to last segment (the last one is the resource name).
func typeOf(cfgAddr string) string {
	parts := strings.Split(cfgAddr, ".")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-2]
}

// sortKey orders containers by the address of the resource they stand for.
func sortKey(c *Container) string {
	if c.Backing != nil {
		return c.Backing.Address
	}
	return c.Label
}

// addContainer registers a network or subnet container under its config address
// and links it to its parent (nil for a top-level container).
func (p *placer) addContainer(cfgAddr string, c, parent *Container) {
	p.conts[cfgAddr] = append(p.conts[cfgAddr], c)
	if parent == nil {
		p.top = append(p.top, c)
		return
	}
	p.parent[c] = parent
	parent.Children = append(parent.Children, c)
}

// containers returns the containers of a network or subnet config address. When
// the resource is not drawn, a placeholder is created (FR-011) so that a drawn
// resource keeps its position; a type that is neither a network nor a subnet has
// no container.
func (p *placer) containers(cfgAddr string) []*Container {
	if list, ok := p.conts[cfgAddr]; ok {
		return list
	}
	switch Kind(typeOf(cfgAddr)) {
	case ResNetwork:
		p.addContainer(cfgAddr, &Container{Kind: KindNetwork, Label: cfgAddr, Placeholder: true}, nil)
	case ResSubnet:
		c := &Container{Kind: KindSubnet, Label: cfgAddr, Placeholder: true}
		p.addContainer(cfgAddr, c, p.networkOf(cfgAddr))
	default:
		return nil
	}
	return p.conts[cfgAddr]
}

// networkOf returns the network container a subnet config address references: the
// first one by address, or nil when it references none.
func (p *placer) networkOf(subnetCfg string) *Container {
	var nets []*Container
	for _, to := range p.refs[subnetCfg] {
		if Kind(typeOf(to)) == ResNetwork {
			nets = append(nets, p.containers(to)...)
		}
	}
	return firstByKey(nets)
}

// firstByKey returns the container whose key is first in alphabetical order.
func firstByKey(list []*Container) *Container {
	var best *Container
	for _, c := range list {
		if best == nil || sortKey(c) < sortKey(best) {
			best = c
		}
	}
	return best
}

// direct returns the subnet and network containers a config address references.
func (p *placer) direct(cfgAddr string) (subnets, networks []*Container) {
	for _, to := range p.refs[cfgAddr] {
		switch Kind(typeOf(to)) {
		case ResSubnet:
			subnets = append(subnets, p.containers(to)...)
		case ResNetwork:
			networks = append(networks, p.containers(to)...)
		}
	}
	return subnets, networks
}

// placeNode returns the container a node sits in, or nil when it goes to the
// group of its kind. A node to delete has no relation and goes to its group.
func (p *placer) placeNode(n *Node) *Container {
	if n.Status == StatusDelete {
		return nil
	}
	subnets, networks := p.direct(n.ConfigAddress)
	if len(subnets) == 0 && len(networks) == 0 {
		// One level of attachment only (FR-004a): direct references win.
		for _, to := range p.refs[n.ConfigAddress] {
			if attachmentTypes[typeOf(to)] {
				s, nw := p.direct(to)
				subnets, networks = append(subnets, s...), append(networks, nw...)
			}
		}
	}
	return p.choose(dedupe(subnets), dedupe(networks))
}

// choose applies rules 3 and 4 of the placement to the referenced containers.
func (p *placer) choose(subnets, networks []*Container) *Container {
	switch {
	case len(subnets) == 1:
		return subnets[0]
	case len(subnets) > 1:
		var nets []*Container
		standalone := false
		for _, s := range subnets {
			if nw := p.parent[s]; nw != nil {
				nets = append(nets, nw)
			} else {
				standalone = true
			}
		}
		if nets = dedupe(nets); len(nets) == 1 && !standalone {
			return nets[0]
		}
		if len(nets) > 0 {
			return firstByKey(nets)
		}
	}
	return firstByKey(networks)
}

// dedupe removes repeated containers, keeping the first occurrence.
func dedupe(list []*Container) []*Container {
	seen := make(map[*Container]bool, len(list))
	out := list[:0:0]
	for _, c := range list {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// sortedNodes returns the nodes sorted by address.
func sortedNodes(nodes []*Node) []*Node {
	out := append([]*Node(nil), nodes...)
	sort.Slice(out, func(i, j int) bool { return out[i].Address < out[j].Address })
	return out
}
