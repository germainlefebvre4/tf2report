---

description: "Task list for the diagram change details feature"
---

# Tasks: Diagram Change Details

**Input**: Design documents from `specs/003-diagram-change-details/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli-contract.md, quickstart.md

**Tests**: INCLUDED. The constitution (Principle III) requires tests in the same change: table-driven,
`t.Run`, success and error paths, golden-pinned output per representative plan, `t.Helper()` and
`t.Cleanup()`. Within each story, write the tests first and see them fail.

**Organization**: grouped by user story so each story is implemented, tested and demonstrated on
its own. Story order is the spec priority order (US1 P1, US2 P2, US3 P3).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: can run in parallel (different files, no dependency on an unfinished task)
- **[Story]**: US1 to US3, only inside the story phases
- Every task names the exact file(s). Paths follow `plan.md` (Source Code section).

## Conventions that apply to every task

- Go style per `.github/instructions/go.instructions.md`; run `gofmt` and `goimports` (local prefix
  `github.com/germainlefebvre4/tf2report`); wrap errors with `fmt.Errorf("...: %w", err)`; document
  exported symbols starting with the symbol name; comments in English; no `init()`.
- Standard library only. No new entry in `go.mod`.
- Keep each function under the gocyclo limit of 15 (split the diff walker and the tooltip composer
  into small functions); lines at most 140 characters.
- Fixtures are synthetic: invented values only. Secrets start with `SYNTHETIC-SECRET-`, plain values
  with `synthetic-plain-`, at least 6 characters long so that the safety tests can look for them.
- Output must be deterministic: no map iteration on any output path (sort first), no timestamps.
- A value that must not be shown (marked sensitive, masked by name, or any value without
  `--show-values`) MUST NEVER be copied into the `Scene` (research R-001).
- Layout and routing MUST NOT read `Node.Detail` (data-model V-7).
- Commit per logical group with Conventional Commits: `feat:` code, `test:` tests and fixtures,
  `docs:` documentation. Never edit `CHANGELOG.md`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: the synthetic fixture every later test relies on, and a green baseline.

- [X] T001 Run `make test` and `gofmt -l .` on the current tree and note the result; the refreshed golden files and the rewritten safety tests of this feature start from a green baseline
- [X] T002 Create the synthetic plan `testdata/plans/diagram/change-details.json` (format_version 1.2, provider `registry.terraform.io/hashicorp/aws`, a `configuration` section so one unchanged resource is drawn as dependency context, and no boolean `before_sensitive`/`after_sensitive`/`after_unknown` because the parser rejects them today). Resources: (1) `aws_instance.web` update with: plain change `instance_type` (`synthetic-plain-small` to `synthetic-plain-large`), nested `root_block_device[0].volume_size` 8 to 20, `monitoring` removed, a `tags` map added, a list `ebs_block_device` of 3 items becoming 4, `ami` unknown after apply (`after_unknown`), `license_key` marked sensitive in both sensitive trees, `admin_password` NOT marked but secret-looking (value `SYNTHETIC-SECRET-UNMARKED`), `description` with a value of 120+ characters, and `notes` with a value containing `<`, `&`, `"`, a line feed and a tab; (2) `aws_db_instance.main` update with `username` plain and `password` marked sensitive before and after; (3) `aws_instance.forced` replace (`["delete","create"]`) with `action_reason` `replace_because_cannot_update` and `replace_paths` `[["ami"],["root_block_device",0,"volume_type"]]`; (4) `aws_instance.tainted` replace with `replace_because_tainted` and no `replace_paths`; (5) `aws_instance.noreason` replace with neither; (6) `aws_s3_bucket.created` create and `aws_s3_bucket.gone` delete; (7) `aws_security_group_rule.allow_ingress_from_the_bastion_host_to_the_internal_load_balancer` update (a long name) and `aws_subnet.private[2]` update (an instance of a repeated resource); (8) `module.net.aws_vpc.main` update (a module container); (9) `aws_lambda_function.legacy` update whose `before`/`after` carry `api_token` changed and NO sensitivity keys at all (older format); (10) `aws_instance.many` update with 12 changed attributes `attr01` to `attr12`; (11) `aws_subnet.shared` no-op referenced by `aws_instance.web` in `configuration`. Every secret value starts with `SYNTHETIC-SECRET-`.

**Checkpoint**: `go test ./...` still green; the fixture decodes with `terraform.NewParser().Parse`.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: the parsed field, the `Detail` types and the sensitivity rules that every story needs.

**CRITICAL**: no story work starts before this phase is complete.

- [X] T003 [P] Write `pkg/terraform/paths_test.go`: table-driven tests for `AttributePaths` decoding: `[["ami"],["root_block_device",0,"volume_type"]]` gives two paths with a string step and an integer step; absent field gives an empty list; `null`, `[]`, `"text"`, `[["a"],[1.5]]`, `[[true]]` and `[{"a":1}]` NEVER make `Parse` of a whole plan fail and yield only the valid paths; a plan JSON with `replace_paths` still parses and fills `Change.ReplacePaths`
- [X] T004 Add `ReplacePaths AttributePaths` (`json:"replace_paths,omitempty"`) to `Change` in `pkg/terraform/types.go` and create `pkg/terraform/paths.go` with `AttributePaths` (a list of paths, a step being a string or an integer) and a tolerant `UnmarshalJSON` that never returns an error (research R-006); documented exported symbols; the baseline parser tests (`go test ./pkg/terraform/...`) still pass
- [X] T005 [P] Write `pkg/diagram/detail_sensitive_test.go`: table-driven tests of the sensitivity class of a path. Plan marks (research R-003): `true` at the path, at an ancestor, or anywhere below it, on the before tree or on the after tree, makes it `sensitive`; `classOf` takes the sensitivity trees as `any` values, so a bare `true` as the whole tree (root), or as a whole `before_sensitive`, makes everything sensitive (checked at unit level because `Change.BeforeSensitive` cannot hold a bare `true` until the Known Gap of spec 001 is fixed); nil, empty and malformed trees mean no mark. Masking by name (research R-004): masked: `password`, `db_password`, `Password`, `passwd`, `passphrase`, `pwd`, `secret`, `client_secret`, `token`, `auth_token`, `credentials`, `authorization`, `bearer`, `connection_string`, `connectionString`, `api_key`, `apiKey`, `private_key`, `access_key`, `primary_access_key`, a deeper path `settings[0].admin_password`, a map `secrets.anything`; not masked: `public_key`, `key_name`, `key_id`, a bare `key`, `monkey`, `tokenizer_name`, `instance_type`. A path both marked and secret-looking is `sensitive`
- [X] T006 Create `pkg/diagram/detail.go` with the types of `data-model.md`: `Detail` (`Reason string`, `Attributes []Attribute`), `Attribute` (`Path`, `Kind`, `Class`, `Old`, `New` strings), `AttrKind` (`AttrChanged`, `AttrAdded`, `AttrRemoved`, `AttrUnknown`; not `Kind*`, which `ContainerKind` already uses) and `Class` (`ClassPlain`, `ClassSensitive`, `ClassMasked`) with `String()` methods; add `Detail *Detail` to `Node` and `ShowValues bool` to `Options` in `pkg/diagram/scene.go`; replace the comment "No field holds a resource attribute value" with "A Detail holds no value marked sensitive or masked, and no value at all unless Options.ShowValues is set"; the old `Scene` contract sentence in `Build`'s comment is updated the same way
- [X] T007 Create `pkg/diagram/detail_sensitive.go`: `classOf(before, after any, path)` (the trees are `any` values, never `map[string]interface{}`) using the plan marks and `maskedName(path)` per research R-003 and R-004 (whole-token matching after splitting at `_`, `-`, spaces and camelCase; strong tokens `password passwd passphrase pwd secret token credential credentials authorization bearer`; adjacent tokens `connection` `string`; last token `key` with a preceding token that is not `public`); the vocabulary is read-only package-level data, no `init()`; makes T005 pass

**Checkpoint**: `go test ./pkg/terraform/... ./pkg/diagram/...` green; nothing draws a detail yet.

---

## Phase 3: User Story 1 - Read the full name and the cause of a change on hover (Priority: P1) MVP

**Goal**: hovering a resource shows its complete address and why it changes (attribute names, the
reason and forcing attributes of a replacement), never a value, and no box changes.

**Independent Test**: `./bin/tf2report -p testdata/plans/diagram/change-details.json -f svg`, open
it, hover each resource (quickstart check 1) and run `go test ./pkg/diagram/... ./pkg/report/...`.

### Tests for User Story 1

- [X] T008 [P] [US1] Write `pkg/diagram/detail_diff_test.go`: table-driven tests of the changed paths of an update (research R-002): changed scalar; nested `a.b[2].c` path notation (dots for keys, brackets for indexes); an attribute present after only is `added`, before only is `removed`, and a `null` side counts as absent; an added or removed map or list is ONE path, not one per leaf; both maps or both lists descend; scalar versus composite is `changed`; a path with `true` in `after_unknown` is `unknown` even when `after` lacks the key; equal values are not listed; order is alphabetical by path ("V-5: sorted by Path, a path appears once"); two attributes with the same name at different depths stay distinct; nil `before` or `after` do not panic; plus a `lookup(tree, path)` table for maps, lists, missing steps and out-of-range indexes
- [X] T009 [P] [US1] Write `pkg/diagram/detail_reason_test.go`: the table of research R-006 and `contracts/cli-contract.md` (`replace_because_tainted`, `replace_because_cannot_update`, `replace_by_request`, `replace_by_triggers`, an unknown reason such as `replace_because_new_thing` becomes `replace because new thing`, empty becomes `the plan gives no reason`)
- [X] T010 [P] [US1] Write `pkg/diagram/detail_test.go` for `Build`/`buildDetail` with `ShowValues` false: update node gets `Detail` with the changed paths and their classes; replace node gets `Detail.Reason` (never empty, "V-6") and, as `Attributes`, only the paths of `ReplacePaths` (a replace without paths has none); create, delete, no-op and context nodes have `Detail == nil` (FR-004); for every attribute `Old` and `New` are empty ("V-2: `ShowValues` is false => `Old` and `New` are empty on every attribute of the Scene"); a sensitive attribute keeps its name and class; a `replace_paths` entry that exists on neither side still appears in `Attributes`; each instance of a repeated resource (`aws_subnet.private[2]`) has its own `Detail` and, in T011, a tooltip that starts with its own complete address; the plan `change-details.json` yields the expected attribute lists per resource (SC-002: attributes equal exactly the attributes that differ in the plan)
- [X] T011 [P] [US1] Write `pkg/report/svg_tooltip_test.go` (composition, no SVG): exact text per status following `contracts/cli-contract.md`: create, delete, no-op context (address and `Status:` only); update with `Changed attributes (N):` and lines `- path`, `(added)`, `(removed)`, `(known after apply)`, `(sensitive)`, combined tags in the contract order; update with no difference prints `No attribute difference is reported by the plan.`; replace with `Reason:` plus `Forces replacement (N):`, and without paths `The plan gives no attribute that forces the replacement.`; limits (FR-011): at most 10 attribute lines then `and <M> more`, whole tooltip at most 1500 runes, a path never shortened, an address longer than the bound stays complete and lists no attribute but says how many are not shown; a container tooltip is the provider name or the full module path (FR-001)
- [X] T012 [P] [US1] Add to `pkg/diagram/layout_test.go` a test that `Layout` gives identical coordinates for a built scene and for the same scene with every `Node.Detail` set to nil and with a huge synthetic `Detail` (data-model V-7, FR-012)
- [X] T013 [P] [US1] Write `pkg/report/svg_geometry_test.go` (research R-010, SC-005): for every fixture of `testdata/plans/diagram/*.json` plus `change-details.json`, the document with its `<title>...</title>` elements and the node `role`/`tabindex` attributes removed is identical (a) with and without `ShowValues` once US2 exists (skip that arm until then, see T027) and (b) to the document rendered from the same plan after its attribute data (`before`, `after`, `after_unknown`, sensitive trees, `replace_paths`) is emptied so that every `Detail` has no attribute
- [X] T014 [P] [US1] Rewrite `TestSVG_NoAttributeValues` in `pkg/report/svg_safety_test.go` as `TestSVG_NoValuesByDefault` (SC-004, research R-011): over `terraform/sensitive.json`, `diagram/aws-network.json` and `diagram/change-details.json`, without `ShowValues`, no value found under before, after, before_sensitive, after_sensitive of the fixture (strings of 6 characters or more, and not equal to an address, type or name) appears in the image; attribute NAMES may appear; keep `TestSVG_Escaping` and extend it: the hostile attribute text of the fixture (`<`, `&`, `"`, line feed, tab, control characters) never breaks well-formedness (FR-013)

### Implementation for User Story 1

- [X] T015 [US1] Create `pkg/diagram/detail_diff.go`: `changedPaths(before, after, unknown any) []string` and `lookup(tree any, path []step) (value any, ok bool)` per research R-002 (functions of at most 15 cyclomatic complexity: split by map, list and scalar cases; `reflect.DeepEqual` after JSON decoding; sort paths); path text built as `a.b[2].c`; makes T008 pass
- [X] T016 [P] [US1] Create `pkg/diagram/detail_reason.go`: `reasonWords(actionReason string) string` with the read-only table of `contracts/cli-contract.md`; makes T009 pass
- [X] T017 [US1] Complete `pkg/diagram/detail.go` with `buildDetail(rc terraform.ResourceChange, opts Options) *Detail`: update uses `changedPaths`, replace uses `Change.ReplacePaths` (converted to the path text, a path given by `replace_paths` is never dropped: its kind follows its presence (`unknown` when `after_unknown` marks it, `added` or `removed` when it exists on one side only, otherwise `changed`), so a forcing attribute declared by the plan always appears (FR-003)), each attribute gets its `Kind` (from presence on before and after, and `after_unknown`) and its `Class` (T007); `Old`/`New` stay empty in this task (US2 fills them); other statuses return nil
- [X] T018 [US1] Edit `candidateNodes` in `pkg/diagram/build.go` (it receives `opts`) to set `Node.Detail = buildDetail(rc, opts)` for update and replace changes; keep the node order and ids unchanged; makes T010 and T012 pass
- [X] T019 [US1] Create `pkg/report/svg_tooltip.go`: constants `maxAttributes = 10`, `maxTooltipRunes = 1500` (research R-008); `nodeTooltip(n *diagram.Node) string` and `containerTooltip(c *diagram.Container) string` producing the exact grammar of `contracts/cli-contract.md` (status words from `statusStyles`, tags in the contract order, `and <M> more`, budget handling that never cuts the address nor a path); no value formatting yet; makes T011 pass
- [X] T020 [US1] Edit `pkg/report/svg_render.go`: in `writeNode` replace `esc(n.Address)` by `esc(nodeTooltip(n))` and add `role="img"` and `tabindex="0"` to the node `<g>` (title stays the first child); in `writeContainer` add `<title>` as the first child with `esc(containerTooltip(c))`; do NOT change any geometry code (`documentSize`, rects, text positions, `truncate` calls); makes T013(b) and T014 pass
- [X] T021 [US1] Refresh the golden files with the existing `-update` flag (`go test ./pkg/report/ -run 'Golden' -update`) and review EVERY diff: the only changes allowed are `<title>` lines and the node `<g>` attributes `role` and `tabindex` (research R-010); run `git diff --stat pkg/report/testdata` and spot-check one node and one container; commit the refreshed files with the tests

**Checkpoint**: user story 1 works alone: tooltips with address, status, causes and reasons, no value, no geometry change; `go test ./...` green.

---

## Phase 4: User Story 2 - See the values that changed, according to their sensitivity (Priority: P2)

**Goal**: with `--show-values` the tooltip also shows previous and new values of plain attributes;
sensitive and secret-looking values are never shown.

**Independent Test**: quickstart check 2: `--show-values` shows `synthetic-plain-` values, never any
`SYNTHETIC-SECRET-` value; without the flag nothing is shown (check 1).

### Tests for User Story 2

- [X] T022 [P] [US2] Write `pkg/diagram/detail_value_test.go`: table-driven tests of `displayValue` (research R-005): string quoted `"t3.micro"`; control characters, line feeds and tabs become a space; a string longer than 40 runes is cut to 40 runes of content and ends with a single ellipsis character ("V-4: `Old` and `New` contain no control character and no line break; their content is at most 40 runes, cut with an ellipsis; a composite value is a summary (`[3 items]`, `{4 keys}`), never its content"); numbers in shortest decimal form (`8`, `20`, `0.5`, `1000000`); `true`/`false`; `null`; `[1 item]`, `[3 items]`, `{1 key}`, `{4 keys}`; multi-byte runes are not cut in the middle
- [X] T023 [P] [US2] Extend `pkg/diagram/detail_test.go` with `ShowValues` true: a plain changed attribute has `Old` and `New`; added has `New` only, removed has `Old` only; `unknown` keeps `Old` and has an empty `New` ("V-3: `Kind` is `unknown` => `New` is empty"); a `sensitive` attribute and a `masked` attribute have empty `Old` and `New` ("V-1: `Class` is `sensitive` or `masked` => `Old` and `New` are empty"); the attribute under a secret-looking name that the plan does NOT mark (`admin_password` of the fixture and `api_token` of the resource without any sensitivity keys) is masked; a structured value is a summary
- [X] T024 [P] [US2] Extend `pkg/report/svg_tooltip_test.go` with values: `: "old" -> "new"` for changed, `: "new"` for added, `: "old"` for removed, `: "old" -> known after apply` for unknown with an allowed old value and nothing otherwise, tag `masked` only with values shown, never a value for a `sensitive` or `masked` attribute, and without `ShowValues` the same attributes show no value
- [X] T025 [P] [US2] Add `TestSVG_NeverWithheldValues` to `pkg/report/svg_safety_test.go` (SC-003, research R-011): the oracle is written IN THE TEST with its own tree walk and its own secret-name check (do not call production code): it collects every value that is under a `true` of `before_sensitive`/`after_sensitive` or under a secret-looking name, for `terraform/sensitive.json`, `terraform/provider-sensitive.json`, `opentofu/sensitive.json`, `diagram/change-details.json` and `sensitive.json`; with `ShowValues` true and false and every option set none of them (6 characters or more) appears in the image; also assert `SYNTHETIC-SECRET-UNMARKED` never appears and that a `synthetic-plain-` value appears with `ShowValues` and not without
- [X] T026 [P] [US2] Update `pkg/report/svg_safety_matrix_test.go`: add `"show values"` and `"show values + action filter"` option sets (`SVGOptions{ShowValues: true}`); for each fixture and option set the image is well-formed, deterministic (two renders identical, FR-017) and obeys the two rules (no value at all without `ShowValues`, no withheld value with it); keep the identifier exception; review `pkg/report/safety_test.go` (other formats) and leave it unchanged unless it asserts something about svg
- [X] T027 [US2] Enable arm (a) of `pkg/report/svg_geometry_test.go` (T013): the document stripped of titles and node attributes is identical with and without `ShowValues` for every fixture (SC-005)
- [X] T028 [P] [US2] Write `cmd/tf2report/svg_values_test.go` using `runCLI`: `--show-values` with `-f svg` exits 0, stderr empty, output contains `synthetic-plain-` and no `SYNTHETIC-SECRET-`; the same without the flag contains neither (G-1); `--show-values` with `-f json` and `-f markdown` leaves stdout byte-identical to the run without it and stays silent on stderr; with `-v` stderr has exactly one line `--show-values is ignored: it only applies to the svg format`; the flag has no short form; setting `TF2REPORT_SHOW_VALUES=true` or a config key `show_values: true` does NOT turn values on (research R-009; first check how the configuration loader treats an unknown key `show_values`, and if it rejects it drop that sub-case and keep the environment-variable one); filters: `--action update -f svg --show-values` shows tooltips of the resources it draws (FR-018)

### Implementation for User Story 2

- [X] T029 [P] [US2] Create `pkg/diagram/detail_value.go`: `displayValue(v any) string` per research R-005 (rune-safe cut, `strconv.FormatFloat(v, 'f', -1, 64)`, summaries with singular forms); makes T022 pass
- [X] T030 [US2] Complete `buildDetail` in `pkg/diagram/detail.go`: when `opts.ShowValues` is true and the class is plain, fill `Old` from `before` and `New` from `after` through `lookup` and `displayValue`; never for `sensitive`/`masked`; `New` stays empty for `unknown`; makes T023 and T027 pass; the safe order is: decide the class first, read a value only after the class says plain
- [X] T031 [US2] Edit `pkg/report/svg_tooltip.go`: write the `<values>` part of an attribute line per `contracts/cli-contract.md` and add the `masked` tag only when values are shown, read from `Scene.ShowValues` (a field set by `Build` from `Options.ShowValues`, added in this task to `pkg/diagram/scene.go` and `pkg/diagram/build.go`); makes T024 pass
- [X] T032 [US2] Edit `pkg/report/svg.go` (`SVGOptions.ShowValues` with a doc comment saying values of non-sensitive attributes only, default off) and pass it in `diagram.Options{... ShowValues: f.opts.ShowValues}`
- [X] T033 [US2] Edit `cmd/tf2report/main.go` and `cmd/tf2report/formatter.go`: add `--show-values` (`BoolVar`, no short form, help text `show previous and new values of non-sensitive attributes in svg tooltips (hidden by default)`), NOT read from viper or the environment; group the svg-only flags in a small struct (for example `svgFlags{iconsDir string; showValues bool}`) so that `newFormatter` keeps a short signature; with a format other than `svg` and `--verbose` print one line `--show-values is ignored: it only applies to the svg format` (same style as `--icons-dir`, and a notice only when the flag is set); makes T028 pass; update the existing `newFormatter` callers and tests
- [X] T034 [US2] Add a golden for the values mode in `pkg/report/svg_golden_test.go` (`aws_network` or `change_details` with `ShowValues: true`) and a golden `svg_change_details.golden` for the default mode; refresh with `-update`, review the diff (only `<title>` content), and confirm by `grep -c 'SYNTHETIC-SECRET' pkg/report/testdata/svg_change_details*.golden` that the count is 0

**Checkpoint**: user stories 1 and 2 work: names by default, plain values on request, secrets never.

---

## Phase 5: User Story 3 - Keep the diagram readable and usable on every medium (Priority: P3)

**Goal**: the visible diagram is the same everywhere; where there is no tooltip nothing is lost;
tooltips stay bounded; assistive technology gets the same text.

**Independent Test**: quickstart checks 3, 5 and 6.

### Tests for User Story 3

- [X] T035 [P] [US3] Add `pkg/report/svg_medium_test.go` (FR-014): for each fixture, remove every `<title>` element from the document and assert that the legend, every node name and type text, every container label, every edge path and every icon `<use>` is still present and unchanged compared with the same stripping of a document rendered without details; assert that no visible `<text>` content exists only inside a `<title>`
- [X] T036 [P] [US3] Add `pkg/report/svg_a11y_test.go` (FR-015, US3 AC4): every node `<g>` has `role="img"`, `tabindex="0"` and a `<title>` as its first child whose text equals `nodeTooltip(n)`; every container `<g>` has a `<title>` first child; no element carries an `on*` attribute, a `<script>` or an external `href` (FR-013); well-formedness via `encoding/xml`
- [X] T037 [P] [US3] Extend `pkg/report/svg_scale_test.go` (SC-006): a generated plan of 300 updated resources with 30 changed attributes each (and one with `ShowValues`) renders in under 2 seconds, every `<title>` is at most 1500 runes (an untouched long address excepted), and the document stays under 600 KB (300 tooltips of at most 1500 runes, research R-008)
- [X] T038 [P] [US3] Add to `pkg/report/svg_tooltip_test.go` only what T011 does not cover: determinism of tooltips (the same plan rendered twice gives identical tooltips, FR-017) and a plan of 30 attributes with long paths where the 1500 bound stops the list before 10 lines (the cases exactly 10 and 11 attributes are in T011; do not duplicate them)

### Implementation for User Story 3

- [X] T039 [US3] Run T035 to T038. They are expected to pass with the US1 and US2 implementation (the structure already guarantees them); for each failure fix the cause in `pkg/report/svg_tooltip.go` or `pkg/report/svg_render.go` without touching geometry code; record in the task notes that the geometry and medium tests were green on the first run or what had to change (NOTE: T035 to T038 were green on the first run, no change was needed)

**Checkpoint**: all three stories independently verified; limits, medium independence and accessibility are pinned by tests.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: documentation, spec 002 supersession, regenerated help, final gates.

- [X] T040 [P] Update `docs/OUTPUT_FORMATS.md` (SVG section, lines 135 and 188): replace the lines "Only addresses, types, names, providers and statuses; never attribute values" and "The diagram carries addresses ... never attribute values" with the tooltip content per status (create/delete/context: address and status; update: changed attribute names; replace: reason and forcing attributes), the sensitivity policy (sensitive never shown, secret-looking names masked, values hidden by default), `--show-values`, the fixed limits (10 attributes, 40 runes per value, 1500 runes per tooltip), the note that viewers without tooltips lose only the details, and a clear warning that a shared image may reveal infrastructure details and, with `--show-values`, plain values (FR-019); no emojis, no example output embedded
- [X] T041 [P] Update every stale statement found by `git grep -n -i "attribute value"`: `docs/USAGE.md:104`, `docs/github-pages/docs/usage.md:234`, `docs/github-pages/docs/output-formats.md:344`, `README.md:134` (the sentence "never attribute values" becomes the tooltip and `--show-values` description), `docs/API.md:178` and `docs/github-pages/docs/development/api-reference.md:209` ("The Scene carries no attribute value" becomes "A Detail never holds a sensitive or masked value, and no value unless Options.ShowValues is set"); add `--show-values` to the flag tables of `docs/USAGE.md`, `docs/github-pages/docs/usage.md` and the README if they list flags; example plans stay in `examples/`, no example output is embedded
- [X] T042 Regenerate `docs/github-pages/static/helper.out` through the `cli-helper` pre-commit hook (or the command it runs) and check that `--show-values` is listed (Constitution IV)
- [X] T043 [P] Mark the superseded rule in spec 002: in `specs/002-svg-resource-diagram/spec.md` add to FR-017 and SC-005 the sentence "Superseded by specs/003-diagram-change-details FR-016: the image may contain attribute names, causes and, on request, non-sensitive values; it never contains a sensitive or masked value", and add the same pointer to the "never attribute value" lines of `specs/002-svg-resource-diagram/contracts/cli-contract.md`; edit nothing else there
- [X] T044 Quality gates: `make fmt` (no diff after), `goimports -local github.com/germainlefebvre4/tf2report -l .` (no output; goimports is not installed here, `gofmt -l` is clean), `go vet ./...`, `gocyclo -over 15 pkg cmd` if installed (the new functions are under the limit; `run()` in `cmd/tf2report/main.go` was already above it before this feature and is not a regression), `go test ./...` green, `go test -race ./pkg/...` green
- [X] T045 Run the quickstart (`specs/003-diagram-change-details/quickstart.md`) checks 1 to 7 against a fresh `make build`, hover the hostile, long-name, replaced and module resources in a browser, and fix any mismatch between the contract and the behavior in the code (not in the contract unless the contract is wrong) (NOTE: checks 1 to 4 and 7 ran against the built binary and pass; check 5 is covered by `svg_medium_test.go`; the browser hover was not done, the Chrome tool cannot open file:// URLs, so it stays for the user)
- [X] T046 Final consistency pass: `git grep -n -i "attribute value"` shows no statement that contradicts this feature; the remaining matches are the other formats (spec 001 statements and tests), the explicitly superseded lines of spec 002 (marked in T043), code comments about XML attribute values, and the constitution sentence, which stays valid; `git status` shows no stray file; commits follow Conventional Commits (`feat:` for code and flag, `test:` for fixture and tests, `docs:` for documentation)

---

## Dependencies & Execution Order

### Phase dependencies

- **Phase 1 (Setup)**: none. T002 (fixture) is needed by every later test.
- **Phase 2 (Foundational)**: after T002. Blocks all stories (types, `ReplacePaths`, sensitivity).
- **Phase 3 (US1)**: after Phase 2. Independent of US2 and US3.
- **Phase 4 (US2)**: after Phase 2; touches files US1 also touches (`detail.go`, `svg_tooltip.go`), so run it after US1 to avoid conflicts.
- **Phase 5 (US3)**: after US1 (and US2 for the `ShowValues` arms).
- **Phase 6 (Polish)**: after the stories it documents; T043 and T040 to T041 can start once the behavior is decided (they depend on no code).

### Within a story

Tests first, seen failing (T008 to T014 before T015 to T020); the golden refresh (T021) after the
renderer edit; `detail.go` tasks (T006, T017, T030) are sequential because they edit one file;
`svg_tooltip.go` tasks (T019, T031) are sequential.

### Task to requirement map

| Requirement | Tasks |
|-------------|-------|
| FR-001 | T011, T019, T020 |
| FR-002 | T008, T010, T015, T017 |
| FR-003 | T009, T010, T011, T016, T017, T019 (T004 for the data) |
| FR-004 | T010, T011, T018 |
| FR-005 | T005, T007, T025 |
| FR-006, FR-007 | T014, T023, T030, T033 |
| FR-008 | T008, T023, T024 |
| FR-009 | T005, T007, T023, T025 |
| FR-010 | T022, T029 |
| FR-011 | T011, T019, T037, T038 |
| FR-012 | T012, T013, T027 |
| FR-013 | T014, T036 |
| FR-014 | T035 |
| FR-015 | T020, T036 |
| FR-016 | T014, T025, T026, T040, T043, T046 |
| FR-017 | T026, T038 |
| FR-018 | T028 |
| FR-019 | T040, T041 |
| SC-001 to SC-008 | T011/T020, T010, T025, T014/T028, T013/T027, T037, T045, T026 |

---

## Parallel Examples

```text
Phase 2:  T003 (paths test)  with  T005 (sensitivity test);  then T004, T006, T007 in order
US1 tests: T008, T009, T010, T011, T012, T013, T014 all in different files, run together
US1 code:  T015 then T017/T018 (same package) ; T016 in parallel with T015 ; T019 after T017
US2 tests: T022, T023, T024, T025, T026, T028 together ; code: T029 in parallel, T030 -> T031 -> T032 -> T033
US3 tests: T035, T036, T037, T038 together
Polish:    T040, T041, T043 together
```

## Implementation Strategy

### MVP first (User Story 1)

1. Phases 1 and 2, then US1 (T008 to T021). Stop: the tooltips already answer "what is this
   resource and why does it change" with no value, which is the safe half of the request and is
   shippable on its own.
2. Validate with quickstart checks 1, 3 and 5.

### Incremental delivery

1. US2 adds the opt-in values (T022 to T034); validate quickstart check 2 and the safety matrix.
2. US3 pins readability, medium independence, accessibility and scale (T035 to T039).
3. Polish (T040 to T046) before the pull request.

### Notes

- Every value-related rule has a test whose oracle does not call the production code (T025).
- Golden files change only on `<title>` and node attributes; any other diff is a regression (T021).
- The Known Gap of spec 001 (boolean sensitivity maps, plain-value outputs) is out of scope; the
  fixture avoids those shapes on purpose (T002).
