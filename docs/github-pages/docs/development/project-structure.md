---
sidebar_position: 2
---

# Project Structure

Detailed overview of tf2report's codebase organization.

## Directory Layout

```
tf2report/
├── cmd/
│   └── tf2report/          # CLI application
├── pkg/
│   ├── config/             # Configuration management
│   ├── diagram/            # Render-independent diagram model (Scene, layout, details)
│   ├── report/             # Report formatters
│   └── terraform/          # Terraform plan parsing
├── docs/                   # Documentation
├── examples/               # Sample Terraform plans
├── .github/
│   ├── workflows/          # CI/CD pipelines
│   └── instructions/       # Coding guidelines
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
├── Makefile                # Build automation
└── README.md               # Main documentation
```

## Package Overview

### `cmd/tf2report`

CLI application entry point.

**Key files:**
- `main.go` - Application entry, CLI setup, command handling

**Responsibilities:**
- Parse command-line arguments
- Load configuration
- Initialize components
- Execute report generation
- Handle errors and exit codes

### `pkg/config`

Configuration loading and management.

**Key files:**
- `types.go` - Configuration struct definitions
- `loader.go` - Configuration file loading logic

**Responsibilities:**
- Load YAML configuration files
- Merge CLI flags with config
- Validate configuration
- Provide defaults

### `pkg/terraform`

Terraform plan parsing and analysis.

**Key files:**
- `types.go` - Terraform plan data structures
- `parser.go` - Plan parsing and filtering logic
- `configuration.go`, `address.go`, `reference.go` - Plan `configuration` section and resource references
- `paths.go` - Tolerant decoding of `replace_paths`

**Responsibilities:**
- Parse Terraform plan JSON
- Extract resource changes
- Filter by type and action
- Generate summary statistics

### `pkg/diagram`

Everything the SVG format needs that does not depend on drawing: selection of the resources to draw, containers, dependency edges, icon families, layered layout and the change `Detail` of each node.

**Key files:**
- `scene.go` - `Scene`, `Container`, `Node`, `Edge`, `Options`
- `build.go`, `select.go`, `edges.go` - Scene construction
- `layout.go`, `layering.go`, `routing.go` - Integer coordinates
- `family.go`, `family_k8s.go` - Resource type to icon family
- `detail*.go` - Changed attributes, sensitivity rules, value display

**Responsibilities:**
- Decide what may be said about a change: a sensitive or masked value is never copied into the Scene, and no value at all unless `Options.ShowValues` is set
- Stay independent of any renderer (layout never reads a `Detail`)

### `pkg/report`

Report generation and formatting.

**Key files:**
- `formatter.go` - Formatter interface and factory
- `markdown.go` - Markdown formatter
- `text.go` - Plain text formatter
- `json.go` - JSON formatter
- `svg.go`, `svg_render.go`, `svg_style.go` - SVG diagram formatter
- `svg_tooltip.go` - Tooltip text (address, changed attributes, replacement reason)
- `svg_icons.go`, `icons/` - Built-in glyphs, embedded vendor icons (`icons/vendor/`), user icon pack loader

**Responsibilities:**
- Format reports in multiple formats
- Generate human-readable output
- Structure data for machines

## Data Flow

```
terraform.tfplan.json
        ↓
[pkg/terraform/Parser]
        ↓
Plan struct
        ↓
[pkg/terraform/NewSummary]
        ↓
Summary struct
        ↓
[pkg/report/Formatter]
        ↓
Formatted output

svg format only:  Plan → [pkg/diagram Build + Layout] → Scene → [pkg/report SVGFormatter] → SVG
```

## Key Concepts

### Plan Parsing

Terraform plan JSON → Go structs representing resources and changes.

### Filtering

Apply resource type and action filters to narrow results.

### Summary Generation

Aggregate change statistics by type and action.

### Formatting

Convert structured data to user-friendly formats.

## Configuration Flow

```
1. Load defaults
2. Load config file (YAML)
3. Apply environment variables
4. Apply CLI flags
5. Validate final config
```

## Next Steps

- **[Building](./building.md)** - Build instructions
- **[Testing](./testing.md)** - Testing guide
- **[API Reference](./api-reference.md)** - Detailed API docs
