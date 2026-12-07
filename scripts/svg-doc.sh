#!/usr/bin/env bash
# Regenerate the example diagrams used by the documentation: the default view from
# examples/svg-network.json, the architecture view and the isometric style from examples/arch-aws.json.
# Usage: scripts/svg-doc.sh [output-file] [architecture-output-file] [isometric-output-file]
set -euo pipefail

OUT="${1:-docs/github-pages/static/img/svg-network.svg}"
OUT_ARCH="${2:-docs/github-pages/static/img/svg-architecture.svg}"
OUT_ISO="${3:-docs/github-pages/static/img/svg-isometric.svg}"
mkdir -p "$(dirname "$OUT")" "$(dirname "$OUT_ARCH")" "$(dirname "$OUT_ISO")"
go run ./cmd/tf2report --plan examples/svg-network.json --format svg > "$OUT"
go run ./cmd/tf2report --plan examples/arch-aws.json --format svg --view architecture > "$OUT_ARCH"
go run ./cmd/tf2report --plan examples/arch-aws.json --format svg --style isometric > "$OUT_ISO"
