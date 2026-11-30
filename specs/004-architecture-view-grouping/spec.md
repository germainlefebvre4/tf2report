# Feature Specification: Architecture View Grouping

**Feature Branch**: `feat/visual-functional-regroupment`

**Created**: 2026-11-30

**Status**: Draft

**Input**: User description: "Maintenant que le rendu 2d est disponible, je souhaite pouvoir regrouper les ressources de sorte à les afficher de manière intuitive pour le dev ou l'ops, des regroupements et un affichage des ressources comme le ferait cloudcraft (sur base du 2d sans le visuel isométirque). L'objectif est préparer le terrain pour pouvoir afficher un diagramme avec une vue architecture infra : quelle est mon infrastructure en place ?"

**Builds on**: `specs/002-svg-resource-diagram` (the SVG diagram, today grouped by provider then by
module path) and `specs/003-diagram-change-details` (tooltips and change causes). This feature adds a
second way of grouping the same resources, by function and by network containment, as an
architecture drawing in the spirit of Cloudcraft, in flat 2D (no isometric rendering).

## Clarifications

### Session 2026-11-30

- Q: With no filter, which resources does the architecture view draw? -> A: The whole infrastructure
  described by the plan: changed resources with their status cues and unchanged resources drawn
  muted, so the view answers "what is my infrastructure?" while changes stay the visual focus.
- Q: When a resource references several subnets, in which container is it drawn? -> A: If all the
  referenced subnets belong to the same network, directly in that network's container (outside the
  subnets), with an arrow to each subnet; with a single referenced subnet, inside that subnet.
- Q: Is a resource linked to a subnet only through an intermediate resource (for example an Azure
  VM through its network interface) placed in that subnet? -> A: Yes, through one intermediate
  resource only: it is drawn in the same container as that intermediate, which stays drawn in the
  subnet as well.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - See the infrastructure as an architecture, not as a module tree (Priority: P1)

A developer or an ops engineer has a plan file and wants to answer "what is my infrastructure?"
at a glance. Today the diagram groups resources by provider and by Terraform module, which
mirrors how the code is organised but not how the infrastructure is built: two subnets of the
same network can sit in different modules, and a database sits next to a firewall rule. In the
architecture view, resources are grouped the way an engineer would sketch them on a whiteboard:
a network contains its subnets, subnets contain the compute and data resources placed in them,
and resources that live outside any network are gathered by function (for example storage,
security and identity, messaging, observability).

**Why this priority**: This is the whole point of the request. Without a grouping that reflects
the architecture, the diagram remains a code-structure picture and cannot become an
infrastructure overview. It is the smallest slice that delivers value on its own.

**Independent Test**: Run the tool on a plan containing a network, two subnets, compute and
database resources attached to those subnets, a bucket, an identity role and a queue, ask for the
architecture view, open the image, and check that the subnets appear inside their network, the
attached resources inside their subnet, and the other resources in a functional group each.

**Acceptance Scenarios**:

1. **Given** a plan with a network, subnets that reference the network and resources that
   reference a subnet, **When** the architecture view is produced, **Then** each subnet is drawn
   inside its network container and each resource that references a subnet is drawn inside that
   subnet container.
2. **Given** a plan with resources that belong to no network (storage, identity, messaging,
   monitoring, DNS, container registry), **When** the architecture view is produced, **Then**
   each is drawn in a labeled functional group matching its kind, outside the network containers,
   and a group with no resource is not drawn.
3. **Given** resources defined in several Terraform modules but belonging to the same network,
   **When** the architecture view is produced, **Then** they are drawn together under that
   network regardless of their module, and the module of each resource stays visible to the
   reader (for example in its tooltip).
4. **Given** the same plan and the same options, **When** the tool is run twice, **Then** both
   outputs are byte-for-byte identical.
5. **Given** a plan with resources from several providers, **When** the architecture view is
   produced, **Then** the provider remains recognizable for each resource (icon and label) even
   though the provider is no longer the top-level container.
6. **Given** a resource that references several subnets of the same network (for example a load
   balancer), **When** the architecture view is produced, **Then** it is drawn exactly once,
   directly in the network container and outside the subnets, with an arrow to each referenced
   subnet; a resource that references a single subnet is drawn inside that subnet.
7. **Given** a resource that references subnets of different networks, **When** the architecture
   view is produced, **Then** it is drawn exactly once, in the network that comes first in
   alphabetical order of address, with an arrow to every referenced subnet.

---

### User Story 2 - Choose the view without losing the existing one (Priority: P2)

A user who relies on the current provider and module diagram keeps getting exactly that image
unless they ask otherwise. A user who wants the architecture drawing selects it explicitly, from
the command line, from the configuration file or from the environment, like the other options.

**Why this priority**: Both views answer different questions (where is it in my code, what does
it look like in production), and existing users and pipelines must not see their diagrams change.

**Independent Test**: Produce the diagram on the same plan with no view option and with the
architecture view; check that the first is identical to what the tool produced before this
feature and the second differs only in grouping.

**Acceptance Scenarios**:

1. **Given** no view option, **When** the `svg` output is produced, **Then** the image is
   identical to the one produced before this feature, for the whole existing test and example
   corpus.
2. **Given** the architecture view requested, **When** the `svg` output is produced, **Then** the
   image shows the architecture grouping. With a type or an action filter, the same resources,
   statuses and relations are drawn as in the default view for the same filters; with no filter,
   the architecture view also draws the unchanged resources (see User Story 3).
3. **Given** an unknown view value, **When** the tool starts, **Then** it stops with an
   actionable message that lists the accepted values.
4. **Given** the architecture view requested with a format other than `svg`, **When** the report
   is produced, **Then** the option is ignored without failing, and a notice is written to the
   error output only in verbose mode, as for the icon directory.

---

### User Story 3 - Keep change status, causes and relations in the architecture view (Priority: P2)

The reviewer still wants to know what the plan does. In the architecture view every resource
keeps its change status cues (color, symbol, border style), the tooltip with the full address and
the cause of an update or a replacement, and the arrows between dependent resources. The type and
action filters keep working.

**Why this priority**: An architecture picture without change information would be a regression
for the main use of the tool (reviewing a plan). It reuses what exists, so the effort is
small once the grouping exists.

**Independent Test**: On a plan mixing the five statuses, produce both views and check that every
resource has the same status cues and tooltip content in both, and that the filters select the
same resources in both.

**Acceptance Scenarios**:

1. **Given** a resource to create, update, delete or replace, **When** the architecture view is
   produced, **Then** it carries the same status cues and the same tooltip content as in the
   default view.
2. **Given** a plan with changed and unchanged resources and no filter, **When** the architecture
   view is produced, **Then** every resource of the plan appears exactly once, the unchanged ones
   drawn muted as in the default view, and the legend still explains the status cues.
3. **Given** a type or an action filter, **When** the architecture view is produced, **Then** only
   the selected resources are drawn, and a container that would be empty after filtering is not
   drawn.
4. **Given** a filtered diagram where a selected resource sits in a network that is not selected,
   **When** the architecture view is produced, **Then** the resource is still drawn in a container
   that identifies that network and subnet by name, so its position keeps its meaning.
5. **Given** dependencies between resources, **When** the architecture view is produced, **Then**
   arrows are drawn for them as in the default view, including across containers, and remain
   readable.

---

### User Story 4 - Place every resource predictably, even when it matches no known pattern (Priority: P3)

Plans contain resource types the tool does not recognize, plans without relation information, and
providers other than the main clouds. In the architecture view such resources are still drawn,
placed by a predictable fallback instead of failing or disappearing.

**Why this priority**: It makes the view safe for any plan the tool accepts today, but the main
clouds and the common patterns bring most of the value first.

**Independent Test**: Produce the architecture view on a plan with an unknown provider, an
unknown type, no relation information and a plan with no change, and check that the output is
valid and every resource appears once.

**Acceptance Scenarios**:

1. **Given** a resource of an unknown provider or type, **When** the architecture view is
   produced, **Then** it is drawn with the generic icon in a group named for its general category
   when one can be guessed, and otherwise in an "other" group.
2. **Given** a plan with no information about relations between resources, **When** the
   architecture view is produced, **Then** resources are grouped by function only, without
   network containment and without arrows, and the image is valid.
3. **Given** a plan with nothing to show, **When** the architecture view is produced, **Then** a
   valid image with the same explicit message as the default view is produced, with a success
   exit status.
4. **Given** references that form a cycle, **When** the architecture view is produced, **Then**
   the image is still produced without failure or endless processing.

---

### Edge Cases

- A virtual machine that references a network interface which references a subnet is drawn in
  that subnet; a DNS record that references a load balancer is not drawn in the network because of
  that reference, since a load balancer is not an attachment kind.
- A network or subnet that exists in the plan but contains no drawn resource is still drawn (it is
  the skeleton of the architecture), unless a filter excluded it.
- Resources repeated by count or key are drawn individually, each with its own status. The plan
  configuration does not say which instance of a repeated subnet is referenced, so a resource that
  references a repeated subnet is treated as referencing several subnets of one network: it is
  drawn directly in the network container (FR-007), with an arrow to each instance.
- With a filter, a resource that references a network resource that is not selected is drawn in a
  container carrying the network name as muted context (FR-011).
- Data sources (read actions) are not drawn, consistently with the other formats and the default
  view, even though the whole infrastructure is drawn.
- Resources of different providers in the same plan produce separate network trees; no cross-cloud
  containment is invented.
- A resource to delete has no relation information (as in the default view); it is therefore
  placed in a functional group and not inside a network container, which is stated in the
  documentation.
- Very large groups (several dozen resources of the same function) stay readable: the group grows
  and wraps instead of overlapping.
- Names of groups and containers are escaped like any other text of the image.
- Plans of Terraform and OpenTofu are both in scope; the input contract is unchanged.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The tool MUST offer an architecture view of the `svg` diagram, selectable from the
  command line, the configuration file and the environment, like the existing options.
- **FR-002**: Without an explicit selection the `svg` output MUST remain identical to its output
  before this feature; the existing formats MUST NOT change either.
- **FR-003**: In the architecture view, resources of a network kind MUST be drawn as containers,
  and subnets MUST be drawn inside the network they reference.
- **FR-004**: In the architecture view, a resource that references a subnet MUST be drawn inside
  that subnet's container; a resource that references a network but no subnet MUST be drawn
  directly inside the network's container.
- **FR-004a**: A resource that references no subnet and no network directly, but references one
  intermediate resource of a documented list of attachment kinds (for example a network interface
  or a database subnet group) that is itself drawn in a subnet or network container, MUST be drawn
  in that same container. Only one level of intermediate is followed, and a direct reference to a
  subnet or network always takes precedence. A resource that references any other kind of resource
  is not placed in a network container because of that reference.
- **FR-005**: A resource that belongs to no network MUST be drawn in a functional group chosen from
  a fixed, documented list of kinds (at least: compute, data, storage, security and identity,
  messaging, observability, edge and DNS, other). A group with no resource MUST NOT be drawn.
- **FR-006**: The kind of a resource MUST be derived from its resource type, using the same
  knowledge that selects its icon, with an "other" fallback; an unknown type MUST NOT cause an
  error.
- **FR-007**: Each resource MUST be drawn exactly once. A resource that references one subnet is
  drawn inside it. A resource that references several subnets of the same network is drawn
  directly in that network's container, outside the subnets. A resource that references subnets of
  different networks is drawn in the network that comes first in alphabetical order of address.
  In every case the relations to the referenced subnets MUST remain visible as arrows.
- **FR-008**: The Terraform module of a resource MUST NOT decide its container in the architecture
  view but MUST remain available to the reader on the resource, and so MUST its provider.
- **FR-009**: Every resource MUST keep the same status cues (color, symbol, border style), the same
  icon and the same tooltip content as in the default view.
- **FR-010**: The type and action filters and the arrows between dependent resources MUST behave
  as in the default view (a filter selects exactly the matching resources and adds no dependency
  context); containers left empty by a filter MUST NOT be drawn, except as required by FR-011.
  An arrow that only repeats containment (from a resource to the container that holds it) is not
  drawn. A reference that crosses a module boundary is resolved to the resource that produces the
  referenced value when the plan allows it, and dropped otherwise; no arrow ends at a module,
  because this view has no module containers.
- **FR-011**: When a drawn resource sits in a network or subnet that is not drawn itself, that
  container MUST still be identified by name so that the position of the resource stays
  meaningful.
- **FR-012**: The layout MUST be automatic, readable and deterministic: the image size is computed
  from its content, containers and groups never overlap, ordering ties are broken
  alphabetically, and cycles are handled without failure.
- **FR-013**: The grouping decision MUST be independent of how the image is drawn, so that another
  rendering (for example an isometric one) can reuse the same grouping later without redoing it.
- **FR-014**: With the architecture view requested and a format other than `svg`, the option MUST
  be ignored without failing, and a notice MUST be written to the error output only in verbose
  mode. An unknown view value MUST stop the tool with a message that lists the accepted values.
- **FR-015**: The image MUST NOT contain any value that the default view would not contain; the
  sensitivity rules of `specs/003-diagram-change-details` apply unchanged, and all text is
  escaped.
- **FR-016**: A plan with nothing to show MUST produce a valid image with an explicit message and a
  success exit status, in the architecture view as in the default view.
- **FR-017**: With no type or action filter, the architecture view MUST draw the whole
  infrastructure described by the plan: every resource to create, update, delete or replace, and
  every unchanged resource, drawn muted, each exactly once. Data sources MUST NOT be drawn. This
  differs from the default view, which hides unchanged resources unless they are dependency
  context.
- **FR-018**: The documentation MUST describe the architecture view, how to select it, the
  grouping rules (containment, functional groups, tie-break rule), their limits and the
  difference with the default view, and the `-h` helper output MUST be regenerated.
- **FR-019**: The tool MUST keep working offline and read everything from the plan file, as today.

### Key Entities

- **View**: A named way of grouping the same drawn resources. Two exist after this feature: the
  default provider-and-module view and the architecture view.
- **Network container**: A network resource (virtual network, VPC, VNet, equivalent) drawn as a
  container for the subnets and resources that belong to it.
- **Subnet container**: A subnet resource drawn inside its network and containing the resources
  attached to it.
- **Functional group**: A labeled area gathering the resources of one function (compute, data,
  storage, security and identity, messaging, observability, edge and DNS, other) that sit outside
  any network.
- **Resource kind**: The function of a resource type, derived from its type and shared with the
  icon selection; it decides the functional group.
- **Attachment**: A resource kind (network interface, database subnet group and similar) that
  links another resource to a subnet or network, and lets that resource be placed in the same
  container (FR-004a).
- **Placement rule**: The deterministic rule of FR-007 that picks the single container of a
  resource when several qualify.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On a plan with one network, several subnets and resources attached to them, a
  reviewer states from the image alone which subnet and network each resource belongs to, with no
  mistake.
- **SC-002**: A reviewer finds the functional group or the network of a given resource in under 10
  seconds for a plan of up to 50 resources.
- **SC-003**: 100% of the resources selected by the filters appear exactly once in the image, and
  none that the filters exclude; with no filter, 100% of the resources of the plan appear exactly
  once.
- **SC-004**: Two runs on the same plan and the same options produce identical output in 100% of
  cases.
- **SC-005**: Every plan accepted today by the other formats produces a valid image in the
  architecture view, including unknown providers, unknown types, no relations, cycles and no
  changes.
- **SC-006**: Without an explicit selection, the output is unchanged for the whole existing test
  and example corpus.
- **SC-007**: A plan of 300 resources is turned into an image in under 2 seconds on a standard
  developer machine, as in the default view.
- **SC-008**: On a reference set of representative AWS, Azure and GCP plans, at least 90% of the
  resources of a recognized type land in a group that a reviewer judges appropriate (network
  tree for networking, matching functional group otherwise).

## Assumptions

- The architecture view is opt-in: the provider-and-module view stays the default, so existing
  diagrams and pipelines do not change (see FR-002); making the architecture view the default is a
  later decision.
- Containment is deduced only from the relations already available in the plan (references and
  explicit dependencies); no new input is needed and no cloud API is called. Types are recognized
  from the same tables as icons, extended where needed for the main AWS, Azure, GCP and Kubernetes
  network resources.
- The first version covers network containment for the main clouds (AWS VPC and subnet, Azure
  virtual network and subnet, GCP network and subnetwork) and functional grouping for every
  provider; further container kinds (availability zone, cluster, resource group, namespace) are
  possible later and out of scope here.
- The plan configuration is the only source of relations. References are followed through module
  inputs and module outputs; relations that go through `locals` are not resolved in this version.
- The placement rule of FR-007 is documented and applied everywhere; arrows carry the other
  relations.
- Resources to delete carry no relation information (as stated for the default view), so they
  appear in functional groups rather than in network containers.
- Unchanged resources are drawn muted, like any context resource, so that the changes stay the
  visual focus of a full-infrastructure picture. The plan is assumed to describe the managed
  resources; resources absent from the plan cannot be drawn.
- The result is flat 2D; isometric rendering, PNG export, hand-placed layout and interactive
  editing are out of scope for this feature.
- A drawing "like Cloudcraft" is read as: nested containers for networks and subnets, resources
  as icon blocks inside them, arrows for dependencies; it does not mean reproducing Cloudcraft's
  visual identity or file format.
