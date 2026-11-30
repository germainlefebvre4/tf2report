---

description: "Task list for the architecture view grouping feature"
---

# Tasks: Architecture View Grouping

**Input**: Design documents from `specs/004-architecture-view-grouping/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli-contract.md, quickstart.md

**Tests**: INCLUDED. The constitution (Principle III) requires tests in the same change: table-driven,
`t.Run`, success and error paths, golden-pinned output per representative plan, `t.Helper()` and
`t.Cleanup()`. Within each story, write the tests first and see them fail.

**Organization**: grouped by user story so each story is implemented, tested and demonstrated on its
own. Story order is the spec priority order (US1 P1, US2 P2, US3 P2, US4 P3). US1 is exercised through
the Go API and the svg formatter option in tests; the command-line flag arrives with US2.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1 to US4, only inside the story phases
- Every task names the exact file(s). Paths follow `plan.md` (Source Code section).

## Conventions that apply to every task

- Go style per `.github/instructions/go.instructions.md`; run `gofmt` and `goimports` (local prefix
  `github.com/germainlefebvre4/tf2report`); wrap errors with `fmt.Errorf("...: %w", err)`; document
  exported symbols starting with the symbol name; comments in English; no `init()`.
- Standard library only. No new entry in `go.mod`.
- Keep each function under the gocyclo limit of 15; lines at most 140 characters.
- Fixtures are synthetic: invented values only, committed in `testdata/plans/diagram/` (and copied to `examples/` by T006). Secrets start with
  `SYNTHETIC-SECRET-`, plain values with `synthetic-plain-`.
- Output must be deterministic: no map iteration on any output path (sort first), no timestamps.
- The default view (`ViewModules`) code path MUST NOT change behavior: do not edit
  `buildContainers`, `Layout`, `sizeContainer`, `arrangeNodes` or `moduleEdges` for the new view;
  add new functions and dispatch in `Build` (research R-011, plan Structure Decision). The existing
  golden files MUST NOT change.
- Layout and routing MUST NOT read `Node.Detail`.
- Commit per logical group with Conventional Commits: `feat:` code, `test:` tests and fixtures,
  `docs:` documentation. Never edit `CHANGELOG.md`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: a green baseline and the synthetic fixtures every later test relies on.

- [X] T001 Run `make test` and `gofmt -l .` on the current tree and note the result; the existing svg golden files are the reference that must stay unchanged all along this feature
- [X] T002 [P] Create the synthetic plan `testdata/plans/diagram/arch-aws.json` (format_version 1.2, provider `registry.terraform.io/hashicorp/aws`, a `configuration` section with the references). Resources: `aws_vpc.main` (create), `aws_subnet.public` and `aws_subnet.private` (create, `vpc_id` references `aws_vpc.main.id`), `aws_instance.web` (update, `subnet_id` references `aws_subnet.private.id`), `aws_lb.front` (create, `subnets` references both subnets), `aws_db_subnet_group.db` (create, `subnet_ids` references both subnets) and `aws_db_instance.main` (create, `db_subnet_group_name` references the group), `aws_security_group.web` (create, `vpc_id` references the VPC), `aws_s3_bucket.assets` (create), `aws_iam_role.app` (no-op), `aws_sqs_queue.jobs` (create), `aws_cloudwatch_log_group.app` (no-op), `aws_route53_zone.main` (no-op), `aws_instance.old` (delete, no configuration entry), `aws_unknown_thing.x` (create, unknown type)
- [X] T003 [P] Create the synthetic plan `testdata/plans/diagram/arch-azure.json` (provider `registry.terraform.io/hashicorp/azurerm`): `azurerm_resource_group.rg` (no-op), `azurerm_virtual_network.vnet` (create, references the group), `azurerm_subnet.app` (create, references the vnet by `virtual_network_name`), `azurerm_network_interface.nic` (create, `ip_configuration` references the subnet), `azurerm_linux_virtual_machine.vm` (create, `network_interface_ids` references the NIC and nothing else), `azurerm_storage_account.sa` (create), `azurerm_key_vault.kv` (update), `azurerm_network_security_group.nsg` (create, references only the group)
- [X] T004 [P] Create the synthetic plan `testdata/plans/diagram/arch-gcp.json` (provider `registry.terraform.io/hashicorp/google`): `google_compute_network.vpc` (create), `google_compute_subnetwork.sub` (create, `network` references the network), `google_compute_instance.vm` (create, `network_interface` references the subnetwork), `google_storage_bucket.b` (create), `google_pubsub_topic.t` (create), `google_service_account.sa` (no-op)
- [X] T005 [P] Create the synthetic plan `testdata/plans/diagram/arch-modules.json` with module calls and outputs: root module calls `module.network` (creates `aws_vpc.main` and `aws_subnet.a`, `aws_subnet.b`; outputs `vpc_id` and `subnet_ids` referencing them) and `module.app` (input `subnet_id` expression references `module.network.subnet_ids`; its `aws_instance.srv` uses `var.subnet_id`); a counted subnet `aws_subnet.counted[0..2]` in `module.network`; a pair of module variables that reference each other (a cycle through `var.x` and `var.y`); resources in `module.app` that reference only `local.x` (unresolved, goes to a group)
- [X] T006 Copy the four plans byte for byte from `testdata/plans/diagram/arch-aws.json`, `arch-azure.json`, `arch-gcp.json` and `arch-modules.json` to `examples/` and map each in `exampleSources` of `cmd/tf2report/examples_test.go` (for example `"arch-aws.json": "diagram/arch-aws.json"`); run `go test ./cmd/tf2report -run TestExamples`, which requires every file of `examples/` to be listed and identical to its fixture

**Checkpoint**: baseline green; the four fixtures decode with `terraform.NewParser().ParseFile`.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: the parsed fields, the new `Scene` types, the kind tables and the relation resolver that
every story needs.

**CRITICAL**: no story work starts before this phase is complete.

- [X] T007 [P] Add `Expressions map[string]any` to `ModuleCall` and `Outputs map[string]ConfigOutput` to `ConfigModule` (new `ConfigOutput struct { Expression any }`), all JSON-tagged and optional, in `pkg/terraform/configuration.go`; the tolerant `UnmarshalJSON` of `Configuration` must still drop a section that does not match; add `References()` equivalents for a module call input and for an output (reuse `collectReferences`); extend `pkg/terraform/configuration_test.go` (table-driven: plan with outputs and module inputs, plan without them, malformed shapes must not fail the parse)
- [X] T008 [P] Add `Output string` to `Reference` in `pkg/terraform/reference.go`: for `module.C.out` and `module.C.out[0].attr` it holds `out` (third token), empty otherwise; existing fields and callers unchanged; extend `pkg/terraform/reference_test.go` (cases: `module.net.subnet_ids`, `module.net`, `module.net.subnet_ids[0]`, `aws_vpc.main.id`, `var.x`)
- [X] T009 Extend `pkg/diagram/scene.go`: add `type View int` with `ViewModules` (zero value) and `ViewArchitecture`, `Options.View`, `Scene.View View` (set by `Build`, read by `Layout`), `ContainerKind` values `KindNetwork`, `KindSubnet`, `KindGroup`, and `Container.Backing *Node`, `Container.Placeholder bool`, `Container.Group ResourceKind`, `Node.Backs *Container` exactly as in data-model.md; update the doc comments (a backed node stays in `Scene.Nodes`); no behavior change
- [X] T010 [P] Create `pkg/diagram/kind.go`: `ResourceKind` with constants `ResNetwork`, `ResSubnet`, `ResCompute`, `ResData`, `ResStorage`, `ResNetworking`, `ResSecurity`, `ResMessaging`, `ResObservability`, `ResEdge`, `ResOther` (string values `network`, `subnet`, `compute`, `data`, `storage`, `networking`, `security`, `messaging`, `observability`, `edge`, `other`; no name collision with `ContainerKind` constants), the fixed group order and labels (`Compute`, `Data`, `Storage`, `Networking`, `Security and identity`, `Messaging`, `Observability`, `Edge and DNS`, `Other`), `Kind(resourceType string) ResourceKind` (total, never fails, order: family-id table, extended keyword heuristic, `other`), and the read-only tables of networks (`aws_vpc`, `azurerm_virtual_network`, `google_compute_network`), subnets (`aws_subnet`, `azurerm_subnet`, `google_compute_subnetwork`) and attachment kinds (`aws_network_interface`, `aws_db_subnet_group`, `aws_elasticache_subnet_group`, `aws_efs_mount_target`, `azurerm_network_interface`, `azurerm_private_endpoint`, `google_vpc_access_connector`), per research R-004 and R-005; a `//nolint:goconst` with explanation like `family.go` if needed
- [X] T011 [P] Create `pkg/diagram/kind_test.go`: table-driven `Kind` cases for AWS, Azure, GCP, Kubernetes and unknown types; a test that every family id used as a value in `serviceFamilies` and `kubernetesFamilies` maps to a kind other than the zero value (so a new icon cannot be added without a kind); tests of the group order and labels
- [X] T012 Create `pkg/diagram/arch_relations.go`: `resolveArchRelations(cfg *terraform.Configuration) []archRelation` where `archRelation{from, to string}` are config addresses with full module path and `to` is always a resource. Follow `var.X` through the instantiating call's input expression and `module.C.out` through the output expression of C, in the right module context, with a depth limit of 8 hops and a visited set per start reference; drop anything that does not end in a managed resource (locals, data, unknown); result sorted and de-duplicated; nil configuration gives no relation (research R-003). Does not modify `resolveRelations` or the default view
- [X] T013 Create `pkg/diagram/arch_relations_test.go` (table-driven, built from small in-test `terraform.Configuration` values and from `testdata/plans/diagram/arch-modules.json`): direct reference; `var.` through one and two module levels; `module.C.out` to a list output with several resources; a cycle through variables terminates; depth beyond 8 is dropped; `local.` dropped; data sources dropped; no configuration; deterministic order

**Checkpoint**: `go build ./... && go test ./pkg/terraform/... ./pkg/diagram/...` green; no golden file changed.

---

## Phase 3: User Story 1 - See the infrastructure as an architecture, not as a module tree (Priority: P1) 🎯 MVP

**Goal**: with `Options.View = ViewArchitecture`, networks are containers, subnets sit inside their
network, attached resources sit inside their subnet or network, the rest is in functional groups,
and the whole infrastructure is drawn; relations that are not containment are drawn as arrows, including the arrow to each subnet of a resource placed in its network (spec FR-003 to FR-008, FR-010, FR-012, FR-013, FR-017).

**Independent Test**: build the scene and render the svg for `testdata/plans/diagram/arch-aws.json` and
`testdata/plans/diagram/arch-azure.json` through the formatter option; check the containment and group tables of
the golden tests and open the images (quickstart steps 2 and 3, using the formatter in a test or a
temporary `--view` once US2 lands).

### Tests for User Story 1 (write first, they must fail)

- [X] T014 [P] [US1] Create `pkg/diagram/arch_place_test.go`: table-driven placement tests covering rule 1 to 6 of research R-006: network is a container; subnet inside its network, inside the first network by address when it references two, standalone when it references none; one subnet gives that subnet; several subnets of one network give the network; subnets of different networks give the first network by address; network reference without subnet gives the network; attachment gives the attachment's container (one level only); a direct subnet reference wins over an attachment; a resource referencing a non-attachment resource in a network is NOT placed in the network (a DNS record pointing to a load balancer); a counted subnet behaves as several subnets of one network; a deleted resource goes to its group
- [X] T015 [P] [US1] Create `pkg/diagram/arch_build_test.go`: from `testdata/plans/diagram/arch-aws.json`, `arch-azure.json`, `arch-gcp.json`, `arch-modules.json` (same directory) assert each resource appears exactly once in exactly one container (member or backing header), container ids unique and depth-first, no empty group, `KindGroup` containers have no children, top-level order (networks by address, standalone subnets, groups in fixed order), module path never decides the container (resources of `module.app` sit in subnets created by `module.network`), and a table of the expected container of every resource of the four fixtures (SC-008); a network or subnet with no drawn member is still drawn when not filtered; a guard test that `pkg/diagram` does not import `pkg/report` (FR-013, for example through `go list -deps`)
- [X] T016 [P] [US1] Create `pkg/diagram/arch_layout_test.go`: sibling child containers are placed side by side and wrap (at most 3 child containers per row, the fourth starts a new row), no container or node rectangle overlaps another (assert over all fixtures and a generated 60-subnet scene), a backed node's box equals the header strip of its container, output is deterministic over two runs, layout never reads `Node.Detail` (equal geometry with and without details)
- [X] T017 [P] [US1] Edit `pkg/diagram/select_test.go` (add cases): with `ViewArchitecture` and no filter no-op resources are selected, data sources and `read` stay out; with a type filter or an action filter the selection equals the default view's; `ViewModules` selection is unchanged
- [X] T018 [P] [US1] Create `pkg/report/svg_arch_golden_test.go` and golden files `pkg/report/testdata/svg_arch_aws.golden`, `svg_arch_azure.golden`, `svg_arch_gcp.golden`, `svg_arch_modules.golden` (use the `-update` convention of the existing golden tests; review every byte of the first run): the architecture view of the four fixtures through `NewSVGFormatter(SVGOptions{View: ...})`; plus assertions that the image is well-formed XML, contains the group labels in the fixed order, and shows each resource once
- [X] T019 [P] [US1] Create `pkg/diagram/arch_edges_test.go`: edges are the relations of `resolveArchRelations` between drawn nodes; no edge from or to a deleted node; no edge from a node not drawn; no edge that only repeats containment (to the subnet or network that holds the node, or the network of its subnet); the load balancer in the network has one edge to each subnet; edges across containers kept; no edge ends at a module container; deduplicated and sorted by (from, to); an edge to a backed node ends on the right side of its header strip (assert the last route point against the header box, no change for the default view)

### Implementation for User Story 1

- [X] T020 [US1] Edit `pkg/diagram/select.go`: `Select` skips no-op resources only when `!opts.ActionFiltered && !(opts.View == ViewArchitecture && !opts.TypeFiltered)` (research R-009); keep `drawable` and `statusOf` as they are
- [X] T021 [US1] Create `pkg/diagram/arch_place.go`: the placement function implementing research R-006 steps 1 to 5 (inputs: nodes by config address, `[]archRelation`, kind tables; output: per node `placement{network, subnet *Container; group ResourceKind}`); dedupe referenced subnets by container before counting; first by alphabetical address wherever several networks qualify; one level of attachment only; deterministic (sort before iterating)
- [X] T022 [US1] Create `pkg/diagram/arch_build.go`: `buildArchitecture(nodes []*Node, rels []archRelation) []*Container` building network containers (with `Backing` and `Node.Backs` set), subnet containers nested in their network or standalone, then `KindGroup` containers in the fixed order (no empty group, `Group` set, nodes only, no children); assign ids depth-first after sorting; labels: backing resource name for networks and subnets, fixed group label for groups
- [X] T023 [US1] Create `pkg/diagram/arch_edges.go`: `archEdges(rels []archRelation, byConfig map[string][]*Node, drawn map[string]bool, nodeContainer ...) []Edge` expanding relations to every instance, dropping delete ends, undrawn starts, self edges and containment-only edges (R-010); finish with the existing `finalizeEdges` (the wiring in `Build` is T024); edges ending at a backed node end on its header strip in `routeEdges` (`pkg/diagram/routing.go`, no behavior change for the default view)
- [X] T024 [US1] Edit `pkg/diagram/build.go`: dispatch on `opts.View` after node selection: the `ViewModules` path stays exactly as today; for `ViewArchitecture` use `resolveArchRelations`, no dependency context (no `context` set), `buildArchitecture` for containers; edges from `archEdges` (T023) set in `Scene.Edges`; set `Scene.View = opts.View`; `Scene.Statuses`, `Empty` and ids as today
- [X] T025 [US1] Create `pkg/diagram/arch_layout.go`: `layoutArchitecture(s *Scene)` per research R-011: top-level containers stacked vertically from the origin; inside a container direct nodes first (reuse `arrangeNodes`: grid, or layered columns when two nodes are linked), then child containers side by side, at most 3 per row (research R-011); a backed container reserves its header strip and sets the backing node's `X, Y, W, H` to that strip; fills `Scene.Width/Height`; `Layout` dispatches to it when `s.View == ViewArchitecture` (explicit field set by `Build`) and the default path stays untouched
- [X] T026 [US1] Edit `pkg/report/svg.go` and `pkg/report/svg_render.go`, `pkg/report/svg_style.go`: add `SVGOptions.View diagram.View` passed into `diagram.Options`; draw `<g class="container network|subnet|group">` with rect, header and `<title>`; for a backed container draw the backing resource's icon, name, status symbol and border style in the header and give it the resource tooltip of spec 003 (the node is not drawn as a standalone box when `Backs != nil`); group header shows the fixed label and the resource count and no status symbol; styles use the existing tokens (research R-012); text escaped through the existing helper; `ViewModules` rendering unchanged
- [X] T027 [US1] Run the US1 tests and update the golden files from T018 only after reviewing each image; run the whole suite and confirm no pre-existing golden file changed (`git status pkg/report/testdata`)

**Checkpoint**: User Story 1 is functional through the formatter option: containment, groups, whole infrastructure, deterministic output.

---

## Phase 4: User Story 2 - Choose the view without losing the existing one (Priority: P2)

**Goal**: `--view modules|architecture`, `diagram_view`, `TF2REPORT_DIAGRAM_VIEW`; the default output is
identical to before; an unknown value is rejected; other formats ignore it (FR-001, FR-002, FR-014).

**Independent Test**: quickstart steps 1 and 6.

### Tests for User Story 2

- [X] T028 [P] [US2] Create `pkg/report/view_test.go`: `ParseView` accepts `modules` and `architecture` (and the empty string as `modules`), rejects anything else with the message `invalid view: <value> (supported: modules, architecture)`
- [X] T029 [P] [US2] Edit `pkg/config/loader_test.go` and `pkg/config/types_test.go`: default `diagram_view` is `modules`; file key, `TF2REPORT_DIAGRAM_VIEW` and precedence (env over file, default last)
- [X] T030 [P] [US2] Create `cmd/tf2report/view_test.go` (black-box, like `svg_test.go`): no option and `--view modules` give identical bytes and equal the pre-feature output for `examples/svg-network.json`; `--view architecture` differs only in grouping and keeps the same resources; unknown value exits non-zero with the exact message before the plan file is read (prove it with a missing plan path: the error is the view error, not "plan file not found"); `--view architecture` with `-f markdown` leaves the output unchanged and, with `-v`, writes `--view is ignored: it only applies to the svg format` on stderr; `TF2REPORT_DIAGRAM_VIEW=architecture` and the config key select the view; the flag wins over both

### Implementation for User Story 2

- [X] T031 [P] [US2] Create `pkg/report/view.go`: `ParseView(s string) (diagram.View, error)` next to `ParseFormat` (research R-002)
- [X] T032 [P] [US2] Edit `pkg/config/types.go` and `pkg/config/loader.go`: `DiagramView string` with `mapstructure:"diagram_view"`, default `modules` in `NewConfig` and `setDefaults`; environment binding like the other keys; `pkg/config` must not import `pkg/diagram`
- [X] T033 [US2] Edit `cmd/tf2report/main.go` and `cmd/tf2report/formatter.go`: add the `--view` flag with the help text of the contract and override `cfg.DiagramView`; call `report.ParseView` right after the flag overrides and before the plan path is checked or the file read (the format is still parsed where it is today, so existing error order is unchanged); pass the view in `SVGOptions`; in `newFormatter` write the verbose notice for a non-svg format when the view is `architecture`; `cmd` holds no grouping logic
- [X] T034 [US2] Run `pre-commit run cli-helper --all-files` (or `make` target if present) so `docs/github-pages/static/helper.out` is regenerated with `--view`, and commit it

**Checkpoint**: Stories 1 and 2 work end to end from the command line; default output byte-identical.

---

## Phase 5: User Story 3 - Keep change status, causes and relations in the architecture view (Priority: P2)

**Goal**: same status cues, icons and tooltips on every resource; filters behave as in the default
view; placeholders for hidden networks and subnets (FR-009, FR-010, FR-011, FR-015).

**Independent Test**: quickstart steps 3 (filter case) and 7 (safety); compare both views on the
same plan.

### Tests for User Story 3

- [X] T035 [P] [US3] Create `pkg/diagram/arch_placeholder_test.go`: with a type or action filter that hides the network or subnet, a selected resource still sits in a `Placeholder` container labeled with the config address, dashed, `Backing == nil`, no status; no placeholder when the container is drawn; containers left empty by a filter are not drawn; a placeholder never appears with no filter
- [X] T036 [P] [US3] Create `pkg/report/svg_arch_test.go`: for every status the node has the same class, symbol, border style and tooltip text in both views; tooltips of backed containers equal the node tooltip; the image contains no value that the default view would not contain for the same options (search for the `SYNTHETIC-SECRET-` and `synthetic-plain-` strings of the fixtures with and without `--show-values`); escaping of hostile names in group, placeholder and container labels; filters give the same selected set in both views
- [X] T037 [P] [US3] Edit `pkg/report/svg_safety_matrix_test.go` and `pkg/report/svg_geometry_test.go`: run the existing safety matrix and the geometry-equality test over `ViewArchitecture` as well

### Implementation for User Story 3

- [X] T038 [US3] Edit `pkg/diagram/arch_build.go`: create `Placeholder` containers (research R-008) when a drawn node's placement names a network or subnet config address with no drawn node; the label comes from the configuration (`type.name`), the plan's `resource_changes` is already filtered; no status, no family, no `Backing`; a placeholder subnet is nested in the placeholder of its network when the configuration links them
- [X] T039 [US3] Edit `pkg/report/svg_render.go` and `pkg/report/svg_style.go`: draw `class="container placeholder"` with a dashed muted border, the address as label, a `<title>` with the address and no status symbol; groups' tooltip shows the label and the count
- [X] T040 [US3] Run the US3 tests, review and refresh goldens only for the new architecture files, and confirm again that no default-view golden changed

**Checkpoint**: Stories 1 to 3 work; both views agree on statuses, tooltips and filters.

---

## Phase 6: User Story 4 - Place every resource predictably, even when it matches no known pattern (Priority: P3)

**Goal**: unknown providers and types, plans without configuration, cycles and empty plans produce a
valid image in the architecture view (FR-006, FR-012, FR-016, SC-005, SC-007).

**Independent Test**: quickstart steps 5 and 7.

### Tests for User Story 4

- [X] T041 [P] [US4] Create `pkg/diagram/arch_fallback_test.go`: unknown provider and unknown type go to a group guessed from the name or to `Other`; the legacy plan (`testdata/plans/legacy-format.json`) gives functional groups only, no containment, no edges; a plan with no change (`testdata/plans/terraform/no-changes.json`) draws all managed resources as no-op, and an empty plan sets `Scene.Empty` with the same message as the default view; a reference cycle through variables and through resources terminates; a deleted network gives a container and a deleted subnet a standalone container (research R-006)
- [X] T042 [P] [US4] Edit `pkg/report/svg_scale_test.go`: add an architecture-view case on a generated plan of 300 resources (one network, 20 subnets, mixed kinds, relations through two module levels) asserting under 2 seconds and well-formed output; edit `pkg/report/fixtures_golden_test.go` or add a table test that renders every plan of `examples/` and `testdata/plans/` that the parser accepts today (skip the real plans with boolean sensitivity flags, a Known Gap of spec 001) in the architecture view without error and with valid XML (SC-005)

### Implementation for User Story 4

- [X] T043 [US4] Fix whatever T041 and T042 reveal in `pkg/diagram/kind.go`, `arch_place.go`, `arch_build.go`, `arch_layout.go` (for example keyword gaps for messaging, observability and edge, `Other` fallback, empty-scene handling in `layoutArchitecture`); extend the keyword lists of `kind.go` only with whole `_`-separated tokens as `category` does
- [X] T044 [US4] Edit `pkg/report/svg_render.go` only if the empty-scene message differs between views; the architecture view must show the same explicit message and legend as the default view (FR-016)

**Checkpoint**: every plan the tool accepts produces a valid architecture image.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: documentation, gallery, gates, and the final validation.

- [X] T045 [P] Document the view in `README.md` and in `docs/github-pages/docs/OUTPUT_FORMATS.md` (grouping rules from the contract, the fixed group order, containment, difference with `modules`, limits: locals not followed, deleted resources have no containment, counted subnets), without emojis and without embedded example outputs
- [X] T046 [P] Document the option in `docs/github-pages/docs/USAGE.md` (`--view`) and `docs/github-pages/docs/CONFIGURATION.md` (`diagram_view`, `TF2REPORT_DIAGRAM_VIEW`), and mention the four new plans in `examples/README.md`
- [X] T047 [P] Edit `scripts/svg-samples.sh` so the gallery also renders the four `arch-*` plans in the architecture view (a second row per plan is enough); keep the script's existing behavior for the default view
- [X] T048 Re-read the Constitution Check of `specs/004-architecture-view-grouping/plan.md` against the final code (dependency arrows, no new dependency, fixtures synthetic, docs without emojis); no constitution amendment is expected; record the result in one line under the post-design re-check
- [X] T049 Run `gofmt -l .`, `goimports`, `go vet ./...`, `go test ./... -count=1` and `pre-commit run --all-files`; run `golangci-lint` if the configuration issue noted in spec 001 allows it; fix every finding in changed code (gocyclo 15, line length 140, documented exports)
- [X] T050 Run every step of `specs/004-architecture-view-grouping/quickstart.md` by hand and note the result; open `/tmp/aws.svg`, `/tmp/azure.svg` and `/tmp/modules-arch.svg` in a browser and check readability (SC-001, SC-002)
- [X] T051 Confirm `git status` shows no change to any pre-existing golden file and none to `CHANGELOG.md`; confirm `go.mod` and `go.sum` are untouched

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: no dependency; T002 to T005 are parallel; T006 comes after them.
- **Foundational (Phase 2)**: after Setup. T007, T008, T010, T011 parallel; T009 before T012 and everything in `pkg/diagram`; T012 needs T007 and T008; T013 needs T012 and the T005 fixture.
- **US1 (Phase 3)**: after Phase 2. Tests T014 to T018 and T019 parallel and failing first; T020, then T021, T022 (needs T021), T023 (needs T022), T024 (needs T020, T022 and T023), T025, T026 (needs T009 and T022); T027 last.
- **US2 (Phase 4)**: needs T009 only for `View`; it can start after Phase 2 in parallel with US1 (the flag then exercises the default path until US1 lands); T033 needs T031 and T032; T034 needs T033.
- **US3 (Phase 5)**: needs US1 (containers, edges and `Build` dispatch). T038 needs T022; T039 needs T026.
- **US4 (Phase 6)**: needs US1; most tests can be written during US1 and fixed in T043.
- **Polish (Phase 7)**: after the stories wanted for the release; T045 to T047 parallel.

### User Story Dependencies

- **US1 (P1)**: no dependency on other stories. It is the MVP and is exercised through the formatter option.
- **US2 (P2)**: independent of US1's internals; only exposes the option.
- **US3 (P2)**: builds on US1 containers; keeps behavior parity with the default view.
- **US4 (P3)**: hardens US1 for any plan.

### Within Each User Story

- Tests first, and they must fail before implementation.
- Types and tables before resolvers, resolvers before placement, placement before build, build before layout and rendering.
- Story complete (checkpoint) before the next priority.

### Parallel Opportunities

- Phase 1: T002, T003, T004, T005.
- Phase 2: T007, T008, T010, T011.
- US1 tests: T014, T015, T016, T017, T018, T019.
- US2: T028, T029, T030 then T031 and T032.
- US3 tests: T035, T036, T037.
- Polish docs: T045, T046, T047.

---

## Parallel Example: User Story 1

```bash
# Launch all tests for User Story 1 together:
Task: "Placement tests in pkg/diagram/arch_place_test.go"
Task: "Container tree tests in pkg/diagram/arch_build_test.go"
Task: "Layout tests in pkg/diagram/arch_layout_test.go"
Task: "Selection tests in pkg/diagram/select_test.go"
Task: "Golden tests in pkg/report/svg_arch_golden_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (baseline and fixtures).
2. Complete Phase 2: Foundational (parsed fields, types, kinds, relation resolver).
3. Complete Phase 3: User Story 1.
4. **STOP and VALIDATE**: the golden images of the four fixtures show networks, subnets, attached resources and groups; no default golden changed.
5. Demo from a test or a temporary build; then add the flag (US2) to make it usable by users.

### Incremental Delivery

1. Setup + Foundational: parser and model ready.
2. US1: the architecture exists (MVP).
3. US2: users can select it (first releasable increment, `feat:`).
4. US3: parity with the default view (status, filters, placeholders, arrows).
5. US4: hardening for any plan.
6. Polish: docs, gallery, gates.

### Parallel Team Strategy

After Phase 2: one developer on US1 (diagram and renderer), one on US2 (config, CLI, docs helper), then US3 and US4 on top of US1.

---

## Notes

- [P] tasks = different files, no dependencies.
- [Story] label maps the task to a user story for traceability.
- The default view and its goldens are the regression guard of SC-006: any change to one of them is a bug in this feature.
- Verify tests fail before implementing; commit after each task or logical group.

---

## Phase 8: Convergence

- [X] T052 Wrap the lines over 140 characters in `pkg/diagram/arch_relations_test.go`, `pkg/report/svg_arch_test.go`, `pkg/report/svg_scale_test.go` and `pkg/terraform/configuration_test.go` per the tasks.md conventions (partial)
- [X] T053 Run `goimports` (local prefix `github.com/germainlefebvre4/tf2report`) and check gocyclo 15 on the new `pkg/diagram/arch_*.go`, `kind.go` and `pkg/report` changes, using `golangci-lint` if its configuration loads, per T049 (partial)
