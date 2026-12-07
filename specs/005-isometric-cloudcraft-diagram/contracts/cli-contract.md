# Contract: `--style` and the isometric render options

User-facing interfaces added by this feature. It extends the CLI contracts of specs 002, 003 and 004;
everything not listed here is unchanged.

## CLI

| Flag | Value | Default | Effect with `--format svg` |
|------|-------|---------|----------------------------|
| `--style` | `flat`, `isometric` | `flat` | Selects how the scene is drawn. `isometric` implies the architecture view. |
| `--grid` | `true`, `false` | `true` | Shows the floor grid (isometric only). |
| `--labels` | `true`, `false` | `true` | Shows resource labels; names stay in tooltips (isometric only). |
| `--arrow-width` | integer 1 to 6 (px) | `2` | Arrow thickness; heads scale with it (isometric only). |
| `--width` | integer 320 to 20000 (px) | computed | Width of the image (isometric only). |
| `--height` | integer 320 to 20000 (px) | computed | Height of the image (isometric only). |
| `--background` | `transparent`, `light`, `dark` | `light` | Background and palette (isometric only). |

- Configuration keys `diagram_style`, `diagram_grid`, `diagram_labels`, `diagram_arrow_width`,
  `diagram_width`, `diagram_height`, `diagram_background`; variables `TF2REPORT_DIAGRAM_STYLE` and so on.
  Precedence: flag, environment, file, default. A boolean flag counts only when it was given.
- `tf2report.yaml.example`, README, `docs/` and `helper.out` list every flag, key and variable.

### Size rules

- Neither `--width` nor `--height`: natural size of the drawing (scale 1).
- One of them: the other follows from the proportions of the drawing.
- Both: the drawing is fitted and centered inside, never stretched.

### Errors (exit 1, standard error, before the plan is read, whatever the format)

| Case | Message |
|------|---------|
| Unknown style | `invalid style: <v> (supported: flat, isometric)` |
| Out of range or unknown option value | `invalid --arrow-width: 9 (accepted: 1 to 6)`; same shape for the others, listing the accepted values |
| Isometric with the modules view requested explicitly | `--style isometric is available on the architecture view only (got view modules)` |

An invalid icon directory keeps the error of spec 002.

### Warnings (standard error, exit status unchanged, image still produced, one line each)

| Case | Message |
|------|---------|
| Text under the readable size at the requested size | `isometric image: text is smaller than 10 px at the requested size (scale 0.45); use a larger --width or filter resources with --type or --action` |
| Image above the comfortable size | `isometric image: 7000 px wide, above the comfortable 6000 px; use --type, --action or --style flat to reduce it` |

### Ignored options (notice only with `--verbose`)

Valid values only; an invalid value is always an error (see above). With a format other than `svg`: `--style is ignored: it only applies to the svg format`, and the same
for each isometric option given. With `--style flat`: `--grid is ignored: it only applies to the
isometric style` and so on. Output is unchanged.

### Streams and exit codes

Those of the svg format. New non-zero cases: the three errors above.

### What is drawn

Same resources, containers and edges as `--view architecture` for the same plan and filters (spec 004
tables apply unchanged). Data sources are never drawn.
