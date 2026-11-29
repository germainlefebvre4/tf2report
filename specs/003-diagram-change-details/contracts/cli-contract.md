# Contract: `--show-values`, tooltips and safety guarantees of the SVG format

User-facing interfaces added by this feature. It extends
`specs/002-svg-resource-diagram/contracts/cli-contract.md`; everything not listed here is
unchanged. Where this contract and the 002 sentence "Never an attribute value" differ, this one
wins (spec FR-016).

## CLI

| Flag | Short | Value | Effect |
|------|-------|-------|--------|
| `--show-values` | | none (boolean) | With `--format svg`, tooltips of updated and replaced resources also show the previous and new value of attributes that are neither sensitive nor secret-looking. |

- Off by default. No short form. Not available in the configuration file and not as a
  `TF2REPORT_*` variable (research R-009).
- Help text: `show previous and new values of non-sensitive attributes in svg tooltips (hidden by default)`.
- With a format other than `svg`: ignored, output unchanged; with `--verbose` one line on standard
  error: `--show-values is ignored: it only applies to the svg format`.
- Streams and exit codes are those of the svg format: output on standard output only, exit 0, and
  no new error case.
- `docs/github-pages/static/helper.out`, README and the docs pages are updated with the flag.

## Tooltip contract

The tooltip of a node is the text of the `<title>` child of its group. Lines are separated by a
line feed. `<address>` is the complete resource address, never cut.

### Resource to create, delete, or unchanged (context or no-op)

```text
<address>
Status: <create|delete|no-op>
```

### Resource to update

```text
<address>
Status: update
Changed attributes (<N>):
- <path>[ (<tags>)][: <values>]
... at most 10 attribute lines
and <M> more                      (only when attributes are not listed)
```

When the plan reports no differing attribute: the third line is
`No attribute difference is reported by the plan.` and there is no list.

### Resource to replace

```text
<address>
Status: replace
Reason: <plain words>
Forces replacement (<N>):
- <path>[ (<tags>)][: <values>]
... same limits as an update
```

Without forcing attributes the fourth line is
`The plan gives no attribute that forces the replacement.` The reason words:

| Plan `action_reason` | Plain words |
|----------------------|-------------|
| `replace_because_tainted` | the resource is tainted |
| `replace_because_cannot_update` | the change cannot be applied in place |
| `replace_by_request` | the replacement was requested |
| `replace_by_triggers` | a replacement trigger changed |
| other, not empty | the identifier with underscores replaced by spaces |
| empty | the plan gives no reason |

### Attribute line

- `<path>`: full path, `a.b[2].c`.
- `<tags>`: comma-separated, in this order, only those that apply: `added`, `removed`,
  `known after apply`, `sensitive`, `masked`. `masked` appears only with `--show-values` (without
  it nothing is shown for the attribute anyway).
- `<values>`, only with `--show-values` and only for a plain attribute:

| Kind | Text |
|------|------|
| changed | `: <old> -> <new>` |
| added | `: <new>` |
| removed | `: <old>` |
| known after apply | `: <old> -> known after apply` when `<old>` is allowed and exists, otherwise nothing |

- `<old>` and `<new>`: one line, at most 40 runes of content; strings are quoted and cut with an
  ellipsis (`"abcdef..."` with a single ellipsis character), numbers and booleans as written,
  `null`, lists as `[3 items]`, maps as `{4 keys}`.
- A sensitive or masked attribute never has a `<values>` part.

### Limits

At most 10 attribute lines, then `and <M> more`; the whole tooltip at most 1500 runes, except that
the address is never cut. When the budget is exhausted before 10 lines, the remaining attributes
are counted in `and <M> more`.

### Containers

`<g class="container ...">` has a `<title>` as its first child holding the complete label: the
provider name, or the full module instance path (for example `module.net.module.subnets[0]`).

## SVG document contract additions

| Part | Contract |
|------|----------|
| Node group | `<g class="node ..." role="img" tabindex="0" ...>` whose first child is the `<title>` of the tooltip. No other element is added. |
| Container group | First child is a `<title>`. |
| Geometry | Unchanged: widths, heights, positions, visible texts, icons, arrows and legend are the same with or without details and with or without `--show-values`. |
| Escaping | All tooltip text is XML-escaped; characters illegal in XML 1.0 are removed; line feeds are the only control character kept. |
| Executable content | None: no script, no event handler attribute, no external resource. `tabindex` and `role` are not handlers. |
| Determinism | Same plan and same options give identical bytes. |

## Safety guarantees (tested)

- **G-1** Without `--show-values`, no attribute value, previous or new, appears anywhere in the
  image (SC-004).
- **G-2** With any option, a value marked sensitive by the plan, or under a secret-looking name,
  never appears in the image (SC-003). Only the attribute name and a marker do.
- **G-3** A value that is not known until apply is written `known after apply`, never a value.
- **G-4** A value is one line, cut at 40 runes, and a list or a map is summarized, never expanded.
- **G-5** The visible diagram is identical with and without details (SC-005).
- **G-6** A shared image may still reveal infrastructure names, addresses and, with
  `--show-values`, plain values; the docs say so (FR-019).
