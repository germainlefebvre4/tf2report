# Quickstart: validating the diagram change details

Runnable checks that prove the feature end to end once implemented. They use only local files and
the synthetic fixture `testdata/plans/diagram/change-details.json` (every value in it is
invented: secrets start with `SYNTHETIC-SECRET-`, plain values with `synthetic-plain-`). Contracts: [contracts/cli-contract.md](contracts/cli-contract.md); entities:
[data-model.md](data-model.md).

## Prerequisites

- Go as declared in `go.mod`, repository checked out on this feature's branch.
- A browser to hover the result. No Terraform CLI, network or credentials.

```bash
make build            # builds ./bin/tf2report (see the Makefile)
make test             # go test ./...
```

## 1. Names and causes, no values (user story 1, FR-001 to FR-004, FR-007)

```bash
./bin/tf2report -p testdata/plans/diagram/change-details.json -f svg > /tmp/details.svg
```

Expected: exit 0, empty standard error, valid SVG. Open it and hover:

- the resource with a long name: the tooltip shows the full address while the box shows a cut name;
- an updated resource: `Changed attributes (N):` with paths such as `root_block_device[0].volume_size`,
  `(added)` / `(removed)` where it applies, `(known after apply)`, `(sensitive)`; no value;
- a replaced resource: `Reason:` in plain words and `Forces replacement (N):` with its paths;
  the replaced resource without paths says the plan gives no attribute that forces it;
- a created or deleted resource: address and status only;
- a module container label: the full module path.

```bash
grep -c 'SYNTHETIC-SECRET\|synthetic-plain' /tmp/details.svg   # expected: 0 (no value, SC-004)
```

## 2. Values on request, secrets never (user story 2, FR-005 to FR-010)

```bash
./bin/tf2report -p testdata/plans/diagram/change-details.json -f svg --show-values > /tmp/values.svg
```

Expected: plain attributes now read `: "old" -> "new"` (and `synthetic-plain-` values appear); long values end with an ellipsis; lists and
maps read `[3 items]` / `{4 keys}`; the attribute with a secret-looking name that the plan does not
mark shows `(masked)`; marked attributes show `(sensitive)`.

```bash
grep -c 'SYNTHETIC-SECRET' /tmp/values.svg   # expected: 0 (SC-003)
```

## 3. The boxes did not move (FR-012, SC-005)

```bash
sed -e 's#<title>[^<]*</title>##g' /tmp/details.svg > /tmp/a.svg
sed -e 's#<title>[^<]*</title>##g' /tmp/values.svg  > /tmp/b.svg
cmp /tmp/a.svg /tmp/b.svg && echo "same geometry"
```

Expected: `same geometry`. (The test suite checks the stronger property that layout ignores the
details, see tasks.)

## 4. Other formats and flag handling (FR-018)

```bash
./bin/tf2report -p testdata/plans/diagram/change-details.json -f json --show-values -v 2>&1 >/dev/null | grep ignored
./bin/tf2report -p testdata/plans/diagram/change-details.json -f markdown | head -3
```

Expected: the first prints the `--show-values is ignored` notice; markdown output is unchanged.
Filters: `--action update -f svg` shows the same tooltips for the resources it draws.

## 5. Medium without tooltips (user story 3, FR-014)

Convert or print the SVG (for example open it in a viewer that ignores `<title>`). Expected:
statuses, labels, arrows, icons and legend are all there; nothing is lost except the details.

## 6. Limits and scale (FR-011, SC-006)

The unit tests cover: more than 10 changed attributes (`and N more`), a tooltip never above 1500
runes except for an untouched long address, 300 updated resources rendered in under 2 s.

```bash
go test ./pkg/diagram/... ./pkg/report/... ./cmd/... -run 'Detail|Tooltip|Safety|Scale|ShowValues'
```

## 7. Determinism and quality gates (FR-017, SC-008)

```bash
for i in 1 2; do ./bin/tf2report -p testdata/plans/diagram/change-details.json -f svg --show-values | sha256sum; done
make fmt && go vet ./... && make test
```

Expected: identical hashes; no formatting diff, no vet finding, all tests green. Regenerate
`docs/github-pages/static/helper.out` (pre-commit `cli-helper` hook) and check that it lists
`--show-values`.
