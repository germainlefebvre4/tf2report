#!/usr/bin/env bash
# Regenerate the example diagram used by the documentation from examples/svg-network.json.
# Usage: scripts/svg-doc.sh [output-file]
set -euo pipefail

OUT="${1:-docs/github-pages/static/img/svg-network.svg}"
mkdir -p "$(dirname "$OUT")"
go run ./cmd/tf2report --plan examples/svg-network.json --format svg > "$OUT"
