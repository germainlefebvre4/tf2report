# Research: Diagram Change Details

Decisions that turn the spec into a design. Each entry gives the decision, the reason and the
alternatives rejected. Spec 002 decisions (Scene, layout, icons) are not repeated.

## R-001: Where the decision "may this be shown" is made

**Decision**: in `pkg/diagram`, while building the `Scene`. `Build` computes a `Detail` for every
update and replace node. A value that must not appear (marked sensitive, masked by name, or any
value when `--show-values` is off) is never copied into the `Detail`; only its name and its class
are. The renderer receives data that is already allowed to appear.

**Rationale**: spec 002 made the `Scene` safe by construction (it held no value). Keeping the
decision next to the data preserves a weaker but still structural guarantee: the renderer cannot
leak what it never receives, and a future renderer (isometric) gets the same guarantee for free.
One place to test, one place to review.

**Alternatives**: giving the renderer the plan and letting it decide (rejected: every renderer
would need to re-implement the policy and one mistake leaks a secret); putting the diff in
`pkg/terraform` (rejected for now: no other consumer, and the sensitivity policy is a diagram
concern; it can move later without changing behavior).

## R-002: Which attributes are listed for an update

**Decision**: compare `before` and `after` as trees and list the paths that differ.

- Maps are compared key by key, lists index by index; a path is written `a.b[2].c` (dots for keys,
  brackets for indexes), which is what Terraform shows.
- A path is reported at the highest level where the two sides differ in kind: if one side has no
  value (key absent or `null`) the path is reported once as `added` or `removed` without
  descending (a new `tags` map is one line, not one line per tag); if both sides are maps or both
  lists, the walk descends; if one side is composite and the other scalar, the path is `changed`.
- A path marked in `after_unknown` (leaf `true`) is `known after apply`, whatever `after` holds.
- Equal values are not listed. Order: alphabetical by path (stable, FR-002).
- Equality uses `reflect.DeepEqual` after JSON decoding (numbers are `float64` on both sides).

**Rationale**: matches what reviewers read in `terraform plan`, keeps tooltips short, and is a
pure function of the plan (no guessing).

**Alternatives**: always descending to leaves (rejected: a created sub-map would flood the
tooltip); listing only top-level attributes (rejected: `tags.Name` and `root_block_device[0]`
paths are what the spec asks for, FR-002).

## R-003: Sensitivity that comes from the plan

**Decision**: `before_sensitive` and `after_sensitive` are trees with `true` leaves. A path is
sensitive when, on either side, the tree has `true` at that path, at any ancestor, or anywhere
below it (conservative: a composite value with one sensitive leaf is sensitive as a whole, so
neither its summary nor its parts leak). Missing trees mean "no mark". The walker accepts any
JSON shape and treats a bare `true` at any level, including the root, as "everything below is
sensitive", so it already copes with the whole-resource marks that the parser cannot read today
(see R-012).

**Rationale**: the spec requires the plan to win (FR-005) and a safe default when marks are
missing. Conservative matching costs a few extra "sensitive" markers and never a leak.

**Alternatives**: exact-path matching only (rejected: a mark on an ancestor would be missed).

## R-004: Masking by name

**Decision**: a path is masked when any of its string segments looks like a secret. A segment is
split into lower-case tokens at `_`, `-`, spaces and camelCase boundaries, and matches when:

- a token is one of: `password`, `passwd`, `passphrase`, `pwd`, `secret`, `token`, `credential`,
  `credentials`, `authorization`, `bearer`; or
- the tokens `connection` then `string` follow each other; or
- the last token is `key` and the segment has a token before it that is not `public` (so
  `api_key`, `private_key`, `access_key`, `primary_access_key`, `apiKey` are masked; `public_key`,
  `key_name`, `key_id` and a bare `key` are not).

The vocabulary is a read-only package-level table in `detail_sensitive.go`.

**Rationale**: spec FR-009 accepts masking a harmless value wrongly (`kms_key`) as the safe side
of the error; the rules above are the shortest set that covers the usual provider attributes
without hiding every identifier that contains the letters "key". Whole-token matching avoids
`monkey`, `tokenizer_name` style surprises. Masking a segment masks everything below it (a map
named `secrets`).

**Alternatives**: substring matching (rejected: too many false positives, harder to explain);
configurable patterns (rejected: out of scope for this version, spec Assumptions); masking a bare
`key` (rejected: S3 object keys and map keys are identifiers and the bare word is ambiguous).

**Known limit**: a secret inside a plain value (for example a password embedded in a URL) cannot
be detected. Hence the default of showing no values, and the warning in the docs (FR-019).

## R-005: Display of a value

**Decision**: a displayed value is a single line, at most 40 runes of content.

- string: control characters (including line breaks and tabs) become a space; if longer than 40
  runes it is cut with an ellipsis; the result is quoted (`"t3.micro"`);
- number: shortest decimal form (`strconv.FormatFloat(v, 'f', -1, 64)`); bool: `true`/`false`;
  `null` is shown as `null`;
- list: `[3 items]`; map: `{4 keys}` (singular `1 item`, `1 key`). Contents are never expanded
  (FR-010);
- unknown after apply: the words `known after apply`, never a value (FR-008).

**Rationale**: one line keeps the tooltip bounded and readable; summaries avoid dumping policy
documents and certificates; quoting tells `"1"` from `1`.

**Alternatives**: compact JSON of composites truncated at 40 (rejected: shows partial contents of
structured values and may reveal them); raw strings without quotes (rejected: empty and
whitespace-only values become invisible).

## R-006: Replacements: forcing attributes and reasons

**Decision**:

- Parse `change.replace_paths` into `Change.ReplacePaths`, a type with a tolerant
  `UnmarshalJSON`: each entry is a list of steps (strings or integers); anything else is ignored
  and the plan still parses. The list is empty when absent (plans before the field existed, or
  OpenTofu variants without it).
- The tooltip of a replacement lists the forcing attributes (same line grammar and sensitivity
  rules as an update) and the reason. Other attributes that change are not listed: on a
  replacement almost every attribute differs and the forcing ones are the cause.
- `action_reason` is mapped to plain words by a read-only table:
  `replace_because_tainted` -> "the resource is tainted", `replace_because_cannot_update` -> "the
  change cannot be applied in place", `replace_by_request` -> "the replacement was requested",
  `replace_by_triggers` -> "a replacement trigger changed". An unknown reason is shown as its
  identifier with underscores replaced by spaces (a plan from a newer Terraform stays readable);
  an empty reason shows "the plan gives no reason" (FR-003). Delete reasons are not shown
  (FR-004).

**Rationale**: faithful to the plan, no invention (spec Assumptions); tolerant parsing respects
Constitution II.

**Alternatives**: typing `replace_paths` strictly as `[][]interface{}` (rejected: an unexpected
shape would turn a valid plan into a parse error); listing all changed attributes for a
replacement (rejected: noise, defeats the reading of the cause).

## R-007: How the tooltip is carried and made accessible

**Decision**: the text goes in the `<title>` child of the node group (as spec 002 already does
for the address), on several lines. Each node group also gets `role="img"` and `tabindex="0"`;
each container group gets a `<title>` with its complete label (the module path for a module, the
provider name for a provider). No `<desc>`, no CSS hover, no script, no `aria-label`.

**Rationale**: `<title>` is the only tooltip mechanism that needs no script and that browsers,
IDE previews and most viewers show on hover; where a viewer shows no tooltip the diagram is
unchanged (FR-014). Per the SVG accessibility mapping the `<title>` child is the accessible name
of the element, so it is available to assistive technology without duplicating the text in an
attribute (which would double the file size). `role="img"` makes the group one named object;
`tabindex="0"` makes it reachable by keyboard so that "focus" in the spec has a meaning (browsers
expose the name on focus to screen readers; the visual tooltip stays a hover feature).

**Alternatives**: a script-driven styled card (rejected: spec forbids scripts, FR-013);
`<desc>` (rejected: not shown by browsers); `aria-label` copy (rejected: doubles the size).

**Known limit**: some viewers ignore line breaks in `<title>`; every line starts with a fixed
word or a dash so the text stays readable.

## R-008: Fixed limits

**Decision** (constants in `svg_tooltip.go`, documented in the docs, FR-011 and FR-019):

| Limit | Value |
|-------|-------|
| Attributes listed | 10, then "and N more" |
| Value length | 40 runes of content (R-005) |
| Tooltip total length | 1500 runes |

The complete address is never cut (FR-001 wins over the bound). Attribute lines are added in
order while the count and the remaining budget allow it; the rest is summarized as "and N more".
When the address alone uses more than the bound, no attribute line is listed and the tooltip says
how many attributes are not shown. A path is never shortened.

**Rationale**: ten lines of at most about 150 characters fit a screen-sized tooltip; 1500 runes
keeps 300 tooltips under about 450 KB. A bound on the whole tooltip, not on each line, is what
the spec measures (SC-006).

**Alternatives**: a per-path limit (rejected: would contradict "full path"); no total bound
(rejected: a hostile plan could make the file huge).

## R-009: The option that shows values

**Decision**: `--show-values`, a boolean flag, off by default, no short form. It exists only on
the command line: not in the configuration file and not as a `TF2REPORT_*` variable. It applies
to the `svg` format; with another format it is ignored and, in verbose mode, a notice on standard
error says so (the same rule as `--icons-dir`). Library level: `SVGOptions.ShowValues` and
`diagram.Options.ShowValues`, and `diagram.Scene.ShowValues` (copied by `Build`, read by the renderer).

**Rationale**: the safe default (no value) must not be flipped silently by an environment
variable or a committed configuration file that a colleague does not know about; an explicit
command-line flag is visible in the pipeline definition and in the shell history. The name says
what it does and does not promise anything about secrets (they stay hidden).

**Alternatives**: a config key (rejected, as above); `--details=names|values` (rejected: names are
always shown, so the option would have a single meaningful value); a short flag (rejected: a
risky option should be typed in full).

## R-010: Keeping boxes unchanged

**Decision**: layout reads `Name`, `Type` and the container labels only; it never reads
`Node.Detail`. The renderer's geometry code (`writeNode`, `writeContainer`, `documentSize`) is not
edited; only the `<title>` content and two attributes (`role`, `tabindex`) change. Tests:

- `diagram.Layout` gives the same coordinates for a scene with details and the same scene with
  every `Detail` cleared;
- the output of a plan, with its `<title>` elements and the new attributes removed, equals the
  output of the same plan stripped of its attribute data (so no `Detail`), for every fixture, with
  and without `--show-values` (SC-005);
- one-off review step: the refreshed golden files differ from the previous ones only on `<title>`
  lines and the node `<g>` attributes.

**Rationale**: FR-012 and the user's insistence on width. Making independence structural is
cheaper and more robust than checking widths case by case.

## R-011: The safety tests of spec 002 change meaning

**Decision**: spec 002 tests that assert "no attribute value in the image" are rewritten, not
deleted:

- `TestSVG_NoAttributeValues` becomes `TestSVG_NoValuesByDefault` (SC-004): without
  `--show-values`, no value of the fixtures (outside identifiers) is in the image.
- A new `TestSVG_NeverWithheldValues` (SC-003): with `--show-values`, no value marked sensitive
  or under a secret-looking name is in the image. Its oracle is written independently in the test
  (its own tree walk and name check), so it does not repeat the production code.
- `TestSVG_SafetyMatrix` adds `--show-values` option sets: well-formed, deterministic, the two
  rules above.
- Spec 002 `spec.md` FR-017 and SC-005 get a "superseded by spec 003 FR-016" note, and the
  docs sentence "never attribute values" is rewritten (task).
- `pkg/report/safety_test.go` covers the other formats and is reviewed, not expected to change.

**Rationale**: constitution III (tests pin behavior) and the spec's FR-016.

## R-012: Older plans and the baseline Known Gap

**Decision**: the details are computed from whatever the plan provides. A plan without
sensitivity marks (older format) still gets names, kinds and masking by name; a plan without
`replace_paths` or `action_reason` gets the "plan gives no reason" wording. The synthetic fixture
includes one resource with no marks at all. The Known Gap of spec 001 (plans with a boolean
`before_sensitive`, or plain-value outputs, do not parse) is unchanged by this feature and out of
its scope; the sensitivity walker already handles a bare `true`, so fixing the gap later needs no
change here.

## Open points left to implementation

None that change behavior. Exact wording of each tooltip line is fixed in
[contracts/cli-contract.md](contracts/cli-contract.md).
