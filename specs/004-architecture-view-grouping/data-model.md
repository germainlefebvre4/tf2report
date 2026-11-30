# Data Model: Architecture View Grouping

Render-independent types in `pkg/diagram` (extending the `Scene` of spec 002) and the optional
configuration fields read by `pkg/terraform`. Nothing here holds an attribute value of the plan.

## `pkg/terraform` additions (all optional, tolerant)

| Type | Field | Meaning |
|------|-------|---------|
| `ModuleCall` | `Expressions map[string]any` | Input expressions of the call (`module_calls.<name>.expressions`). Only the `references` arrays are read, through the existing collector. |
| `ConfigModule` | `Outputs map[string]ConfigOutput` | Outputs of a module body (`outputs`). |
| `ConfigOutput` | `Expression any` | Expression of the output; only its `references` are read. |
| `Reference` | `Output string` | For `module.C.out[...]`, the output name `out` (third token). Empty otherwise. |

A configuration that does not match these shapes is dropped as today; a plan without them parses
as before. `Reference.Output` is additive: existing callers ignore it.

## `pkg/diagram` additions

### View

`View` is `ViewModules` (zero value, the default) or `ViewArchitecture`. `Options.View` carries it
and `Build` copies it into `Scene.View`, so that `Layout` chooses its arrangement from an explicit
field and not from the kinds of containers present.

### ResourceKind

A closed set, in the fixed order of the groups in the image.

| Value | Group label | Container? |
|-------|-------------|------------|
| `ResNetwork` (`network`) | none | yes: network container (R-005) |
| `ResSubnet` (`subnet`) | none | yes: subnet container |
| `ResCompute` (`compute`) | Compute | group |
| `ResData` (`data`) | Data | group |
| `ResStorage` (`storage`) | Storage | group |
| `ResNetworking` (`networking`) | Networking | group (gateways, routers, load balancers, peering) |
| `ResSecurity` (`security`) | Security and identity | group |
| `ResMessaging` (`messaging`) | Messaging | group |
| `ResObservability` (`observability`) | Observability | group |
| `ResEdge` (`edge`) | Edge and DNS | group |
| `ResOther` (`other`) | Other | group (fallback) |

`Kind(resourceType)` is total: it never fails and falls back to `other`. A test asserts that every
service family id of the icon table has a kind.

Attachment kinds (FR-004a) are a separate set of resource types, not a `ResourceKind` value: a
network interface is a `networking` resource that also acts as an attachment.

### Container (extended)

```text
Container
  ID, Kind, Label, Path, Children, Nodes, X, Y, W, H    # unchanged
  Kind       ContainerKind  # adds KindNetwork, KindSubnet, KindGroup
  Backing    *Node          # the resource drawn as this container; nil for provider, module,
                            # group and placeholder containers
  Placeholder bool          # network or subnet that is not drawn itself (FR-011); label is the
                            # config address, no status
  Group      ResourceKind   # set for KindGroup: which functional group
```

Rules:

- `Backing != nil` implies `Kind` is `KindNetwork` or `KindSubnet`, `Placeholder` is false, and the
  backing node has `Backs` set.
- `Placeholder` implies `Backing == nil`.
- A `KindGroup` container has no children; it holds only nodes, at least one (empty groups are not
  created, FR-005).
- Subnet containers are children of a network container, or top-level when the subnet has no
  network.
- Container ids are assigned depth-first after sorting, as in the default view.

### Node (extended)

```text
Node
  ... unchanged ...
  Backs *Container   # non-nil when the node is the header of a network or subnet container
```

A backed node stays in `Scene.Nodes` (address unique, one node per drawn resource, status, family,
detail and tooltip as before). Its box (`X, Y, W, H`) is the header strip of its container, set by
the architecture layout.

### Scene (one field added)

`Containers` is the list of top-level containers: network containers (and standalone subnets) in
alphabetical order of address, then the functional groups in fixed order. In the default view it is
still the list of provider containers. `Edges` follows R-010. `View` is the view the scene was
built for.

### Relations (internal)

`archRelation{from, to string}`: config addresses with full module path, `to` always a resource
(never a module). Produced by `resolveArchRelations(cfg)`; sorted and de-duplicated; empty when the
plan has no configuration. Depth limit 8, visited set per start reference.

### Placement (internal)

`placement{network *Container, subnet *Container, group ResourceKind}` per node: the result of the
rule of R-006, used to attach the node. Pure function of the nodes, the relations and the kind
tables.

## State and identity

- Every drawn resource instance is exactly one `Node` and sits in exactly one container (as a
  member or as a backing header). The tests assert it over all fixtures (FR-007).
- No lifecycle: the `Scene` is built once per run and is immutable after layout.
- Determinism: nodes and containers are sorted by address and fixed group order; no map range
  feeds the output.

## Validation rules mapped to requirements

| Rule | Requirement |
|------|-------------|
| A subnet container is a child of the network it references (first by address when several) | FR-003, FR-007 |
| A node referencing one subnet is a member of that subnet container | FR-004 |
| A node referencing several subnets of one network is a member of the network container | FR-007 |
| A node referencing only an attachment takes the attachment's container; direct references win | FR-004a |
| A node with no network placement is a member of exactly one group of its kind; no empty group | FR-005, FR-006 |
| Module path never decides the container; it stays in the node tooltip | FR-008 |
| A placeholder exists only when a drawn node sits in a network or subnet that is not drawn | FR-011 |
| With no filter every managed non-read resource is drawn once; with a filter, only matches | FR-010, FR-017 |
