# Quickstart: validating the architecture view

Runnable checks that prove the feature end to end once implemented. They use only local files and
the synthetic fixtures `examples/arch-aws.json`, `examples/arch-azure.json`,
`examples/arch-gcp.json` and `examples/arch-modules.json` (every value in them is invented).
Contracts: [contracts/cli-contract.md](contracts/cli-contract.md); entities:
[data-model.md](data-model.md).

## Prerequisites

- Go as declared in `go.mod`, repository checked out on this feature's branch.
- A browser to view the result. No Terraform CLI, network or credentials.

```bash
make build            # builds ./bin/tf2report (see the Makefile)
make test             # go test ./...
```

## 1. The default view does not change (user story 2, FR-002, SC-006)

```bash
./bin/tf2report -p examples/svg-network.json -f svg > /tmp/default.svg
./bin/tf2report -p examples/svg-network.json -f svg --view modules > /tmp/modules.svg
cmp /tmp/default.svg /tmp/modules.svg && echo identical
```

Expected: `identical`, and `go test ./pkg/report/...` passes with no golden file modified (`git
status` shows no change under `pkg/report/testdata/svg_*.golden` other than the new
`svg_arch_*.golden`).

## 2. Network containment (user story 1, FR-003, FR-004, FR-004a)

```bash
./bin/tf2report -p examples/arch-aws.json -f svg --view architecture > /tmp/aws.svg
./bin/tf2report -p examples/arch-azure.json -f svg --view architecture > /tmp/azure.svg
```

Expected: exit 0, empty standard error, valid SVG. Open each:

- AWS: the VPC is a container; its two subnets sit side by side inside it; the instance is inside
  its subnet; the load balancer, which references both subnets, is directly in the VPC with an arrow
  to each subnet; the RDS instance is in the VPC (through its subnet group); the security group is
  in the VPC.
- Azure: the virtual network contains the subnet; the virtual machine is in the subnet through its
  network interface (one intermediate); the storage account and key vault are in their groups.
- No arrow joins a resource to the box that already contains it.

## 3. Functional groups and the whole infrastructure (FR-005, FR-017)

Open `/tmp/aws.svg` again: the bucket, role, queue, log group and Route 53 zone are in labeled
groups outside the VPC (`Storage`, `Security and identity`, `Messaging`, `Observability`, `Edge and
DNS`), in that fixed order; unchanged resources are drawn muted, changed ones with their status
cues; every managed resource of the plan appears once.

```bash
./bin/tf2report -p examples/arch-aws.json -f svg --view architecture -a update > /tmp/updated.svg
```

Expected: only the resource to update (the instance); groups and containers left empty are gone;
the instance sits in a dashed placeholder labeled with the address of its subnet
(`aws_subnet.private`), itself in a dashed placeholder labeled `aws_vpc.main`, because both are
created and therefore not selected (FR-010, FR-011).

## 4. Modules do not decide the container (FR-008, FR-004a through modules)

```bash
./bin/tf2report -p examples/arch-modules.json -f svg --view architecture > /tmp/modules-arch.svg
./bin/tf2report -p examples/arch-modules.json -f svg > /tmp/modules-default.svg
```

Expected: in the architecture view the resources of the `app` module are inside the subnets
created by the `network` module (references followed through variables and outputs); the module of
each resource shows in its tooltip. In the default view the same resources are under their module
containers.

## 5. Fallbacks (user story 4)

```bash
./bin/tf2report -p examples/no-changes.json -f svg --view architecture | head -c 200
./bin/tf2report -p examples/legacy-format-0.1.json -f svg --view architecture > /tmp/legacy.svg
```

Expected: valid SVG each time, exit 0; the legacy plan (no configuration) shows resources in
functional groups only, without containment and without arrows; unknown types land in `Other` or in
the group guessed from their name.

## 6. Option handling (user story 2, FR-001, FR-014)

```bash
./bin/tf2report -p examples/arch-aws.json -f svg --view nope; echo "exit=$?"
./bin/tf2report -p examples/arch-aws.json -f markdown --view architecture -v 2>&1 >/dev/null | grep -- '--view is ignored'
TF2REPORT_DIAGRAM_VIEW=architecture ./bin/tf2report -p examples/arch-aws.json -f svg | grep -c 'class="container network'
```

Expected: the first exits non-zero with `invalid view: nope (supported: modules, architecture)`;
the second prints the ignore notice; the third prints a count of at least 1 (the environment
variable selects the view).

## 7. Determinism, safety, scale (FR-012, FR-015, SC-004, SC-007)

```bash
./bin/tf2report -p examples/arch-aws.json -f svg --view architecture | sha256sum
./bin/tf2report -p examples/arch-aws.json -f svg --view architecture | sha256sum   # same hash
go test ./pkg/report/ -run 'Arch|Scale|Safety' -count=1
```

Expected: identical hashes; the safety matrix finds no sensitive or masked value in any
architecture image; the scale test draws a generated plan of 300 resources, whole infrastructure,
in under 2 seconds.

## Quality gates

```bash
gofmt -l . && go vet ./... && go test ./...
pre-commit run --all-files    # includes the cli-helper hook that regenerates helper.out
```

Expected: no output from `gofmt -l`, no vet issue, tests pass, `helper.out` regenerated and
committed with the `--view` flag.
