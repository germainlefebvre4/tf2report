# Feature Specification: Isometric Cloudcraft-style Diagram

**Feature Branch**: `feat/2d-isometric-cloudcraft`

**Created**: 2026-12-04

**Status**: Draft

**Input**: User description: "Permettre de générer des diagrammes au format 2D-isométriques dans le même style que CloudCraft. Le diagramme doit être et rester lisible. Tu peux t'inspirer ou reprendre les icônes de CloudCraft dans un premier temps. On doit également pouvoir configurer les options de rendu telles que l'affichage de la grille, l'épaisseur des flèches, la taille de l'image générée, etc (comme les options proposées dans CloudCraft). Challenge moi sur le sujet."

**Builds on**: `specs/002-svg-resource-diagram` (SVG diagram, icons, `--icons-dir`),
`specs/003-diagram-change-details` (status cues, tooltips) and `specs/004-architecture-view-grouping`
(grouping by network, subnet and function). This feature adds a third way to *draw* the same
architecture: an isometric rendering in the spirit of Cloudcraft. It does not change what is grouped
or selected, only how it is drawn.

## Clarifications

### Session 2026-12-04

- Q: Where do the isometric icons come from? -> A: tf2report draws its own isometric blocks and
  places the existing official provider icons on them; no Cloudcraft artwork is embedded.
- Q: On which view is the isometric rendering available? -> A: The architecture view only.
- Q: What happens when a plan is too large to stay readable? -> A: It is drawn in full on a larger
  image, with a warning that suggests the filters or the flat view.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Get an isometric picture of my infrastructure (Priority: P1)

A developer or an ops engineer has a plan file and wants the kind of picture they would put in an
architecture document or a pull request: the network as a slab lying on a floor, subnets as smaller
slabs on top of it, and each resource as a small isometric block carrying its cloud service icon and
its name, with arrows showing the dependencies. They ask for the isometric rendering and get one
image they can open in a browser or paste into a document.

**Why this priority**: This is the request itself. Without a correct isometric drawing of the
existing architecture grouping there is nothing to configure or to keep readable.

**Independent Test**: Run the tool on a plan with a network, two subnets, compute and database
resources in them, a bucket, an identity role and a queue, ask for the isometric rendering, open the
image and check that containers look like slabs, resources like blocks standing on their container,
and that every resource shows its icon, its name and its change status.

**Acceptance Scenarios**:

1. **Given** a plan with a network, subnets and resources placed in them, **When** the isometric
   rendering is produced, **Then** the network is drawn as a slab, each subnet as a slab nested
   inside it, and each resource as a block standing on the slab of the container the architecture
   view would place it in.
2. **Given** resources that belong to no network, **When** the isometric rendering is produced,
   **Then** each functional group is drawn as its own labeled slab outside the networks.
3. **Given** a resource of any change status, **When** the isometric rendering is produced,
   **Then** the resource keeps the same status cues as the flat views (color, symbol, border
   style, muted when unchanged) and the same tooltip content.
4. **Given** dependencies between resources, **When** the isometric rendering is produced,
   **Then** each dependency is drawn as an arrow between the two blocks, following the isometric
   axes, and an arrow only repeating containment is not drawn.
5. **Given** the same plan and the same options, **When** the tool is run twice, **Then** both
   outputs are byte-for-byte identical.
6. **Given** a plan with nothing to show, **When** the isometric rendering is produced, **Then**
   a valid image with an explicit message and a success exit status is produced.

---

### User Story 2 - Stay readable, whatever the size of the plan (Priority: P1)

The reader must be able to read every label, recognize every icon and follow every arrow without
zooming blindly or guessing. Isometric drawings are naturally prone to occlusion (a tall block hides
what is behind it), to crossing arrows and to tiny text when many resources are drawn. The rendering
must be designed so that readability is a property of the output, not a hope.

**Why this priority**: The user stated it as a hard constraint ("doit être et rester lisible"). An
isometric image that looks like Cloudcraft but cannot be read is worse than the flat view.

**Independent Test**: Produce the isometric rendering on a small plan (about 10 resources), a medium
plan (about 50) and a large plan (about 200) and check, on each image, the readability rules below.

**Acceptance Scenarios**:

1. **Given** any plan, **When** the isometric rendering is produced, **Then** no block, label or
   icon hides another block, label or icon: the depth order is correct and blocks are never tall
   enough to cover a neighbor's label.
2. **Given** any plan, **When** the image is displayed at its default size, **Then** every label is
   drawn at no less than the documented minimum text size.
3. **Given** a plan whose resources are numerous, **When** the isometric rendering is produced,
   **Then** every resource is drawn and the image grows rather than shrinking text and blocks under
   the readable minimum; no resource is hidden, merged or dropped.
3a. **Given** a plan so large that the image exceeds the documented comfortable size, **When** the
   isometric rendering is produced, **Then** the image is still produced and a warning on the error
   output suggests the filters or the flat view.
4. **Given** dependencies, **When** the isometric rendering is produced, **Then** arrows never run
   across a label, and the number of arrow crossings on each reference plan does not exceed a
   ceiling recorded in the tests, which is set once the layout is built and is only ever lowered.
5. **Given** a requested image size that would push text under the readable minimum, **When** the
   isometric rendering is produced, **Then** the tool still produces the image, never distorts it
   (the proportions are kept) and tells the user, on the error output, that the text is below the
   readable size.
6. **Given** a plan with unknown resource types or providers, **When** the isometric rendering is
   produced, **Then** each such resource is drawn with a generic block and stays readable.

---

### User Story 3 - Tune the rendering the way Cloudcraft does (Priority: P2)

The user wants to adapt the image to its destination: a document, a slide, a wiki, a dark-mode
page. They set rendering options, as they would in Cloudcraft: whether the floor grid is shown, how
thick the arrows are, how large the image is, whether labels are shown, and which background is
used. Every option has a sensible default so that the user who sets nothing gets a good image.

**Why this priority**: It is explicitly requested, but the feature is useful with defaults alone.

**Independent Test**: Produce the rendering once with the defaults, then once per option with a
non-default value, and check that only the matching aspect of the image changes.

**Acceptance Scenarios**:

1. **Given** the grid option set to shown or hidden, **When** the rendering is produced, **Then**
   the isometric floor grid is drawn or not drawn, and nothing else changes.
2. **Given** an arrow thickness within the documented range, **When** the rendering is produced,
   **Then** the arrows use that thickness and their heads and the labels stay proportionate and
   readable.
3. **Given** an image width, a height, or both, **When** the rendering is produced, **Then** the
   image has that size, the drawing is scaled to fit while keeping its proportions, and a size
   given on one side only keeps the proportions of the drawing on the other.
4. **Given** the labels option set to hidden, **When** the rendering is produced, **Then** resource
   labels are not drawn and the name of each resource remains available in its tooltip.
5. **Given** a background option (transparent, light or dark), **When** the rendering is produced,
   **Then** the image uses it and the text, arrows and status cues keep a readable contrast on it.
6. **Given** an option value outside its documented range or an unknown value, **When** the tool
   starts, **Then** it stops with a message that lists the accepted values, before reading the plan.
7. **Given** options set in the configuration file, in the environment and on the command line,
   **When** the tool starts, **Then** the existing precedence applies (command line over
   environment over file over defaults).

---

### User Story 4 - Recognize resources by isometric service icons (Priority: P2)

Each block shows the icon of its cloud service, as the flat views do, and the icon looks at home in
an isometric scene. The user can still provide their own icons.

**Why this priority**: Icons are what make a Cloudcraft picture readable at a glance, but the
rendering is usable with the existing icons placed on the blocks.

**Independent Test**: Produce the rendering on a plan with AWS, Azure, GCP and Kubernetes resources
and a resource of an unknown type, and check which icon each block shows.

**Acceptance Scenarios**:

1. **Given** a resource of a known service, **When** the rendering is produced, **Then** its block
   shows the icon of that service family, chosen by the same family chain as in the flat views.
2. **Given** a resource of an unknown type, **When** the rendering is produced, **Then** its block
   shows a generic icon and no error occurs.
3. **Given** a directory of user icons, **When** the rendering is produced, **Then** the user icons
   win over the built-in ones for the families they match, with the same validation rules as the
   flat views (active content is rejected).
4. **Given** an icon used by many resources, **When** the rendering is produced, **Then** its
   content is included once in the image and reused.
5. **Given** the isometric rendering, **When** it is produced, **Then** the blocks (volume, faces,
   shading) are drawn by tf2report itself and the service icon is the existing official provider icon
   placed on the block; no Cloudcraft artwork is embedded, and every shipped icon carries the
   attribution and licence stated in a notice.

---

### User Story 5 - Keep the flat views and every other format unchanged (Priority: P2)

A user or a CI pipeline that does not ask for the isometric rendering sees no change at all.

**Why this priority**: Existing outputs are a contract (constitution, principle III).

**Independent Test**: Produce every existing output on the existing example plans before and after
the change, with the same options, and compare them byte for byte.

**Acceptance Scenarios**:

1. **Given** no isometric option, **When** any format is produced, **Then** the output is
   byte-for-byte identical to the output before this feature.
2. **Given** valid isometric rendering options and a format other than `svg`, **When** the tool runs,
   **Then** they are ignored without failing, with a notice on the error output in verbose mode only;
   an invalid option value still stops the tool with the message of FR-013.
3. **Given** the isometric rendering and the architecture view, **When** the tool runs, **Then** the
   isometric image is produced; if no view is given, the isometric rendering uses the architecture
   view.
4. **Given** the isometric rendering and the modules view requested explicitly, **When** the tool
   starts, **Then** it stops before reading the plan with a message saying that the isometric
   rendering is available on the architecture view only.
5. **Given** isometric rendering options and the flat rendering, **When** the tool runs, **Then** the
   options are ignored without failing, with a notice on the error output in verbose mode only.

---

### Edge Cases

- A plan with a single resource and no container: drawn as one block on a floor, with a readable image.
- A very large plan (hundreds of resources): every resource is still drawn, on an image large
  enough to respect the readability rules, and a warning on the error output suggests the type and
  action filters or the flat view when the image exceeds the documented comfortable size.
- Many resources in one subnet: the slab grows so that blocks neither overlap nor stack on each other.
- A very long resource name or a name made only of special characters: the label is shortened
  readably, the full name stays in the tooltip, and the image stays well formed.
- A resource, container, option or icon file containing characters that are special in the image
  format: all text is escaped.
- Dependency cycles and arrows between blocks far apart: handled without failure or endless processing.
- A requested image size far from the proportions of the drawing: the drawing is fitted and centered,
  never stretched.
- Filters that leave a container empty: it is not drawn, except for the placeholder rule of the
  architecture view.
- The consumer displays the image without script support (a document, a pull request comment): the
  image is still complete and readable, since tooltips are an addition, not the only carrier of information.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The tool MUST offer an isometric rendering of the `svg` diagram, selectable from the
  command line and from the configuration file, and the flat rendering MUST remain the default.
  The isometric rendering is available on the architecture view only: without an explicit view it
  uses the architecture view, and with the modules view requested explicitly the tool MUST stop
  before reading the plan with a message naming the supported view.
- **FR-002**: Without an explicit selection, every output of every format MUST be identical to its
  output before this feature.
- **FR-003**: The isometric rendering MUST reuse the grouping, the resource selection, the edges and
  the status information of the existing views, without recomputing them: the same plan and filters
  MUST draw the same resources in the same containers as the flat rendering of the same view.
- **FR-004**: Containers (networks, subnets, functional groups) MUST be drawn as nested slabs lying
  on a floor, and each resource as a block standing on the slab of its container.
- **FR-005**: Each block MUST show the icon of its service family, its name and its status cues
  (color, symbol, border style, muted when unchanged), identical in meaning to the flat views.
- **FR-006**: Tooltips and change details MUST carry the same content and obey the same
  sensitivity rules as in `specs/003-diagram-change-details`; the image MUST NOT contain any value
  that the flat rendering would not contain.
- **FR-007**: Dependencies MUST be drawn as arrows between blocks, following the isometric axes,
  with an arrow head showing the direction, and with the type and action filter behavior of the flat views.
- **FR-008**: The rendering MUST be readable, defined by these testable rules: no block, label or
  icon overlaps or hides another; labels never run under the documented minimum text size at the
  default image size; arrows never cross a label; the image proportions are never distorted.
- **FR-009**: The image size MUST be computed from the content by default, so that readability
  rules hold without any option.
- **FR-010**: The user MUST be able to configure at least: display of the floor grid; arrow
  thickness; image width and height; display of labels; background (transparent, light, dark).
  Each option MUST have a documented default, a documented range or list of accepted values, and
  an effect limited to its own aspect of the image.
- **FR-011**: An image size given on one side only MUST derive the other side from the drawing's
  proportions; a size given on both sides MUST fit and center the drawing without stretching it.
- **FR-012**: When the requested image size would make text
  fall under the readable minimum (arrow thickness does not change text size), the tool MUST still produce the image and MUST write a warning
  on the error output saying which rule is broken and how to fix it.
- **FR-013**: An unknown or out-of-range option value MUST stop the tool before it reads the plan,
  whatever the format and the style, with a message that lists the accepted values.
- **FR-014**: The options MUST follow the existing configuration precedence: command line over
  environment variables over configuration file over defaults.
- **FR-015**: Icons MUST follow the same chain as the flat views (user directory, then embedded
  service icon, then generic), with the same validation: user icons holding active content or
  external references are rejected and the built-in icon used instead. An icon used by several
  blocks MUST be included once.
- **FR-016**: Blocks and slabs MUST be drawn by the tool itself, with the existing official
  provider icons placed on them; the tool MUST NOT embed Cloudcraft artwork or any asset whose
  licence does not allow it. Every embedded icon MUST have a licence and attribution stated in a
  notice shipped with it.
- **FR-016a**: A plan too large to stay comfortable MUST still be drawn completely on a larger image:
  no resource is hidden, merged or dropped. When the image exceeds a documented comfortable size,
  the tool MUST write a warning on the error output suggesting the type and action filters or the
  flat view.
- **FR-017**: The output MUST be deterministic: same plan, same options, same bytes; ordering ties
  are broken alphabetically.
- **FR-018**: A plan with nothing to show MUST produce a valid image with an explicit message and a
  success exit status.
- **FR-019**: The image MUST remain complete and readable in a viewer that does not run script or
  show tooltips, and MUST carry an accessible title and description.
- **FR-020**: With a format other than `svg`, valid isometric options MUST be ignored without failing,
  and a notice MUST be written to the error output only in verbose mode. An invalid value still stops
  the tool (FR-013), as an invalid view does today.
- **FR-021**: The tool MUST keep working offline and read everything from the plan file and the
  optional local icon directory, as today; no network call and no external tool is needed.
- **FR-022**: The documentation (README, output formats page, CLI help) MUST describe the
  isometric rendering, every option with its default and range, the readability rules and the
  large-plan policy, and MUST provide a reference image built from a synthetic plan.

### Key Entities

- **Rendering style**: the way a scene is drawn (flat or isometric). Independent from the view
  (how resources are grouped) and from the format.
- **Render options**: the user-tunable aspects of an isometric image (grid, arrow thickness, image
  size, labels, background), with defaults and accepted ranges.
- **Slab**: the isometric drawing of a container (network, subnet, functional group), with a label
  and a position on the floor.
- **Block**: the isometric drawing of a resource, standing on a slab, with an icon, a name and
  status cues.
- **Block icon**: the picture shown on a block for a service family; either the existing built-in
  provider icon, a user-provided one or a generic one.
- **Readability rule**: a testable property of the image (no overlap, minimum text size, no arrow
  across a label, proportions kept).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On the reference plans (about 10, 50 and 200 resources), 100% of resources have an
  identifiable icon, a readable label and a visible status cue at the default image size.
- **SC-002**: On the reference plans, zero overlaps between blocks, labels and icons, and zero
  arrows crossing a label, are found by the automated geometry checks.
- **SC-003**: A reader unfamiliar with the project can name the network, the subnets and the
  resources of a 10-resource reference image, and say which resources change, in under 2 minutes.
- **SC-004**: Each rendering option, changed alone from its default, modifies only its own aspect
  of the image, verified for every option by comparing the two images.
- **SC-005**: With the same plan and options, 100 consecutive runs produce identical images.
- **SC-006**: Every existing output on every existing example plan is byte-for-byte unchanged when
  no isometric option is given.
- **SC-007**: A reference 50-resource image is produced in under 2 seconds on a standard laptop and
  stays under 2 MB.
- **SC-008**: Every embedded icon has a documented source and licence, and the test suite fails if
  one is added without a notice.

## Assumptions

- The isometric rendering is a *style* of the existing `svg` format, not a new format: it is
  selected with an option and combines with the filters, `--icons-dir` and `--show-values`.
- The output stays a static, self-contained SVG. Producing PNG or other raster formats is out of
  scope: it would need a rasterizer, against the offline, dependency-minimal constitution; users can
  convert the SVG with any tool, and the image size option serves that purpose.
- The `--icons-dir` user pack keeps its role: users may place their own icons, including ones they
  are licensed to use, without tf2report distributing them.
- The grouping of the architecture view is the basis of the isometric scene; no new grouping logic
  is created (this is the reuse anticipated by FR-013 of `specs/004-architecture-view-grouping`).
- "In the style of Cloudcraft" means the visual language (isometric projection of about 30 degrees, slabs for
  containers, small blocks with icons for resources, floor grid, labels floating above blocks,
  orthogonal arrows), not a pixel copy and not any editing capability.
- No interactivity beyond tooltips is expected (no pan, zoom or editing in the image).
- The option names, defaults and accepted ranges are set during planning; the list in FR-010 is the
  minimum, and further Cloudcraft-like options can be added later without changing this feature.
- Default colors and contrast follow the palette of the flat views so that status colors keep the
  same meaning.
- Existing example plans and fixtures contain synthetic data only; new fixtures follow the same rule.
