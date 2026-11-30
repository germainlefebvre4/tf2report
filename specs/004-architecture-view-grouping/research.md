# Research: Architecture View Grouping

Decisions that turn the spec into a design. Each entry gives the decision, the reason and the
alternatives rejected. Decisions of specs 002 and 003 (Scene, icons, tooltips, safety) are not
repeated.

## R-001: How the user selects the view

**Decision**: a string option with two values, `modules` (default, today's provider and module
grouping) and `architecture`. Command line `--view`, configuration key `diagram_view`, environment
variable `TF2REPORT_DIAGRAM_VIEW`. Precedence is the usual one: flag over environment over file
over default. An unknown value stops the tool before reading the plan, with
`invalid view: <v> (supported: modules, architecture)`, whatever the output format.

**Rationale**: spec FR-001 requires all three sources, so the option goes through `pkg/config`
like `output_format`. `modules` names what the default view is, which keeps the door open for more
views (a future `isometric` is a rendering, not a view, and stays out). A string beats a boolean
because a boolean would have to be renamed when a third view appears.

**Alternatives**: `--architecture` boolean (rejected: no room for more views); a new format
`svg-architecture` (rejected: the constitution makes a format a `Formatter`, and this is the same
SVG with another grouping; it would also duplicate every svg option); making architecture the
default (rejected: breaks SC-006, left for a later decision per the spec assumptions).

## R-002: Where `View` is parsed and validated

**Decision**: `pkg/config` stores the raw string. `report.ParseView(string) (diagram.View, error)`
converts it, next to `ParseFormat`, and `cmd` calls it right after `ParseFormat`. `pkg/config` does
not import `pkg/diagram`.

**Rationale**: keeps the dependency arrows of the constitution (`config` -> `terraform` only) and
reuses the pattern already in place for formats.

**Alternatives**: validating inside `config.Load` (rejected: would need the list of views in
`config`, duplicated).

## R-003: Crossing module boundaries

**Decision**: the architecture view resolves relations through module boundaries, bounded by a depth
of 8 hops and a visited set.

- `var.X` in a resource of module M resolves to the references found in the input expression `X` of
  the call that instantiates M (read from the parent module's `module_calls.<name>.expressions`),
  resolved again in the parent module's context.
- `module.C.out` resolves to the references of the output expression `out` of module C (read from
  `module_calls.C.module.outputs.out.expression.references`), resolved in C's context.
- A reference that ends in a resource gives a relation to that resource (index-free config
  address, full module path). Anything else (`local.x`, data sources, unknown) is dropped.
- A cycle or an exhausted depth drops the path silently; the plan still renders.

`pkg/terraform` gains the optional fields it needs: `ModuleCall.Expressions`,
`ConfigModule.Outputs` (output name to its expression references) and `Reference.Output`. All
tolerant: a configuration that does not match is dropped as today.

**Rationale**: the placement rule is only as good as the relations. In modular code almost no
resource references a subnet directly (`subnet_id = var.subnet_id`), so without this step the view
would put nearly every resource in a functional group and miss its purpose (SC-001, SC-008). The
data is already in the plan.

**Alternatives**: direct references only (rejected: useless on modular code); guessing from
attribute values (`subnet_id` equals the subnet `id`) (rejected: ids are unknown for resources to
create, and it reads attribute values); resolving also `locals` (rejected for now: `locals`
expressions are not in the parsed configuration and are a second-order need; recorded as a limit).

## R-004: Resource kinds

**Decision**: `Kind(resourceType string) ResourceKind` with values `network` (a container kind:
VPC, VNet, GCP network), `subnet` (a container kind) and the functional groups `compute`, `data`,
`storage`, `security`, `messaging`, `observability`, `edge` (edge and DNS), `networking` (network
resources that are not containers: gateways, routers, load balancers, peering) and `other`. The
kind comes from, in order: an explicit table keyed by the service family id of `Family` (so it
shares the icon knowledge, FR-006); the keyword heuristic of `Family` extended with the missing
categories (messaging, observability, edge); `other`.

Fixed group order in the image: compute, data, storage, networking, security, messaging,
observability, edge, other. Labels: `Compute`, `Data`, `Storage`, `Networking`, `Security and
identity`, `Messaging`, `Observability`, `Edge and DNS`, `Other`.

**Rationale**: one source of truth for "what is this resource". The icon family table already
holds about a hundred types; mapping a family id to a kind is a small table and stays in sync when
icons are added (a test asserts that every family id of `serviceFamilies` maps to a kind). The fixed
order makes the output deterministic and puts the most informative groups first.

**Alternatives**: a second table keyed by resource type (rejected: duplicates `serviceFamilies`);
deriving kinds only from keywords (rejected: `aws_lb` vs `aws_lb_target_group`, `azurerm_*`
names are too irregular); a user-supplied mapping (rejected: out of scope, no new input).

## R-005: Network, subnet and attachment kinds

**Decision**: three read-only tables.

- Networks: `aws_vpc`, `azurerm_virtual_network`, `google_compute_network`.
- Subnets: `aws_subnet`, `azurerm_subnet`, `google_compute_subnetwork`.
- Attachment kinds (FR-004a): `aws_network_interface`, `aws_db_subnet_group`,
  `aws_elasticache_subnet_group`, `aws_efs_mount_target`, `azurerm_network_interface`,
  `azurerm_private_endpoint`, `google_vpc_access_connector`.

Kubernetes has no network containment in this version.

**Rationale**: matches the spec assumption (main clouds first). An attachment is a resource whose
only job is to link another resource to a subnet; limiting the list keeps a DNS record that points
to a load balancer out of the network (spec edge case).

**Alternatives**: treating every resource inside a network as an attachment (rejected, spec edge
case); inferring attachments from the presence of a `subnet_id`-like attribute name (rejected: reads
attribute names of the configuration expressions, fragile and provider specific).

## R-006: The placement rule, as an algorithm

**Decision**: for each node, in address order:

1. If the node is a network: top-level container (R-007).
2. If the node is a subnet: let N be the networks it references, deduplicated by container. Zero:
   top-level container. One or more: the network that is first in alphabetical order of address
   (FR-007 for several networks), inside which the subnet container sits.
3. Otherwise collect S, the subnets referenced directly, and N, the networks referenced directly.
   If S is empty and N is empty, follow one level of attachment (FR-004a): collect the subnets and
   networks of attachment-kind resources referenced directly, and take their placement.
4. With S non-empty: all in one network and exactly one subnet container: that subnet. All subnets
   in the same network and several: that network (FR-007, scenario 6). Subnets in different
   networks: the network first by address (scenario 7). With S empty and N non-empty: that network
   (the first by address if several).
5. Nothing found: the functional group of its kind; kinds `network` and `subnet` are never put in
   a group (rule 1 and 2).

A node with several instances (count, for_each) is placed by its config address: the relations are
index-free (the plan configuration does not say which instance of a subnet is referenced), so a
resource that references a counted subnet references several subnet instances and falls under the
"several subnets of the same network" rule. This is a documented limit.

A resource to delete has no relations (configuration holds no information on it, as in the default
view) and goes to its functional group; a deleted network or subnet is still a container because
rules 1 and 2 need no relation for a network, and a deleted subnet has no network so it is a
top-level container.

**Rationale**: it is the spec (FR-004, FR-004a, FR-007) turned into steps, with a total order so the
result is deterministic. Dedupe by container before counting makes `count` subnets behave like a
list of subnets.

**Alternatives**: duplicating a resource in each subnet (rejected by clarification); choosing the
first subnet alphabetically (rejected by clarification).

## R-007: How a network or subnet is drawn

**Decision**: a network or subnet resource is drawn once, as a container whose header shows the
resource (icon, label, status symbol and border style), not as a box inside another container. In
the `Scene` the resource stays a `Node` (so ids, edges, status, tooltip and the legend keep
working) and the `Container` points to it with `Backing`; the `Node` has `Backs` set so the renderer
does not draw it as a standalone box. The node's box is the header strip of its container.

**Rationale**: spec FR-003 and the "drawn exactly once" rule. Keeping the node in `Scene.Nodes`
means every existing invariant (one node per drawn resource, addresses unique, safety matrix over
nodes) still holds and a future isometric renderer can choose how to draw a backed container.

**Alternatives**: a plain container plus a separate node for the resource (rejected: draws the VPC
twice); dropping the node (rejected: loses status and tooltip, breaks the legend).

## R-008: Containers that are not drawn resources (FR-011)

**Decision**: when a drawn resource is placed in a network or subnet that is not itself drawn
(filtered out), the container is still created, as a placeholder: `Placeholder = true`, labeled
with the config address (`aws_vpc.main`), drawn with a dashed muted border and no status cue. The
label comes from the configuration, because the plan's `resource_changes` is already filtered when
the diagram is built.

A placeholder subnet is nested in the placeholder of its network when the configuration links
the two, so the chain network > subnet stays visible.

Whole-infrastructure drawing makes this case rare (it needs a filter), and a placeholder never
carries status, icon family or tooltip beyond its label.

**Rationale**: FR-011 asks that the position of a resource keep its meaning. The configuration
always has `type.name`, and it is already parsed.

**Alternatives**: dropping the container and putting the resource in a group (rejected by FR-011);
adding the hidden network as muted context like the default view (rejected: a filter means "only
the selected resources", FR-010).

## R-009: Selection of resources (FR-017)

**Decision**: `Select` takes `Options.View`. For `ViewArchitecture` with neither a type nor an
action filter it keeps no-op resources, like an action filter asking for no-op does today. Data
sources and `read` actions stay out. With any filter the rule of the default view applies. No
dependency context is added in the architecture view: with no filter everything is drawn, with a
filter nothing is added.

**Rationale**: smallest change that satisfies the clarified FR-017 and keeps one place deciding
what is drawn. No-op nodes already render muted.

**Alternatives**: a separate selector for the architecture view (rejected: two places to keep in
sync); showing no-op only through the action filter (rejected by clarification).

## R-010: Arrows

**Decision**: edges are the relations of R-003 between drawn nodes, minus those expressed by
containment: an edge from a node to the container that holds it (its subnet, its network, or the
network of its subnet) is not drawn. Everything else is drawn: an edge to a subnet from a node
placed in the network (FR-007), edges between resources, edges across containers. Edges from or
to a deleted node and edges from a node not drawn are dropped, as in the default view. References
that end at a module are resolved to resources by R-003, so no edge ends at a module container (they
do not exist in this view).

Readability on a full infrastructure is managed by two measures: containment edges are dropped,
which removes most of the lines in a typical plan, and routing is unchanged (the Bezier curve of the
default view). If a plan still produces too many lines, the answer is the existing filters.

**Rationale**: an arrow between a resource and the box it sits in says nothing; the picture of
containment says it better. This keeps the diagram close to Cloudcraft, where containment is
drawn and only cross-links are lines.

**Alternatives**: drawing every relation (rejected: unreadable on real plans); hiding all arrows
(rejected: spec User Story 3 keeps them); edge bundling (rejected: complexity for a first version).

## R-011: Layout

**Decision**: reuse the integer metrics of the default layout (`NodeW`, `NodeH`, gaps, padding,
header height) and add a flow arrangement used only by the architecture view:

- Top level: network containers first (alphabetical), then the functional groups in the fixed
  order, stacked vertically, left-aligned.
- Inside a container: the direct nodes first (grid, or layered columns when two of them are linked,
  exactly as `arrangeNodes` does today), then the child containers (subnets) placed side by side in
  rows of at most 3 child containers (a fourth starts a new row). A functional group is a container with nodes only and uses
  the same grid.
- Edge endpoints are unchanged: left side of the dependent, right side of the dependency; a header
  node ends on the right side of its header strip.

Layout is deterministic and a pure function of the `Scene`; it never reads a `Detail`.

**Rationale**: subnets side by side is what an architecture picture looks like and keeps images
wide rather than very tall. Reusing `arrangeNodes` avoids a second grid implementation.

**Alternatives**: vertical stacking of subnets as in module nesting (rejected for readability, but
kept as the fallback when only one subnet exists); a force-directed layout (rejected:
non-deterministic or heavy).

## R-012: Renderer changes and styling

**Decision**: three styles added in `svg_style.go`, using the existing tokens (no new color
meaning): a network container has the provider-tinted header with the backing resource's icon and
status cues; a subnet container is nested and lighter; a functional group has a neutral header with
its fixed label and a count, no status; a placeholder is dashed and muted. Tooltips: a backed
container carries the tooltip of its resource (spec 003); a group carries its label and the count of
resources; a placeholder carries its address. All text is escaped through the existing helper. The
legend is unchanged.

**Rationale**: status cues stay on resources only (FR-009), and groups do not claim a status they do
not have. Reusing the existing tokens keeps the greyscale rule of spec 002 FR-005.

## R-013: Fixtures and tests of behavior that the spec asks for

**Decision**: four hand-written synthetic plans in `testdata/plans/diagram/`, copied byte for
byte to `examples/` and listed in `exampleSources` of `cmd/tf2report/examples_test.go` (that test
requires every example to be a faithful copy of a fixture): `arch-aws.json` (VPC, two subnets,
instance, a load balancer on two subnets, RDS with a subnet group, bucket, IAM role, queue, log
group, a Route 53 zone, an unchanged mix), `arch-azure.json` (VNet, subnet, NIC, VM, storage
account, key vault, resource group), `arch-gcp.json` (network, subnetwork, instance, bucket,
Pub/Sub topic, a service account) and `arch-modules.json` (a `network` module that outputs subnet
ids consumed by an `app` module through variables, a counted subnet, a cycle through variables).
They have `configuration` sections with module calls and outputs, which the existing fixtures
lack. The default-view regression is pinned by running the existing golden tests unchanged.

SC-008 (at least 90% appropriate placement) is checked on these fixtures by a table test that
lists the expected container of each resource.

## R-014: Spec adjustments found while planning

Two points of the spec are tightened to match the design; both are recorded in `spec.md`:

- FR-010: arrows that only repeat containment are not drawn, and references through a module
  boundary are resolved to the producing resource instead of ending at a module container.
- Assumptions: the plan configuration is the only source of relations; relations through `locals`
  are not resolved in this version.
