# tf2report Output Formats

## Overview

`tf2report` supports four output formats for generating Terraform plan change reports:

- **Markdown** - Human-readable format with tables and sections
- **Text** - Plain text format for terminal display
- **JSON** - Structured format for programmatic consumption
- **SVG** - 2D architecture diagram of the changed resources

## Markdown Format

The default output format designed for human readability and documentation.

### Characteristics

- Headers and sections for clear organization
- Markdown tables for summary statistics
- Resource lists with code formatting
- Suitable for documentation, pull requests, and reports

### Structure

1. **Header** - Title and Terraform version
2. **Summary** - Total changes and counts by action type
3. **Changes by Resource Type** - Detailed breakdown by resource type
   - Resources grouped by action (Add, Change, Replace, Destroy)
   - Alphabetically sorted resource addresses

### Selection

```bash
tf2report --plan plan.json --format markdown
```

## Text Format

Plain text format optimized for terminal display and simple text processing.

### Characteristics

- Simple text formatting with separators
- Indented hierarchical structure
- No special characters or markup
- Suitable for terminal output and log files

### Structure

1. **Header** - Title with separator and Terraform version
2. **Summary** - Change counts with aligned formatting
3. **Changes by Resource Type** - Grouped and indented resource lists

### Selection

```bash
tf2report --plan plan.json --format text
```

## JSON Format

Structured JSON output for programmatic analysis and integration with other tools.

### Characteristics

- Machine-readable structured data
- Complete change information
- Suitable for CI/CD pipelines and automation
- Can be parsed by other tools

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
    }
  ],
  "by_type": {
    "aws_s3_bucket": {
      "type": "aws_s3_bucket",
      "to_add": 1,
      "to_change": 0,
      "to_destroy": 0,
      "to_replace": 0,
      "resources": ["aws_s3_bucket.data"]
    }
  }
}
```

### Fields

- `terraform_version` - Version of Terraform that generated the plan
- `summary` - Aggregate statistics
  - `total_changes` - Total number of resource changes
  - `to_add` - Resources to be created
  - `to_change` - Resources to be updated
  - `to_destroy` - Resources to be deleted
  - `to_replace` - Resources to be replaced
- `changes` - Array of individual resource changes
  - `address` - Terraform resource address
  - `type` - Resource type
  - `name` - Resource name
  - `action` - Action type (create, update, delete, replace)
- `by_type` - Statistics grouped by resource type
  - Per-type action counts
  - List of affected resources

### Selection

```bash
tf2report --plan plan.json --format json
```

## SVG Format

![Example SVG diagram generated from examples/svg-network.json](github-pages/static/img/svg-network.svg)

Generated with `tf2report --plan examples/svg-network.json --format svg`.

The `svg` format offers two views of the same plan: the classic view (default, `--view modules`) groups resources by provider and module; the architecture view (`--view architecture`) groups them by network, subnet and function.

### Characteristics

- One SVG document on standard output, no external resource, script or font
- Provider and module containers, one node per resource, dependency arrows, a legend and icons
- Deterministic: the same plan and options give identical bytes
- Visible text: addresses, types, names, providers and statuses; details of a change are in tooltips, see below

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

![Architecture view of examples/arch-aws.json](github-pages/static/img/svg-architecture.svg)

`--view architecture` draws the infrastructure as an architecture instead of a provider and module tree. The default, `--view modules`, is unchanged.

- Network resources (AWS VPC, Azure virtual network, GCP network) are containers; the resource is drawn in the header of its container, with its icon, status symbol and tooltip.
- Subnets (AWS subnet, Azure subnet, GCP subnetwork) are drawn inside the network they reference, or alone when they reference none.
- A resource that references one subnet is drawn in that subnet. One that references several subnets of the same network, or only the network, is drawn directly in the network. A resource that references a network interface, DB subnet group, mount target, private endpoint or similar attachment takes the container of that attachment (one level only).
- Everything else is gathered in labeled groups, in this fixed order: Compute, Data, Storage, Networking, Security and identity, Messaging, Observability, Edge and DNS, Other. A group with no resource is not drawn.
- The module of a resource never decides its container; it stays in the tooltip.
- Relations are read from the plan configuration and followed through module variables and module outputs (up to 8 hops). Arrows that only repeat containment are not drawn.
- With no filter the whole infrastructure is drawn, unchanged resources muted. A type or action filter draws only the matching resources; when a filter hides the network or subnet of a drawn resource, a dashed placeholder labeled with its address keeps the position.

Limits of the architecture view: relations through `locals` are not followed; deleted resources have no network containment (the configuration holds nothing about them); the instances of a counted subnet count as several subnets of one network; Kubernetes resources are grouped by function only.

### Limits

- No isometric rendering and no PNG export: the output is one 2D SVG document.
- In the default view, a reference to a module output points to the module container, not to the producing resource (the architecture view resolves it to the producing resource).
- Deleted resources have no arrows, because their relations are no longer in the configuration.
- Data sources are never drawn. Arrows towards resources that are not drawn are omitted.
- The visible diagram carries no attribute value. Tooltips carry attribute names and causes, and values only with `--show-values`; sensitive and secret-looking values are never shown.

## Format Selection

### Via Command Line

```bash
# Markdown (default)
tf2report --plan plan.json

# Text
tf2report --plan plan.json --format text

# JSON
tf2report --plan plan.json --format json

# SVG
tf2report --plan plan.json --format svg > diagram.svg
```

### Via Configuration File

```yaml
output_format: json
```

### Via Environment Variable

```bash
export TF2REPORT_OUTPUT_FORMAT=text
tf2report --plan plan.json
```

## Use Cases by Format

### Markdown

- Documentation generation
- Pull request comments
- Wiki pages
- Human review

### Text

- Terminal display
- Simple log files
- Email notifications
- Quick reviews

### JSON

- CI/CD pipeline integration
- Automated analysis
- Metrics collection
- Integration with other tools
- Custom reporting scripts

## Output Redirection

All formats can be redirected to files:

```bash
# Save Markdown to file
tf2report --plan plan.json > report.md

# Save Text to file
tf2report --plan plan.json --format text > report.txt

# Save JSON to file
tf2report --plan plan.json --format json > report.json
```
