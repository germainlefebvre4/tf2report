#!/usr/bin/env bash
# Render every sample plan as an SVG diagram and build an index.html gallery to review the result
# in a browser. Usage: scripts/svg-samples.sh [binary] [output-dir]
#
# Real plans (testdata/plans/{terraform,opentofu}) carry boolean sensitivity flags that the parser
# rejects today (Known Gap of spec 001), so a cleaned copy is rendered instead (needs jq; without it
# those plans are listed as skipped). Nothing is written outside the output directory.
set -euo pipefail

BIN="${1:-bin/tf2report}"
OUT="${2:-bin/svg-samples}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

[ -x "$BIN" ] || { echo "binary $BIN not found: run 'make build' first" >&2; exit 1; }
rm -rf "$OUT"
mkdir -p "$OUT/.clean"

clean_plan() { # strip what the parser cannot read today
  jq 'del(.output_changes)
      | .resource_changes[]?.change |= with_entries(
          select(((.key | IN("before_sensitive", "after_sensitive", "after_unknown")) and (.value | type) == "boolean") | not))' "$1"
}

rows="" ok=0 skipped=0

render() { # group, label, plan, extra flags...
  local group="$1" label="$2" plan="$3"
  shift 3
  local name="${group}__${label}"
  local src="$plan"
  if ! "$BIN" -p "$plan" -f json >/dev/null 2>&1; then
    if command -v jq >/dev/null && clean_plan "$plan" >"$OUT/.clean/$name.json" 2>/dev/null; then
      src="$OUT/.clean/$name.json"
    fi
  fi
  if "$BIN" -p "$src" -f svg "$@" >"$OUT/$name.svg" 2>"$OUT/.err"; then
    ok=$((ok + 1))
    rows+="<figure><a href=\"$name.svg\"><img src=\"$name.svg\" loading=\"lazy\"></a><figcaption>$group / $label</figcaption></figure>"$'\n'
  else
    skipped=$((skipped + 1))
    rm -f "$OUT/$name.svg"
    rows+="<p class=\"skip\">skipped: $group / $label ($(head -c 120 "$OUT/.err" | tr -d '<>&\n'))</p>"$'\n'
  fi
}

for f in testdata/plans/diagram/*.json; do
  b="$(basename "$f" .json)"
  render diagram "$b" "$f"
done
# Architecture view (--view architecture) of the plans written for it.
for f in testdata/plans/diagram/arch-*.json; do
  b="$(basename "$f" .json)"
  render diagram-architecture "$b" "$f" --view architecture
done
# Isometric style of every plan the architecture view accepts (the style needs that view).
for f in testdata/plans/diagram/arch-*.json; do
  b="$(basename "$f" .json)"
  render diagram-isometric "$b" "$f" --style isometric
done
for f in testdata/plans/diagram/aws-network.json testdata/plans/diagram/modules-context.json; do
  b="$(basename "$f" .json)"
  render diagram-filters "$b-create" "$f" --action create
  render diagram-filters "$b-create-noop" "$f" --action create,no-op
  render diagram-filters "$b-type-subnet" "$f" --type aws_subnet
done
for engine in terraform opentofu; do
  for f in testdata/plans/$engine/*.json; do
    render "$engine" "$(basename "$f" .json)" "$f"
  done
done
for f in testdata/plans/*.json; do
  render plans "$(basename "$f" .json)" "$f"
done

rm -rf "$OUT/.clean" "$OUT/.err"
cat >"$OUT/index.html" <<HTML
<!doctype html><meta charset="utf-8"><title>tf2report svg samples</title>
<style>body{font:14px sans-serif;margin:16px}figure{display:inline-block;margin:8px;vertical-align:top;border:1px solid #ccc;padding:8px;max-width:520px}
img{max-width:100%;height:auto}.skip{color:#888}</style>
<h1>tf2report svg samples</h1><p>$ok rendered, $skipped skipped</p>
$rows
HTML
echo "$ok rendered, $skipped skipped: open $OUT/index.html"
