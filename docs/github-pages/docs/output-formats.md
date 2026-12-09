---
sidebar_position: 6
---

# Output Formats

Detailed guide to tf2report's output formats and when to use each one.

## Overview

tf2report supports four output formats, each optimized for different use cases:

- **Markdown** - Human-readable format with tables and sections
- **Text** - Plain text format for terminal display
- **JSON** - Structured format for programmatic consumption
- **SVG** - 2D architecture diagram of the changed resources

## Markdown Format

The default output format designed for maximum readability and documentation.

### Characteristics

- Headers and sections for clear organization
- Markdown tables for summary statistics
- Resource lists with code formatting (backticks)
- Suitable for documentation, pull requests, and reports
- Compatible with GitHub, GitLab, and other Markdown renderers

### Structure

1. **Header** - Title and Terraform version
2. **Summary Section**
   - Total changes count
   - Action breakdown table
3. **Changes by Resource Type**
   - Resources grouped by type
   - Sub-grouped by action (Add, Change, Replace, Destroy)
   - Alphabetically sorted resource addresses

### Example Output

```markdown
# Terraform Plan Summary

**Terraform Version:** 1.10.5

## Summary

**Total Changes:** 4

| Action | Count |
|--------|-------|
| Add | 1 |
| Change | 1 |
| Destroy | 1 |
| Replace | 1 |

## Changes by Resource Type

### aws_instance (2)

**To Change (1):**

- `aws_instance.web[0]`

**To Replace (1):**

- `aws_instance.web[1]`

### aws_s3_bucket (2)

**To Add (1):**

- `aws_s3_bucket.data`

**To Destroy (1):**

- `aws_s3_bucket.old_data`
```

### Use Cases

- **Pull Request Comments** - Clear, formatted change summaries
- **Documentation** - Infrastructure change logs
- **Wiki Pages** - Team documentation
- **Emails** - Stakeholder updates
- **Reports** - Compliance and audit trails

### Selection

```bash
# Explicit
tf2report --plan plan.json --format markdown

# Default (no format flag needed)
tf2report --plan plan.json
```

## Text Format

Plain text format optimized for terminal display and simple text processing.

### Characteristics

- Simple text formatting with separators
- Indented hierarchical structure
- No special characters or markup
- ANSI-safe (works in all terminals)
- Easy to parse with basic text tools

### Structure

1. **Header** - Title with separator line and Terraform version
2. **Summary** - Change counts with aligned formatting
3. **Changes by Resource Type** - Grouped and indented resource lists

### Example Output

```
Terraform Plan Summary
======================
Terraform Version: 1.10.5

Summary
-------
Total Changes: 4
  Add: 1
  Change: 1
  Destroy: 1
  Replace: 1

Changes by Resource Type
------------------------

aws_instance (2)
  To Change (1):
    - aws_instance.web[0]
  To Replace (1):
    - aws_instance.web[1]

aws_s3_bucket (2)
  To Add (1):
    - aws_s3_bucket.data
  To Destroy (1):
    - aws_s3_bucket.old_data
```

### Use Cases

- **Terminal Output** - Direct viewing in console
- **Log Files** - Simple text logs
- **Email Notifications** - Plain text emails
- **Quick Reviews** - Fast command-line analysis
- **CI/CD Logs** - Pipeline output logs

### Selection

```bash
tf2report --plan plan.json --format text
```

## JSON Format

Structured JSON output for programmatic analysis and tool integration.

### Characteristics

- Machine-readable structured data
- Complete change information
- Easy to parse with standard tools (jq, Python, etc.)
- Suitable for automation and integration
- Includes all available metadata

### Structure

```json
{
  "terraform_version": "1.10.5",
  "summary": {
    "total_changes": 4,
    "to_add": 1,
    "to_change": 1,
    "to_destroy": 1,
    "to_replace": 1
  },
  "changes": [
    {
      "address": "aws_s3_bucket.data",
      "type": "aws_s3_bucket",
      "name": "data",
      "action": "create"
    },
    {
      "address": "aws_instance.web[0]",
      "type": "aws_instance",
      "name": "web",
      "action": "update"
    },
    {
      "address": "aws_instance.web[1]",
      "type": "aws_instance",
      "name": "web",
      "action": "replace"
    },
    {
      "address": "aws_s3_bucket.old_data",
      "type": "aws_s3_bucket",
      "name": "old_data",
      "action": "delete"
    }
  ],
  "by_type": {
    "aws_instance": {
      "type": "aws_instance",
      "to_add": 0,
      "to_change": 1,
      "to_destroy": 0,
      "to_replace": 1,
      "resources": [
        "aws_instance.web[0]",
        "aws_instance.web[1]"
      ]
    },
    "aws_s3_bucket": {
      "type": "aws_s3_bucket",
      "to_add": 1,
      "to_change": 0,
      "to_destroy": 1,
      "to_replace": 0,
      "resources": [
        "aws_s3_bucket.data",
        "aws_s3_bucket.old_data"
      ]
    }
  }
}
```

### Fields

#### Root Level

- `terraform_version` (string) - Version of Terraform that generated the plan
- `summary` (object) - Aggregate statistics
- `changes` (array) - List of individual resource changes
- `by_type` (object) - Statistics grouped by resource type

#### Summary Object

- `total_changes` (number) - Total number of resource changes
- `to_add` (number) - Resources to be created
- `to_change` (number) - Resources to be updated
- `to_destroy` (number) - Resources to be deleted
- `to_replace` (number) - Resources to be replaced

#### Change Object

- `address` (string) - Terraform resource address
- `type` (string) - Resource type (e.g., `aws_instance`)
- `name` (string) - Resource name
- `action` (string) - Action type: `create`, `update`, `delete`, or `replace`

#### By Type Object

For each resource type:
- `type` (string) - Resource type
- `to_add` (number) - Count of resources to add
- `to_change` (number) - Count of resources to change
- `to_destroy` (number) - Count of resources to destroy
- `to_replace` (number) - Count of resources to replace
- `resources` (array) - List of resource addresses

### Use Cases

- **CI/CD Pipelines** - Automated analysis and decisions
- **Metrics Collection** - Track infrastructure changes over time
- **Custom Reports** - Build custom reporting tools
- **Integration** - Feed into other tools and systems
- **Analysis Scripts** - Programmatic change analysis
- **Dashboards** - Real-time infrastructure change monitoring

### Selection

```bash
tf2report --plan plan.json --format json
```

## SVG Format

![Example SVG diagram generated from examples/svg-network.json](/img/svg-network.svg)

Generated with `tf2report --plan examples/svg-network.json --format svg`.

The `svg` format offers two views of the same plan: the classic view (default, `--view modules`) groups resources by provider and module; the architecture view (`--view architecture`) groups them by network, subnet and function (see Architecture view below).

One SVG document on standard output with provider and module containers, one node per resource, dependency arrows, a legend and icons. The output is deterministic. The visible text is addresses, types, names, providers and statuses; details of a change are in tooltips (see below).

### Status cues

Each status is shown by color, symbol and border style, never by color alone:

| Status | Color | Symbol | Border |
|--------|-------|--------|--------|
| create | green | `+` | solid |
| update | orange | `~` | dashed |
| delete | red | `-` | dotted |
| replace | purple | `-/+` | dash-dot |
| no-op | grey, muted | none | thin solid |

### Selection

```bash
tf2report --plan plan.json --format svg > diagram.svg
```

### What is drawn

| `--type` | `--action` | create, update, delete, replace | no-op | Dependency context |
|----------|------------|---------------------------------|-------|--------------------|
| not given | not given | all | no | yes, one hop, muted |
| given | not given | matching types | no | no |
| any | given | matching, among those left after filtering | only if `no-op` is in the list | no |

### Icons

Each resource gets an icon chosen along a chain: service family, provider family, category
(`compute`, `network`, `storage`, `database`, `security`), then `generic`. The binary embeds six
generic glyphs (the five categories and `generic`) and a selection of about 90 official AWS, Azure, Google
Cloud and Kubernetes service icons (see `pkg/report/icons/vendor/NOTICE.md`). Other service and provider icons come
from a user pack given with `--icons-dir <dir>`, which wins over the embedded ones:

- One flat directory, read non-recursively; only `*.svg` files are used.
- File names are family ids: `aws-ec2.svg`, `azure-vm.svg`, `gcp-gce.svg`, `aws.svg`, `azure.svg`,
  `gcp.svg`, `compute.svg`, `network.svg`, `storage.svg`, `database.svg`, `security.svg`, `generic.svg`.
- For each resource the first existing file along its chain wins; at each level the pack wins over the embedded service icon, which wins over the built-in glyph.
- At most 256 KiB per file. Allowed elements: `svg g path rect circle ellipse line polyline polygon defs
  linearGradient radialGradient stop clipPath title desc`.
- Rejected content: scripts, `on*` attributes, `<style>`, `<image>`, `<use>`, `<foreignObject>`, external
  or non-fragment `href`, `url(` or `@import` in `style`, DOCTYPE and entities.
- A rejected file is skipped (listed with `--verbose`) and the next candidate is used.
- A missing or unreadable directory is an error before any output. With a format other than `svg`, `--icons-dir` is ignored.

### Tooltips (change details)

Hover (or focus) a resource to see its complete name and why it changes. The text is the SVG `<title>` of the node, so no box gets wider:

- create, delete, or unchanged (dependency context): the address and the status only;
- update: `Changed attributes (N)` with the path of each attribute that differs, tagged `added`, `removed`, `known after apply` or `sensitive`;
- replace: the reason in plain words and `Forces replacement (N)` with the attributes that force it (the plan does not always give them, and says so).

Containers carry a tooltip with their complete label (the provider name or the full module path).

Sensitivity policy:

- By default no value is shown: attribute names only.
- `--show-values` adds the previous and new value of attributes that are neither sensitive nor secret-looking, on one line of at most 40 characters; lists and maps are summarized (`[3 items]`, `{4 keys}`).
- A value marked sensitive by the plan is never shown, with or without `--show-values`. An attribute whose name looks like a secret (`password`, `token`, `secret`, `api_key`, `connection_string` and similar) is masked the same way even when the plan does not mark it.
- Limits: at most 10 attributes per tooltip, then `and N more`; at most 1500 characters per tooltip (the complete address is never cut).
- A viewer that shows no tooltip shows the same diagram and loses only these details.

Warning: a shared image reveals resource names and addresses and, with `--show-values`, plain attribute values. A secret embedded in a plain value (for example a password inside a URL) cannot be detected. Review an image before sharing it and keep `--show-values` off for plans you do not control.

### Architecture view

Architecture view of `examples/arch-aws.json`, generated with `tf2report --plan examples/arch-aws.json --format svg --view architecture`:

![Architecture view of examples/arch-aws.json](/img/svg-architecture.svg)

`--view architecture` draws the infrastructure as an architecture instead of a provider and module tree. The default, `--view modules`, is unchanged.

- Network resources (AWS VPC, Azure virtual network, GCP network) are containers; the resource is drawn in the header of its container, with its icon, status symbol and tooltip.
- Subnets (AWS subnet, Azure subnet, GCP subnetwork) are drawn inside the network they reference, or alone when they reference none.
- A resource that references one subnet is drawn in that subnet. One that references several subnets of the same network, or only the network, is drawn directly in the network. A resource that references a network interface, DB subnet group, mount target, private endpoint or similar attachment takes the container of that attachment (one level only).
- Everything else is gathered in labeled groups, in this fixed order: Compute, Data, Storage, Networking, Security and identity, Messaging, Observability, Edge and DNS, Other. A group with no resource is not drawn.
- The module of a resource never decides its container; it stays in the tooltip.
- Relations are read from the plan configuration and followed through module variables and module outputs (up to 8 hops). Arrows that only repeat containment are not drawn.
- With no filter the whole infrastructure is drawn, unchanged resources muted. A type or action filter draws only the matching resources; when a filter hides the network or subnet of a drawn resource, a dashed placeholder labeled with its address keeps the position.

Limits of the architecture view: relations through `locals` are not followed; deleted resources have no network containment (the configuration holds nothing about them); the instances of a counted subnet count as several subnets of one network; Kubernetes resources are grouped by function only.

### Isometric style

Isometric rendering of `examples/arch-aws.json`, generated with `tf2report --plan examples/arch-aws.json --format svg --style isometric`:

![Isometric style of examples/arch-aws.json](/img/svg-isometric.svg)

Use `--style isometric` (or `diagram_style: isometric`, or `TF2REPORT_DIAGRAM_STYLE=isometric`) to draw the architecture as an isometric scene, in the manner of Cloudcraft. The default, `--style flat`, is unchanged. The scene is a drawing made by tf2report with plain SVG shapes: it is not an export of any third-party tool, and the icons keep their usual licences.

- The style is built on the architecture view. Without `--view` it selects that view; with `--view modules` (given as a flag, a key or a variable) the tool stops with an error before the plan is read.
- Containers are slabs. A network is a large slab, a subnet is a slab stacked on it, and each group of resources (Compute, Data, Storage and so on) is a slab of its own. The name of a slab is written along its front-left edge, followed by the status symbol of its resource.
- Each resource is a block standing on its slab, with its icon on the top face and a short label under it. The full name stays in the tooltip.
- Status is shown by color, symbol and border style, as in the flat styles: `+` solid green, `~` dashed orange, `-` dotted red, `-/+` dash-dot purple, and a muted grey block for unchanged resources.
- Arrows follow the floor grid with right-angle turns and leave and enter a block by its stem. An arrow never crosses a label or a block. In a dense plan arrows can cross each other.
- The geometry uses whole pixels and the output is deterministic: the same plan gives the same bytes.
- Tooltips, `--icons-dir`, `--show-values`, `--type`, `--action` and the placeholders of hidden containers behave as in the architecture view.

Options of the isometric style:

| Flag | Key | Variable | Default | Accepted | Effect |
|------|-----|----------|---------|----------|--------|
| `--style` | `diagram_style` | `TF2REPORT_DIAGRAM_STYLE` | `flat` | `flat`, `isometric` | Style of the svg diagram |
| `--grid` | `diagram_grid` | `TF2REPORT_DIAGRAM_GRID` | `true` | `true`, `false` | Draw the floor grid |
| `--labels` | `diagram_labels` | `TF2REPORT_DIAGRAM_LABELS` | `true` | `true`, `false` | Draw the label of each resource (names stay in tooltips) |
| `--arrow-width` | `diagram_arrow_width` | `TF2REPORT_DIAGRAM_ARROW_WIDTH` | `2` | 1 to 6 | Arrow thickness in pixels; the head grows with it up to 16 px |
| `--width` | `diagram_width` | `TF2REPORT_DIAGRAM_WIDTH` | `0` | 0, or 320 to 20000 | Width of the image in pixels; 0 is computed |
| `--height` | `diagram_height` | `TF2REPORT_DIAGRAM_HEIGHT` | `0` | 0, or 320 to 20000 | Height of the image in pixels; 0 is computed |
| `--background` | `diagram_background` | `TF2REPORT_DIAGRAM_BACKGROUND` | `light` | `transparent`, `light`, `dark` | Background of the image |

A flag wins over the environment, which wins over the file. An invalid value stops the tool before the plan is read and the message names the option, the value and the accepted values. With a format other than `svg`, or with `--style flat`, the options are ignored (a notice is printed with `--verbose`).

Size rules:

- With neither `--width` nor `--height`, the image has its natural size, computed from the content.
- With one of them, the other follows the aspect ratio. With both, the drawing keeps its ratio and is centered in the image.
- The `transparent` background draws no page color; it uses the light palette, a mid-grey grid that shows on a light and on a dark page, and a thin white halo around every text so that the text stays readable on a dark page. `dark` uses a dark palette.

Warnings, written to the error output and never to the image:

- `isometric image: text is smaller than 10 px at the requested size (scale 0.45); use a larger --width or filter resources with --type or --action`
- `isometric image: 7000 px wide, above the comfortable 6000 px; use --type, --action or --style flat to reduce it` (the same for the height)

The image is still produced when a warning is printed. For a plan of many resources, filter with `--type` or `--action`, or use `--style flat`.

### Limits

- No PNG export: the output is one SVG document.
- In the default view, a reference to a module output points to the module container, not to the producing resource (the architecture view resolves it to the producing resource).
- Deleted resources have no arrows, because their relations are no longer in the configuration.
- Data sources are never drawn. Arrows towards resources that are not drawn are omitted.
- The visible diagram carries no attribute value. Tooltips carry attribute names and causes, and values only with `--show-values`; sensitive and secret-looking values are never shown.

## Format Selection

### Via Command Line

```bash
# Markdown (default)
tf2report --plan plan.json

# Markdown (explicit)
tf2report --plan plan.json --format markdown

# Text
tf2report --plan plan.json --format text

# JSON
tf2report --plan plan.json --format json
```

### Via Configuration File

```yaml title="tf2report.yaml"
output_format: json
```

```bash
tf2report --plan plan.json
```

### Via Environment Variable

```bash
export TF2REPORT_OUTPUT_FORMAT=text
tf2report --plan plan.json
```

## Output Redirection

All formats support output redirection to files:

### Save to File

```bash
# Markdown
tf2report --plan plan.json > report.md

# Text
tf2report --plan plan.json --format text > report.txt

# JSON
tf2report --plan plan.json --format json > report.json
```

### Pipe to Other Commands

```bash
# View with pager
tf2report --plan plan.json | less

# Filter with grep
tf2report --plan plan.json --format text | grep aws_s3

# Process JSON with jq
tf2report --plan plan.json --format json | jq '.summary'

# Count lines
tf2report --plan plan.json | wc -l
```

## Format Comparison

| Feature | Markdown | Text | JSON |
|---------|----------|------|------|
| Human Readable | ✅ Excellent | ✅ Good | ❌ No |
| Terminal Display | ⚠️ OK | ✅ Excellent | ❌ No |
| Documentation | ✅ Excellent | ⚠️ OK | ❌ No |
| Programmatic | ❌ No | ⚠️ Limited | ✅ Excellent |
| CI/CD Integration | ⚠️ OK | ⚠️ OK | ✅ Excellent |
| File Size | Medium | Small | Large |
| Parsing Complexity | High | Medium | Low |

## Advanced Usage

### Combine Formats

Generate multiple formats:

```bash
# Generate both Markdown and JSON
tf2report --plan plan.json > report.md
tf2report --plan plan.json --format json > report.json
```

### Conditional Formatting

Choose format based on environment:

```bash
#!/bin/bash
if [ "$CI" = "true" ]; then
  FORMAT="json"
else
  FORMAT="markdown"
fi

tf2report --plan plan.json --format $FORMAT
```

### Process JSON Output

```bash
# Get summary statistics
tf2report --plan plan.json --format json | jq '.summary'

# List all deletions
tf2report --plan plan.json --format json | \
  jq '.changes[] | select(.action == "delete") | .address'

# Count changes by type
tf2report --plan plan.json --format json | \
  jq '.by_type | to_entries[] | "\(.key): \(.value.to_add + .value.to_change + .value.to_destroy + .value.to_replace)"'

# Check for destructive changes
tf2report --plan plan.json --format json | \
  jq 'if (.summary.to_destroy + .summary.to_replace) > 0 then "WARNING: Destructive changes!" else "OK" end'
```

## Best Practices

### 1. Choose the Right Format

- **Markdown** for humans (reviews, documentation)
- **Text** for terminals (quick views, logs)
- **JSON** for machines (automation, integration)

### 2. Use JSON for Automation

Always use JSON in CI/CD pipelines and automation scripts for reliable parsing.

### 3. Markdown for Communication

Use Markdown when communicating changes to stakeholders, teams, or in pull requests.

### 4. Text for Quick Checks

Use text format for quick terminal reviews and debugging.

### 5. Save JSON for Analysis

Save JSON output for historical analysis and metrics:

```bash
tf2report --plan plan.json --format json > reports/$(date +%Y%m%d-%H%M%S).json
```

## Next Steps

- **[Usage Guide](./usage.md)** - Learn how to use tf2report
- **[Filtering](./filtering.md)** - Filter resources and actions
- **[Examples](./examples/basic-usage.md)** - See practical examples
- **[CI/CD Integration](./examples/ci-cd-integration.md)** - Automate reports
