---
sidebar_position: 4
---

# Usage Guide

Comprehensive guide to using tf2report for analyzing Terraform plans.

## Basic Usage

The simplest way to use tf2report:

```bash
tf2report --plan <path-to-plan.json>
```

## Command-Line Options

### Required Options

#### `--plan, -p <path>`

Path to the Terraform plan JSON file.

```bash
tf2report --plan terraform.tfplan.json
```

### Optional Options

#### `--format, -f <format>`

Output format: `markdown` (default), `text`, `json`, or `svg`.

```bash
tf2report --plan terraform.tfplan.json --format markdown
tf2report --plan terraform.tfplan.json --format text
tf2report --plan terraform.tfplan.json --format json
tf2report --plan terraform.tfplan.json --format svg > diagram.svg
```

#### `--type, -t <type>`

Filter by resource type. Can be specified multiple times.

```bash
tf2report --plan terraform.tfplan.json --type aws_instance
tf2report --plan terraform.tfplan.json --type aws_instance --type aws_s3_bucket
```

#### `--action, -a <action>`

Filter by action: `create`, `update`, `delete`, `replace`, or `no-op` (unchanged resources, drawn muted by the svg format). Can be specified multiple times.

```bash
tf2report --plan terraform.tfplan.json --action create
tf2report --plan terraform.tfplan.json --action delete --action replace
```

#### `--icons-dir <dir>`

Directory of SVG icons for the `svg` format. Read-only and not recursive; ignored with other formats. Icon pack rules:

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

#### `--view <view>`

With the `svg` format, selects how resources are grouped: `modules` (default: by provider and module) or `architecture` (by network, subnet and function; see the Output Formats page for the grouping rules). Also available as the configuration key `diagram_view` and the environment variable `TF2REPORT_DIAGRAM_VIEW`; the flag wins over the environment, which wins over the file. An unknown value stops the tool before the plan is read. With a format other than `svg` it is ignored (a notice is printed with `--verbose`).

```bash
tf2report --plan terraform.tfplan.json --format svg --view architecture > architecture.svg
```

#### `--style <style>`

With the `svg` format, selects the style of the diagram: `flat` (default) or `isometric` (slabs and blocks with right-angle arrows, see the Output Formats page). The isometric style is built on the architecture view: it selects that view, and combining it with `--view modules` stops the tool before the plan is read. Also available as the configuration key `diagram_style` and the environment variable `TF2REPORT_DIAGRAM_STYLE`; the flag wins over the environment, which wins over the file.

```bash
tf2report --plan terraform.tfplan.json --format svg --style isometric > isometric.svg
```

#### Options of the isometric style

| Flag | Default | Accepted | Key and variable |
|------|---------|----------|------------------|
| `--grid` | `true` | `true`, `false` | `diagram_grid`, `TF2REPORT_DIAGRAM_GRID` |
| `--labels` | `true` | `true`, `false` | `diagram_labels`, `TF2REPORT_DIAGRAM_LABELS` |
| `--arrow-width` | `2` | 1 to 6 | `diagram_arrow_width`, `TF2REPORT_DIAGRAM_ARROW_WIDTH` |
| `--width` | `0` (computed) | 0, or 320 to 20000 | `diagram_width`, `TF2REPORT_DIAGRAM_WIDTH` |
| `--height` | `0` (computed) | 0, or 320 to 20000 | `diagram_height`, `TF2REPORT_DIAGRAM_HEIGHT` |
| `--background` | `light` | `transparent`, `light`, `dark` | `diagram_background`, `TF2REPORT_DIAGRAM_BACKGROUND` |

An invalid value stops the tool before the plan is read. With another format, or with `--style flat`, these options are ignored (a notice is printed with `--verbose`).

```bash
tf2report --plan terraform.tfplan.json --format svg --style isometric --background dark --width 1600 > isometric-dark.svg
```

#### `--show-values`

With the `svg` format, add the previous and new value of attributes that are neither sensitive nor secret-looking to the tooltips. Off by default; a flag only (no configuration key, no environment variable); ignored with other formats (a notice is printed with `--verbose`). Values marked sensitive by the plan or under a secret-looking name are never shown.

```bash
tf2report --plan terraform.tfplan.json --format svg --show-values > diagram.svg
```

#### `--config <path>`

Path to configuration file (default: `./tf2report.yaml`).

```bash
tf2report --config /path/to/config.yaml
```

#### `--verbose, -v`

Enable verbose output for debugging.

```bash
tf2report --plan terraform.tfplan.json --verbose
```

#### `--help, -h`

Display help information.

```bash
tf2report --help
```

## Generating Terraform Plan JSON

Before using tf2report, generate a Terraform plan in JSON format:

### Step 1: Create Plan File

```bash
terraform plan -out=tfplan
```

This creates a binary plan file named `tfplan`.

### Step 2: Convert to JSON

```bash
terraform show -json tfplan > terraform.tfplan.json
```

This converts the binary plan to JSON format that tf2report can analyze.

### Combined Command

```bash
terraform plan -out=tfplan && terraform show -json tfplan > terraform.tfplan.json
```

## Output Formats

### Markdown (Default)

Human-readable format with tables and sections:

```bash
tf2report --plan terraform.tfplan.json
```

**Output:**
```markdown
# Terraform Plan Summary

**Terraform Version:** 1.10.5

## Summary

**Total Changes:** 3

| Action | Count |
|--------|-------|
| Add | 2 |
| Change | 1 |
```

Perfect for:
- Documentation
- Pull request comments
- Wiki pages
- Reports

### Plain Text

Simple text format for terminal display:

```bash
tf2report --plan terraform.tfplan.json --format text
```

**Output:**
```
Terraform Plan Summary
======================
Terraform Version: 1.10.5

Summary
-------
Total Changes: 3
  Add: 2
  Change: 1
```

Perfect for:
- Terminal output
- Log files
- Email notifications

### JSON

Structured data for programmatic consumption:

```bash
tf2report --plan terraform.tfplan.json --format json
```

**Output:**
```json
{
  "terraform_version": "1.10.5",
  "summary": {
    "total_changes": 3,
    "to_add": 2,
    "to_change": 1,
    "to_destroy": 0,
    "to_replace": 0
  },
  "changes": [...]
}
```

Perfect for:
- CI/CD pipelines
- Automation scripts
- Metrics collection
- Custom analysis

## SVG Diagram

```bash
tf2report --plan terraform.tfplan.json --format svg > diagram.svg
```

Each status is shown by color, symbol and border style, never by color alone:

| Status | Color | Symbol | Border |
|--------|-------|--------|--------|
| create | green | `+` | solid |
| update | orange | `~` | dashed |
| delete | red | `-` | dotted |
| replace | purple | `-/+` | dash-dot |
| no-op | grey, muted | none | thin solid |

Limits:

- No PNG export: the output is one SVG document.
- A reference to a module output points to the module container, not to the producing resource.
- Deleted resources have no arrows, because their relations are no longer in the configuration.
- Data sources are never drawn. Arrows towards resources that are not drawn are omitted.
- The visible diagram carries no attribute value; tooltips carry attribute names and causes, and values only with `--show-values` (sensitive and secret-looking values are never shown).

Tooltips: hover a resource to read its complete name and why it changes (attribute names and, for a replacement, the reason and the attributes that force it). No value is shown unless `--show-values` is given; values marked sensitive by the plan, or under a secret-looking name, are never shown. See the Output Formats page for the exact content and limits. A shared image reveals resource names and, with `--show-values`, plain values: review it before sharing.

## Filtering

### By Resource Type

Filter to show only specific resource types:

```bash
# Single type
tf2report --plan terraform.tfplan.json --type aws_s3_bucket

# Multiple types
tf2report --plan terraform.tfplan.json \
  --type aws_instance \
  --type aws_s3_bucket \
  --type aws_security_group
```

### By Action

Filter to show only specific actions:

```bash
# Show only new resources
tf2report --plan terraform.tfplan.json --action create

# Show only destructive changes
tf2report --plan terraform.tfplan.json --action delete --action replace

# Show only modifications
tf2report --plan terraform.tfplan.json --action update
```

### Combined Filters

Combine type and action filters:

```bash
# Show only new S3 buckets
tf2report --plan terraform.tfplan.json \
  --type aws_s3_bucket \
  --action create

# Show only changes or deletions to instances and databases
tf2report --plan terraform.tfplan.json \
  --type aws_instance \
  --type aws_db_instance \
  --action update \
  --action delete
```

## Configuration File

For repeated use, create a configuration file to avoid typing the same options:

### Create Configuration

```yaml title="tf2report.yaml"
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

### Use Configuration

```bash
# Uses ./tf2report.yaml by default
tf2report

# Or specify a custom config
tf2report --config /path/to/config.yaml
```

### Override Configuration

Command-line options override configuration file settings:

```bash
# Config says markdown, but output JSON
tf2report --format json
```

See [Configuration Guide](./configuration.md) for detailed configuration options.

## Output Redirection

Save output to files:

```bash
# Save Markdown
tf2report --plan terraform.tfplan.json > report.md

# Save text
tf2report --plan terraform.tfplan.json --format text > report.txt

# Save JSON
tf2report --plan terraform.tfplan.json --format json > report.json
```

## Common Workflows

### Code Review

Generate a report for pull request review:

```bash
terraform plan -out=tfplan
terraform show -json tfplan > terraform.tfplan.json
tf2report --plan terraform.tfplan.json > pr-comment.md
```

Post `pr-comment.md` as a pull request comment.

### Security Review

Filter security-related resources:

```bash
tf2report --plan terraform.tfplan.json \
  --type aws_iam_role \
  --type aws_iam_policy \
  --type aws_security_group \
  --type aws_kms_key \
  --format markdown > security-review.md
```

### Destructive Changes Check

Check for any destructive changes:

```bash
tf2report --plan terraform.tfplan.json \
  --action delete \
  --action replace \
  --format json > destructive-changes.json

# Check if any destructive changes exist
if [ $(jq '.summary.to_destroy + .summary.to_replace' destructive-changes.json) -gt 0 ]; then
  echo "Warning: Destructive changes detected!"
  exit 1
fi
```

### Multi-Environment

Analyze plans for different environments:

```bash
# Production
terraform plan -out=prod.tfplan
terraform show -json prod.tfplan > prod.tfplan.json
tf2report --plan prod.tfplan.json --config prod-config.yaml > prod-report.md

# Staging
terraform plan -out=staging.tfplan
terraform show -json staging.tfplan > staging.tfplan.json
tf2report --plan staging.tfplan.json --config staging-config.yaml > staging-report.md
```

## Exit Codes

- **0** - Success
- **1** - Error occurred (invalid arguments, file not found, parsing error, etc.)

### Example: Check for Errors

```bash
if tf2report --plan terraform.tfplan.json > report.md; then
  echo "Report generated successfully"
else
  echo "Error generating report"
  exit 1
fi
```

## Environment Variables

tf2report respects standard environment variables:

### `TF2REPORT_CONFIG`

Default configuration file path:

```bash
export TF2REPORT_CONFIG=/path/to/config.yaml
tf2report --plan terraform.tfplan.json
```

## Verbose Mode

Enable verbose logging for troubleshooting:

```bash
tf2report --plan terraform.tfplan.json --verbose
```

This shows:
- Configuration loading
- File parsing progress
- Filter application
- Report generation steps

## Tips and Best Practices

### 1. Use Configuration Files

For consistent results across your team, commit a `tf2report.yaml` configuration file to your repository.

### 2. Automate in CI/CD

Integrate tf2report into your CI/CD pipeline to automatically generate reports for every plan.

### 3. Filter Wisely

Use filters to focus on relevant changes:
- Security reviews: IAM, security groups, KMS
- Database reviews: RDS, DynamoDB
- Compute reviews: EC2, Lambda, ECS

### 4. Save JSON for Analysis

Use JSON output for programmatic analysis and metrics collection.

### 5. Combine with jq

Process JSON output with jq for advanced filtering:

```bash
tf2report --plan terraform.tfplan.json --format json | \
  jq '.changes[] | select(.action == "delete")'
```

## Next Steps

- **[Configuration](./configuration.md)** - Learn about configuration options
- **[Output Formats](./output-formats.md)** - Understand output formats in detail
- **[Filtering](./filtering.md)** - Advanced filtering techniques
- **[Examples](./examples/basic-usage.md)** - See practical examples
- **[CI/CD Integration](./examples/ci-cd-integration.md)** - Integrate with pipelines
