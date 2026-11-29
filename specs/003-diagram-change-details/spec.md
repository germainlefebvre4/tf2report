# Feature Specification: Diagram Change Details

**Feature Branch**: `feat/show-visual-diagram`

**Created**: 2026-11-27

**Status**: Draft

**Input**: User description: "Je souhaite faire apparaitre les noms complets des ressources et les informations qui ont provoqué la modification/recreate sur les diagrammes (en fonction de la sensibilité de l'information) dans un layout de type tooltip (si disponible selon le support). Conserver la lisibilité des diagrammes quant à la taille (notamment la largeur) des objets/blocs affichés"

**Builds on**: `specs/002-svg-resource-diagram` (the SVG diagram). This feature supersedes its rule
that the image never contains an attribute value (FR-017, SC-005): see FR-016 below.

## Clarifications

### Session 2026-11-27

- Q: What does a tooltip show by default for a modified resource? → A: Attribute names and cause
  only; values appear only when the user explicitly asks with a dedicated option.
- Q: Are secret-looking attribute names masked when the plan does not mark them sensitive? → A:
  Yes, masked by name pattern in addition to the plan's sensitivity marks.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read the full name and the cause of a change on hover (Priority: P1)

A reviewer looks at a diagram and wants to know, for a given resource, its complete name and why
it is being updated or replaced, without leaving the image and without the boxes becoming wider.
When they hover (or focus) a resource, a tooltip shows the complete address and the cause of the
change: the names of the attributes that change, and for a replacement the attributes that force
it and the reason in plain words.

**Why this priority**: the visible box has to stay short, so long names are cut and the cause of
a change is invisible. Names and causes are the main thing a reviewer needs to judge a plan, and
they carry no attribute value, so this story is useful and safe on its own.

**Independent Test**: produce a diagram from a plan with an updated resource, a replaced resource
with a forced-replacement attribute, a created resource and a resource with a very long name;
open it in a browser and hover each resource; check the tooltip contents and that box sizes did
not change.

**Acceptance Scenarios**:

1. **Given** a resource whose displayed name is cut with an ellipsis, **When** the reviewer hovers
   it, **Then** the tooltip shows its complete, untruncated address.
2. **Given** a resource to update, **When** the reviewer hovers it, **Then** the tooltip lists the
   names of the attributes whose values change, with nested attributes shown by their full path.
3. **Given** a resource to replace, **When** the reviewer hovers it, **Then** the tooltip says
   that it is replaced, lists the attributes that force the replacement when the plan provides
   them, and states the reason in plain words (for example the resource was tainted, the change
   cannot be applied in place, or the replacement was requested).
4. **Given** a resource to create or to delete, **When** the reviewer hovers it, **Then** the
   tooltip shows its complete address and its status, and does not list attributes.
5. **Given** a provider or module container, **When** the reviewer hovers its label, **Then** the
   tooltip shows its complete label even if the visible label is cut.
6. **Given** any plan, **When** the diagram is produced with and without this feature's details,
   **Then** every box keeps the same width, height and position, and the visible labels are the
   same.

---

### User Story 2 - See the values that changed, according to their sensitivity (Priority: P2)

The reviewer also wants to see what changed, not only which attribute: the previous and the new
value. The tool shows values only when it is safe and when the user asked for it, and never
shows a value that the plan marks as sensitive or that looks like a secret.

**Why this priority**: values make the cause concrete (for example an instance size going from
small to large) but they may reveal confidential data in an image that gets shared, so they come
after the safe names-only story and follow an explicit policy.

**Independent Test**: produce diagrams from a plan with plain, sensitive and secret-looking
attributes, with and without the option that shows values, and search each image for every value
of the plan.

**Acceptance Scenarios**:

1. **Given** the option that shows values is not used, **When** the diagram is produced, **Then**
   no attribute value appears anywhere in the image (values are hidden by default).
2. **Given** the option that shows values is used and an attribute is plain, **When** the
   reviewer hovers the resource, **Then** the tooltip shows the previous value and the new value
   of that attribute.
3. **Given** an attribute that the plan marks as sensitive (before or after), **When** the
   diagram is produced with any option, **Then** its name appears with a "sensitive" marker and
   neither its previous nor its new value appears anywhere in the image.
4. **Given** an attribute whose new value is not known until the change is applied, **When** the
   reviewer hovers the resource, **Then** the tooltip shows "known after apply" in place of a
   value.
5. **Given** an attribute whose name looks like a secret (for example password, token, key,
   secret) that the plan does not mark as sensitive, **When** the diagram is produced with the
   option that shows values, **Then** its value is masked like a sensitive one, even though the
   plan does not mark it as sensitive.
6. **Given** an attribute whose value is long, multiline or structured (list or object),
   **When** it is displayed, **Then** it is shown on one line, shortened to a fixed length with
   an ellipsis, and a structured value is summarized instead of expanded.

---

### User Story 3 - Keep the diagram readable and usable on every medium (Priority: P3)

The details live in tooltips so that the visible diagram stays as compact and legible as before,
and the diagram remains fully usable where tooltips do not exist (printed, converted to a
picture, embedded as an image in a chat or a wiki).

**Why this priority**: it constrains stories 1 and 2 rather than adding a capability, but it is
what the request insists on (width and readability of the blocks), so it needs its own checks.

**Independent Test**: open the same diagram in a browser, as an embedded image and printed; check
that the visible content is identical and complete in each, and that tooltips only appear where
the medium supports them.

**Acceptance Scenarios**:

1. **Given** a viewer that does not display tooltips, **When** the diagram is opened, **Then**
   the statuses, labels, arrows, icons and legend are all present and nothing needed to read
   the diagram is available only in a tooltip.
2. **Given** a resource with many changed attributes, **When** the reviewer hovers it, **Then**
   the tooltip lists a fixed maximum number of attributes followed by "and N more", and its
   total length stays below a fixed bound.
3. **Given** a plan of several hundred resources, **When** the diagram is produced with the
   details, **Then** it is produced in a reasonable time and every tooltip stays within the
   bound, so the file size stays proportional to the number of resources.
4. **Given** a user who navigates with the keyboard or a screen reader, **When** a resource
   receives focus, **Then** the same text is available as the accessible name of the resource,
   where the medium supports it.

---

### Edge Cases

- A resource has dozens of changed attributes: the tooltip lists the first ones in a stable
  order and ends with the count of the others.
- An attribute value contains characters that are special in SVG, line breaks or control
  characters: the image stays well-formed and the value is shown on one line.
- A value is very long (a certificate, a policy document): it is shortened, never copied in full.
- An attribute is added or removed rather than changed (present only before or only after): it is
  listed with a "added" or "removed" wording, and its value follows the same sensitivity rules.
- A replaced resource carries no information about the attributes that force the replacement:
  the tooltip states that the plan gives no reason, and does not invent one.
- The whole resource is marked sensitive: only the names and the "sensitive" marker appear. Until
  the plan parser accepts a boolean sensitivity mark (Known Gap of spec 001), this case is verified
  at unit level only.
- A resource instance of a repeated resource (count or key): each instance has its own tooltip
  with its own complete address.
- Dependency context resources (unchanged, drawn muted): the tooltip shows the complete address
  and the status only.
- A plan from an older format version has no sensitivity marks or no reason: the diagram is
  still produced, details that the plan cannot provide are simply left out, and masking by
  name still applies.
- Two attributes with the same name at different depths are distinguished by their full path.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every drawn resource MUST expose its complete, untruncated address in a tooltip,
  and every provider or module container MUST expose its complete label.
- **FR-002**: For a resource to update, the tooltip MUST list the attributes whose values change,
  by full path, in a stable alphabetical order, with "added" or "removed" for an attribute that
  exists on one side only.
- **FR-003**: For a resource to replace, the tooltip MUST state that it is replaced, list the
  attributes that force the replacement when the plan provides them, and state the reason in plain
  words when the plan provides one; when it provides neither, the tooltip MUST say so.
- **FR-004**: For a resource to create or to delete, and for an unchanged context resource, the
  tooltip MUST show the complete address and the status only, without attribute details.
- **FR-005**: An attribute that the plan marks as sensitive, before or after, MUST appear by name
  with a "sensitive" marker and MUST NOT have its previous or new value anywhere in the image,
  whatever the options.
- **FR-006**: Attribute values (previous and new) MUST be shown only according to the value
  policy of FR-007 to FR-009, and only for attributes that are neither marked sensitive nor masked.
- **FR-007**: The default value policy is that no attribute value is shown: values of
  non-sensitive attributes appear only when the user explicitly asks for them with a dedicated
  option.
- **FR-008**: A new value that is only known after the change is applied MUST be shown as "known
  after apply" and never as a value.
- **FR-009**: The values of attributes whose names look like secrets MUST be masked when values
  are shown, in addition to the sensitivity marks of the plan and even when the plan does not mark
  them sensitive. A name that looks like a secret may be masked wrongly; this is the accepted side
  of the error.
- **FR-010**: A displayed value MUST be written on one line, shortened to a fixed maximum length
  with an ellipsis, and a structured value (list, object) MUST be summarized, not expanded.
- **FR-011**: A tooltip MUST list at most a fixed number of attributes, followed by the count of
  the remaining ones, and its total length MUST stay below a fixed bound, except that the complete
  address of the resource is never cut (FR-001 wins): in that case no attribute is listed and the
  tooltip says how many are not shown.
- **FR-012**: The size and the position of every box and every visible label MUST be unchanged by
  this feature: the details live only in tooltips and never widen a block.
- **FR-013**: The details MUST be plain text: no script, no event handler, no external resource,
  no content that executes, and all text MUST be escaped so that arbitrary names and values cannot
  break the image or inject content.
- **FR-014**: Where the medium shows no tooltip, the diagram MUST remain complete and readable:
  nothing needed to understand statuses, structure, arrows or the legend may exist only in a
  tooltip.
- **FR-015**: The text of a tooltip MUST also be available as the accessible name of the resource
  where the medium supports it.
- **FR-016**: This feature supersedes the rule of the SVG diagram (spec 002 FR-017 and SC-005)
  that the image contains no attribute value: from now on the image MAY contain attribute names,
  causes and, under FR-006, non-sensitive values; it MUST NEVER contain a value marked sensitive
  or masked. The safety tests and the documentation of the SVG format MUST be updated accordingly.
- **FR-017**: The output MUST remain deterministic: same plan and same options give identical
  bytes.
- **FR-018**: The existing formats (markdown, text, json) and the filters MUST behave as before;
  filtered diagrams show the tooltips of the resources they draw.
- **FR-019**: The documentation MUST describe the tooltip content per status, the sensitivity
  policy, the option that shows values, the fixed limits, and a clear warning that a shared
  image may reveal infrastructure details.

### Key Entities

- **Change detail**: what a tooltip tells about one drawn resource: complete address, status,
  the attributes that cause the change, and for a replacement the forcing attributes and the
  reason.
- **Changed attribute**: one attribute that differs between before and after, with its full path,
  its kind (changed, added, removed, known after apply), its sensitivity class and, when allowed,
  its shortened previous and new values.
- **Sensitivity class**: plain (value may be shown under the policy), marked sensitive by the
  plan (never shown), masked by name (never shown), unknown after apply (shown as such).
- **Value policy**: the rule that decides whether plain values are shown; applies to the whole
  diagram and is chosen by the user.
- **Tooltip limits**: the fixed maximum number of attributes, value length and total length.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of the drawn resources and containers expose their complete address or label,
  including those whose visible text is cut.
- **SC-002**: For every resource to update in the test plans, the attributes listed in the tooltip
  match exactly the attributes that differ in the plan (100% agreement, up to the display limit).
- **SC-003**: No value marked sensitive or masked by name appears in any image produced from the
  test plans, with any combination of options (0 occurrences).
- **SC-004**: Without the option that shows values, no attribute value (previous or new) is found
  in any image produced from the test plans (0 occurrences).
- **SC-005**: The width, height and position of every box and label are identical with and without
  the details for all test plans (0 differences).
- **SC-006**: No tooltip exceeds the fixed total length (a complete address longer than the bound
  excepted, FR-011), and a plan of 300 resources is still
  turned into an image in under 2 seconds.
- **SC-007**: A reviewer finds the cause of the replacement of a given resource from the image
  alone in under 15 seconds.
- **SC-008**: Two runs on the same plan and options produce identical output in 100% of the cases.

## Assumptions

- "Tooltip" means the hover and focus text that SVG viewers and browsers provide. Its look is
  decided by the viewer, so a styled card is not guaranteed; where the medium has no tooltip
  (printing, images converted to pictures or embedded in some tools) the details are simply not
  displayed (spec User Story 3).
- The complete name of a resource is its complete address, which already is the tooltip of a
  resource in the SVG diagram; this feature extends it to containers and adds the causes.
- Information about the cause comes only from the plan: the values before and after, the
  sensitivity marks, the attributes unknown until apply, the attributes that force a replacement
  and the stated reason. The tool does not guess a cause that the plan does not give.
- Attribute values are never used to place or size anything; they only appear inside tooltip text.
- Resources to create or to delete show no attribute list in v1, because every attribute would be
  a "cause" and the tooltip would stop being readable.
- The value policy is a single choice for the whole diagram; per-attribute allow-lists and custom
  masking patterns are out of scope for this version.
- The fixed limits (number of attributes, value length, total length) are decided during planning
  and documented; they are the same for every diagram.
- Fixtures added for the tests are synthetic and contain invented secret-looking values only.
- The constitution rule on sensitive values defers to what the selected format specifies, so no
  amendment is expected; the plan confirms this in its Constitution Check.
- Out of scope: showing details for created or deleted resources, interactive controls other
  than tooltips, a details panel, and changes to the markdown, text and json formats.
