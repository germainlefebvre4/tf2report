package diagram

// Status is the change status of a node. The declaration order is the fixed
// order used for sorting and for the legend.
type Status int

// Statuses in their fixed order.
const (
	StatusCreate Status = iota
	StatusUpdate
	StatusDelete
	StatusReplace
	StatusNoop
)

// String returns the lower-case name of the status.
func (s Status) String() string {
	switch s {
	case StatusCreate:
		return "create"
	case StatusUpdate:
		return "update"
	case StatusDelete:
		return "delete"
	case StatusReplace:
		return "replace"
	default:
		return "noop"
	}
}

// View selects how resources are grouped in the Scene.
type View int

// Views. ViewModules, the zero value, groups by provider and module path;
// ViewArchitecture groups by network, subnet and functional group.
const (
	ViewModules View = iota
	ViewArchitecture
)

// ContainerKind tells the kind of a container: provider and module in the
// modules view; network, subnet and group in the architecture view.
type ContainerKind string

// Container kinds.
const (
	KindProvider ContainerKind = "provider"
	KindModule   ContainerKind = "module"
	KindNetwork  ContainerKind = "network"
	KindSubnet   ContainerKind = "subnet"
	KindGroup    ContainerKind = "group"
)

// Options tells Build which filters the user gave; it decides no-op visibility
// and dependency context.
type Options struct {
	TypeFiltered   bool
	ActionFiltered bool
	// ShowValues lets a Detail carry shortened previous and new values of
	// attributes that are neither sensitive nor secret-looking. Off by default.
	ShowValues bool
	// View selects the grouping of the Scene. The zero value is ViewModules.
	View View
}

// Point is an integer coordinate.
type Point struct{ X, Y int }

// Scene is the picture of one plan: everything a renderer needs, in integer
// coordinates. A Detail holds no value marked sensitive or masked, and no value
// at all unless Options.ShowValues is set.
type Scene struct {
	// Containers are the top-level containers: one per provider sorted by name in
	// the modules view; networks, standalone subnets, then functional groups in the
	// architecture view.
	Containers []*Container
	// Nodes are all drawn resources, sorted by address. A node that backs a
	// container (Node.Backs) stays here.
	Nodes    []*Node
	Edges    []Edge   // sorted by (from, to)
	Statuses []Status // statuses present, in fixed order
	Width    int      // content bounding box
	Height   int
	Empty    bool // nothing is drawn
	// View is the view the Scene was built for; Layout reads it to choose its arrangement.
	View View
	// ShowValues repeats Options.ShowValues, so that a renderer knows whether
	// values were requested.
	ShowValues bool
	// Iso is the placement of the Scene on a floor grid, filled by LayoutIso for
	// the isometric style. It is nil for the flat layouts.
	Iso *IsoScene
}

// Container groups nodes: a provider, or a module instance inside a provider.
type Container struct {
	ID       string
	Kind     ContainerKind
	Label    string // provider name, or module step with key such as module.app[0]
	Path     string // full module instance path, used for edge targets
	Children []*Container
	Nodes    []*Node
	X, Y     int
	W, H     int

	// Backing is the resource drawn as this container (a network or a subnet); nil
	// for provider, module, group and placeholder containers.
	Backing *Node
	// Placeholder marks a network or subnet that is not drawn itself because a
	// filter hid it; its Label is the configuration address and it has no status.
	Placeholder bool
	// Group is the functional group of a KindGroup container.
	Group ResourceKind

	relX, relY int // offset inside the parent container, architecture layout only

	configPath string // index-free module path, matches module references
	provider   string // provider the container sits under
}

// Node is one drawn resource instance.
//
// Address is unique across nodes; a node exists only for create, update, delete,
// replace or (requested or context) no-op; never for data sources.
type Node struct {
	ID            string
	Address       string // verbatim, with index
	ConfigAddress string // index-free, used to expand edges
	Type          string
	Name          string // resource name with its index
	Provider      string // short provider name
	Status        Status
	Context       bool     // unchanged, drawn only as dependency context
	Family        []string // ordered icon chain, never empty
	Layer         int
	X, Y          int
	W, H          int
	// Detail tells why the resource changes; nil unless the node is an update
	// or a replace. Layout never reads it.
	Detail *Detail
	// Backs is the container this node is the header of; nil for a plain node. A
	// renderer must not draw a backing node as a standalone box.
	Backs *Container
}

// Edge links a dependent node to its dependency: a node, or a module container.
//
// No edge starts or ends at a delete node, no edge starts at a context node, edges
// towards nodes not drawn are dropped and duplicates are removed.
type Edge struct {
	From        *Node
	To          *Node      // nil when the target is a container
	ToContainer *Container // nil when the target is a node
	Points      []Point    // cubic Bezier: start, two controls, end; filled by layout
}
