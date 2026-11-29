# Data Model: Diagram Change Details

Entities added or changed by this feature. Everything else (Scene, Container, Edge, Status,
Family) is unchanged from spec 002. Types are described by role; exact Go signatures are left to
implementation.

## Change (pkg/terraform, edited)

New optional field `ReplacePaths`: the attribute paths that force a replacement
(`change.replace_paths`). Each path is a list of steps, a step being an attribute name (string) or
a list index (integer). Absent or malformed input gives an empty list; it never makes a plan fail
to parse.

## Detail (pkg/diagram, new)

What the diagram may say about why one resource changes. Present on update and replace nodes only.

| Field | Meaning |
|-------|---------|
| Reason | Replace only: the reason in plain words (never empty: "the plan gives no reason" when the plan states none) |
| Attributes | Update: the attributes that differ. Replace: the attributes that force the replacement. Sorted by path |

`Node.Detail` is nil for create, delete, unchanged and dependency-context nodes (FR-004).

## Attribute (pkg/diagram, new)

| Field | Meaning |
|-------|---------|
| Path | Full path, `a.b[2].c` (dots for keys, brackets for indexes) |
| Kind (`AttrKind`) | `changed`, `added` (present after only), `removed` (present before only), `unknown` (new value known after apply) |
| Class | `plain`, `sensitive` (marked by the plan), `masked` (secret-looking name) |
| Old | Shortened one-line previous value, empty when not allowed or not applicable |
| New | Shortened one-line new value, empty when not allowed or not applicable; always empty for `unknown` |

`Old` and `New` are plain text, one line, at most 40 runes of content (R-005). They are not
escaped here: escaping is the renderer's job.

## Options (pkg/diagram, edited)

New field `ShowValues bool`: when false (default) no `Old` or `New` is ever filled. `Scene` gets the same
field `ShowValues bool`, copied by `Build`, so that a renderer knows whether values were requested.

## Sensitivity classes

| Class | Source | Value in the Scene | Marker in the tooltip |
|-------|--------|--------------------|-----------------------|
| plain | no mark, name not secret-looking | only with `ShowValues` | none |
| sensitive | `before_sensitive` or `after_sensitive` (R-003) | never | `sensitive`, always |
| masked | secret-looking name on any path segment (R-004) | never | `masked`, only with `ShowValues` |
| unknown after apply | `after_unknown` (a kind, not a class) | the words "known after apply" at render time | `known after apply`, always |

A path both marked and secret-looking is `sensitive` (the plan's mark wins the label).

## Tooltip limits (pkg/report, new constants)

`MaxAttributes` = 10, `MaxValueRunes` = 40 (applied in pkg/diagram), `MaxTooltipRunes` = 1500.
Rules in research R-008. The same constants are documented in the docs (FR-019).

## Validation rules

- **V-1**: `Class` is `sensitive` or `masked` => `Old` and `New` are empty.
- **V-2**: `ShowValues` is false => `Old` and `New` are empty on every attribute of the Scene.
- **V-3**: `Kind` is `unknown` => `New` is empty; `Old` follows V-1 and V-2.
- **V-4**: `Old` and `New` contain no control character and no line break; their content is at most
  40 runes, cut with an ellipsis; a composite value is a summary (`[3 items]`, `{4 keys}`), never
  its content.
- **V-5**: `Attributes` is sorted by `Path`, a path appears once, and a path shown for an update
  differs between before and after (or is unknown after apply).
- **V-6**: for a replace node `Reason` is never empty; for an update node it is empty.
- **V-7**: layout and routing never read `Detail` (geometry is a function of names, types and
  container labels only).

## Relations

`Node` 0..1 -- `Detail` 1 -- 0..n `Attribute`. `Detail` is built from one `ResourceChange`
(`Change.Before/After/AfterUnknown/BeforeSensitive/AfterSensitive/ReplacePaths`,
`ResourceChange.ActionReason`) and the `Options`. The renderer reads `Detail`, the address, the
status and the container labels to write tooltips.
