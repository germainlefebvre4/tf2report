# tf2report

Summarize Terraform plan changes into human-readable reports.

## Overview

`tf2report` is a command-line tool that analyzes Terraform plan files and generates resource change reports in multiple formats. It helps you understand and communicate infrastructure changes before applying them.

## Features

- Parse Terraform plan files in JSON format
- Extract and summarize resource changes
- Multiple output formats: Markdown, plain text, JSON, SVG diagram
- SVG architecture diagram with provider and module containers, dependency arrows, status legend and official AWS, Azure, Google Cloud and Kubernetes icons
- Isometric style of the SVG diagram (`--style isometric`): the architecture drawn as slabs and blocks, with right-angle arrows
- Tooltips on the diagram explain why a resource changes (changed attributes, replacement reason); values are hidden unless `--show-values` is given, and sensitive values are never shown
- Filter by resource type and change action
- Configuration file support
- CI/CD integration friendly

## Installation

### From Source

```bash
git clone https://github.com/germainlefebvre4/tf2report.git
cd tf2report
make build
sudo make install
```

### Using Go

```bash
go install github.com/germainlefebvre4/tf2report/cmd/tf2report@latest
```

## Quick Start

### Generate a Terraform Plan

```bash
terraform plan -out=tfplan
terraform show -json tfplan > terraform.tfplan.json
```

### Generate a Report

```bash
tf2report --plan terraform.tfplan.json
```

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
```

## Usage

### Basic Usage

```bash
tf2report --plan <path-to-plan.json>
```

### Output Formats

```bash
# Markdown (default)
tf2report --plan terraform.tfplan.json

# Plain text
tf2report --plan terraform.tfplan.json --format text

# JSON
tf2report --plan terraform.tfplan.json --format json

# SVG diagram
tf2report --plan terraform.tfplan.json --format svg > diagram.svg

# SVG diagram, architecture view (network, subnet, function)
tf2report --plan terraform.tfplan.json --format svg --view architecture > architecture.svg

# SVG diagram, isometric style (uses the architecture view)
tf2report --plan terraform.tfplan.json --format svg --style isometric > isometric.svg
```

### SVG diagram

![Example SVG diagram generated from examples/svg-network.json](docs/github-pages/static/img/svg-network.svg)

Generated with `tf2report --plan examples/svg-network.json --format svg`.

The `svg` format offers two views of the same plan: the classic view (default, `--view modules`) groups resources by provider and module; the architecture view (`--view architecture`) groups them by network, subnet and function.

Each status is shown by color, symbol and border style, never by color alone:

| Status | Color | Symbol | Border |
|--------|-------|--------|--------|
| create | green | `+` | solid |
| update | orange | `~` | dashed |
| delete | red | `-` | dotted |
| replace | purple | `-/+` | dash-dot |
| no-op | grey, muted | none | thin solid |

What is drawn depends on the filters:

| `--type` | `--action` | create, update, delete, replace | no-op | Dependency context |
|----------|------------|---------------------------------|-------|--------------------|
| not given | not given | all | no | yes, one hop, muted |
| given | not given | matching types | no | no |
| any | given | matching, among those left after filtering | only if `no-op` is in the list | no |

Use `--icons-dir <dir>` to supply your own icons (see `docs/USAGE.md`).

#### Architecture view

Architecture view of `examples/arch-aws.json`, generated with `tf2report --plan examples/arch-aws.json --format svg --view architecture`:

![Architecture view of examples/arch-aws.json](docs/github-pages/static/img/svg-architecture.svg)

Use `--view architecture` (or `diagram_view: architecture`, or `TF2REPORT_DIAGRAM_VIEW=architecture`) to draw the infrastructure as an architecture instead of a provider and module tree. The default, `--view modules`, is unchanged.

- Network resources (AWS VPC, Azure virtual network, GCP network) are containers; the resource is drawn in the header of its container, with its icon, status symbol and tooltip.
- Subnets (AWS subnet, Azure subnet, GCP subnetwork) are drawn inside the network they reference, or alone when they reference none.
- A resource that references one subnet is drawn in that subnet. One that references several subnets of the same network, or only the network, is drawn directly in the network. A resource that references a network interface, DB subnet group, mount target, private endpoint or similar attachment takes the container of that attachment (one level only).
- Everything else is gathered in labeled groups, in this fixed order: Compute, Data, Storage, Networking, Security and identity, Messaging, Observability, Edge and DNS, Other. A group with no resource is not drawn.
- The module of a resource never decides its container; it stays in the tooltip.
- Relations are read from the plan configuration and followed through module variables and module outputs (up to 8 hops). Arrows that only repeat containment are not drawn.
- With no filter the whole infrastructure is drawn, unchanged resources muted. A type or action filter draws only the matching resources; when a filter hides the network or subnet of a drawn resource, a dashed placeholder labeled with its address keeps the position.

Limits of the architecture view: relations through `locals` are not followed; deleted resources have no network containment (the configuration holds nothing about them); the instances of a counted subnet count as several subnets of one network; Kubernetes resources are grouped by function only.


#### Isometric style

Isometric style of `examples/arch-aws.json`, generated with `tf2report --plan examples/arch-aws.json --format svg --style isometric`:

![Isometric style of examples/arch-aws.json](docs/github-pages/static/img/svg-isometric.svg)

Use `--style isometric` (or `diagram_style: isometric`, or `TF2REPORT_DIAGRAM_STYLE=isometric`) to draw the architecture as an isometric scene. Containers are slabs (a subnet is stacked on its network), resources are blocks with their icon on the top face, status keeps its color, symbol and border style, and arrows follow the floor grid with right-angle turns. The style needs the architecture view: it selects it, and `--view modules` with it is an error. The default, `--style flat`, is unchanged.

| Flag | Key | Default | Accepted |
|------|-----|---------|----------|
| `--style` | `diagram_style` | `flat` | `flat`, `isometric` |
| `--grid` | `diagram_grid` | `true` | `true`, `false` |
| `--labels` | `diagram_labels` | `true` | `true`, `false` |
| `--arrow-width` | `diagram_arrow_width` | `2` | 1 to 6 |
| `--width` | `diagram_width` | `0` (computed) | 0, or 320 to 20000 |
| `--height` | `diagram_height` | `0` (computed) | 0, or 320 to 20000 |
| `--background` | `diagram_background` | `light` | `transparent`, `light`, `dark` |

The `transparent` background keeps the light palette, with a mid-grey grid and a white halo around every text, so that it reads on a light or a dark page. The arrow head grows with `--arrow-width` up to 16 px.

Each key has a variable `TF2REPORT_DIAGRAM_<KEY>` (for example `TF2REPORT_DIAGRAM_ARROW_WIDTH`); a flag wins over the environment, which wins over the file.

Readability rules: text is never drawn below 10 px at the requested size, and when the requested `--width` or `--height` would shrink it below that, or when the image is larger than 6000 px on a side, a warning is written to the error output and the image is still produced. For a large plan, filter with `--type` or `--action`, or use `--style flat`. The scene is drawn by tf2report with plain SVG shapes; the icons keep the licences described in `pkg/report/icons/vendor/NOTICE.md`.

Limits:

- No PNG export: the output is one SVG document.
- In the default view, a reference to a module output points to the module container, not to the producing resource.
- Deleted resources have no arrows, because their relations are no longer in the configuration.
- Data sources are never drawn. Arrows towards resources that are not drawn are omitted.
- The visible diagram carries no attribute value; tooltips carry attribute names and causes, and values only with `--show-values` (sensitive and secret-looking values are never shown).

Tooltips: hover a resource to read its complete name and why it changes (attribute names and, for a replacement, the reason and the attributes that force it). No value is shown unless `--show-values` is given; values marked sensitive by the plan, or under a secret-looking name, are never shown. See `docs/OUTPUT_FORMATS.md` for the exact content and limits. A shared image reveals resource names and, with `--show-values`, plain values: review it before sharing.

### Filtering

```bash
# Filter by resource type
tf2report --plan terraform.tfplan.json --type aws_instance --type aws_s3_bucket

# Filter by action
tf2report --plan terraform.tfplan.json --action create --action delete

# Combine filters
tf2report --plan terraform.tfplan.json --type aws_instance --action create
```

### Configuration File

Create `tf2report.yaml`:

```yaml
terraform_plan_path: terraform.tfplan.json
output_format: markdown
filters:
  resource_types:
    - aws_instance
    - aws_s3_bucket
  actions:
    - create
    - delete
verbosity: info
```

Run with configuration:

```bash
tf2report
```

## Command-Line Options

- `--plan, -p <path>` - Path to Terraform plan JSON file (required)
- `--format, -f <format>` - Output format: markdown, text, json, svg (default: markdown)
- `--type, -t <type>` - Filter by resource type (repeatable)
- `--action, -a <action>` - Filter by action: create, update, delete, replace, no-op (repeatable; `no-op` is meaningful for svg)
- `--icons-dir <dir>` - Directory of SVG icons for the svg format (ignored for other formats)
- `--view <view>` - View of the svg diagram: `modules` (default, group by provider and module) or `architecture` (group by network and function); ignored for other formats
- `--style <style>` - Style of the svg diagram: `flat` (default) or `isometric` (uses the architecture view); ignored for other formats
- `--grid`, `--labels`, `--arrow-width <1-6>`, `--width <px>`, `--height <px>`, `--background <transparent|light|dark>` - Options of the isometric style (see above); ignored otherwise
- `--show-values` - Show previous and new values of non-sensitive attributes in svg tooltips (off by default; ignored for other formats)
- `--config <path>` - Configuration file path (default: ./tf2report.yaml)
- `--verbose, -v` - Enable verbose output
- `--help, -h` - Display help

## Documentation

- [Usage Guide](docs/USAGE.md) - Detailed usage instructions
- [Configuration](docs/CONFIGURATION.md) - Configuration file reference
- [Output Formats](docs/OUTPUT_FORMATS.md) - Details on each output format
- [Examples](docs/EXAMPLES.md) - Usage examples and integrations
- [API Reference](docs/API.md) - Package API documentation
- [Development](docs/DEVELOPMENT.md) - Contributing and development setup

## Use Cases

### Code Review

Generate reports for pull request comments to help reviewers understand infrastructure changes.

### CI/CD Integration

Integrate into your CI/CD pipeline to automatically generate and analyze Terraform plan reports.

### Change Documentation

Create documentation of planned infrastructure changes for compliance and audit purposes.

### Security Review

Filter changes to security-related resources for security team review.

## Requirements

- Go 1.25 or later (for building from source)
- Terraform plan files in JSON format

## Technology

- Go 1.25
- Cobra (CLI framework)
- Viper (configuration management)

## Contributing

Contributions are welcome. Please read the [Development Guide](docs/DEVELOPMENT.md) for details on the development process and coding standards.

## License

Copyright Germain LEFEBVRE. All rights reserved.
