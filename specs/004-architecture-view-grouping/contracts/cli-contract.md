# Contract: `--view`, grouping rules and SVG contract of the architecture view

User-facing interfaces added by this feature. It extends
`specs/002-svg-resource-diagram/contracts/cli-contract.md` and
`specs/003-diagram-change-details/contracts/cli-contract.md`; everything not listed here is
unchanged.

## CLI

| Flag | Short | Value | Effect |
|------|-------|-------|--------|
| `--view` | | `modules` (default), `architecture` | With `--format svg`, selects how resources are grouped. |

- Configuration file key `diagram_view`, environment variable `TF2REPORT_DIAGRAM_VIEW`, usual
  precedence (flag > environment > file > default).
- Help text: `view of the svg diagram: modules (group by provider and module) or architecture (group by network and function)`.
- Unknown value, any format: the tool stops before reading the plan, with
  `invalid view: <value> (supported: modules, architecture)` on standard error and a non-zero exit.
- With a format other than `svg` and the value `architecture`: ignored, output unchanged; with
  `--verbose` one line on standard error: `--view is ignored: it only applies to the svg format`.
- `docs/github-pages/static/helper.out`, README and docs pages are updated with the flag, the key
  and the variable.

### Streams and exit codes

Those of the svg format. No new error case except the unknown view above.

### What is drawn

| View | `--type` | `--action` | Drawn |
|------|----------|------------|-------|
| `modules` | any | any | Unchanged from spec 002 (changes, one-hop muted context, filters). |
| `architecture` | not given | not given | Every managed resource of the plan: changes with their status cues, unchanged resources muted. No dependency context (nothing is missing). |
| `architecture` | given | not given | Changed resources of the matching types. No context. |
| `architecture` | any | given | Matching resources among those left after filtering. No context. |

Data sources and `read` actions are never drawn. A replaced resource is one node. A resource to
delete has no arrows and no network containment (the plan configuration holds nothing about it).

## Grouping contract

Top level of the image, in order: network containers (alphabetical by address), standalone subnet
containers, then functional groups in the fixed order below. A group with no resource is not drawn.

| Container | Label | Holds |
|-----------|-------|-------|
| Network | the network resource name, its icon and status cues | Subnet containers and resources placed by rules 3 and 4. |
| Subnet | the subnet resource name, its icon and status cues | Resources placed by rules 3 and 4. |
| Placeholder (network or subnet not drawn) | the config address, dashed, no status | As the container it stands for. Only appears when a filter hides the network or subnet. |
| Group | `Compute`, `Data`, `Storage`, `Networking`, `Security and identity`, `Messaging`, `Observability`, `Edge and DNS`, `Other` | Resources of that kind that have no network placement. |

Network kinds: AWS VPC, Azure virtual network, GCP network. Subnet kinds: AWS subnet, Azure subnet,
GCP subnetwork. Attachment kinds (FR-004a): AWS network interface, DB subnet group, ElastiCache
subnet group, EFS mount target; Azure network interface, private endpoint; GCP VPC access
connector. The exact lists are tables in `pkg/diagram` and are part of the documentation.

Placement of a resource, first rule that applies, with the relations of the plan configuration
(references and `depends_on`, followed through module variables and module outputs, up to 8 hops):

1. A network resource is a container.
2. A subnet resource is a container, inside the network it references (the first network by
   address if it references several), or standalone if it references none.
3. A resource that references one subnet is inside that subnet.
4. A resource that references several subnets of one network is directly inside that network; of
   different networks, inside the first network by address. A resource that references a network
   but no subnet is directly inside that network.
5. A resource that references none of them directly but references an attachment kind resource
   takes the container of that attachment (one level only; rules 3 and 4 win).
6. Anything else is in the group of its kind.

In every case the relations to the referenced subnets are still drawn as arrows, except an arrow
that only repeats containment (to the container that holds the resource). The module of a resource
never decides its container; it is in the tooltip, like the provider (icon and label).

## SVG document contract (additions)

The contract of specs 002 and 003 holds (single `<svg>`, escaped text, no script, no external
resource, integer coordinates, deterministic bytes, status cues, tooltips, legend).

| Part | Contract |
|------|----------|
| Containers | `<g class="container network|subnet|group|placeholder">` with a `<rect>`, a header and a `<title>` (the tooltip). |
| Backed header | A network or subnet container shows the icon, name, status symbol and border style of its resource in its header, and carries that resource's tooltip. The resource appears exactly once. |
| Group header | The fixed group label and the count of resources. No status symbol. |
| Placeholder | Dashed muted border, label is the config address, no status symbol. |
| Nodes | Resource boxes inside containers, unchanged from the default view. |
| Edges | As in the default view, minus containment-only arrows. No edge ends at a module container. |
| Content | Same as spec 003: addresses, types, names, providers, modules, statuses, attribute names, causes, and on request non-sensitive values. Group and placeholder labels come from fixed names and addresses. |
| Determinism | Same plan and options give identical bytes. |

The default view (`--view modules` or no option) keeps its document byte-for-byte, as pinned by
the existing golden files.
