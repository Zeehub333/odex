#!/usr/bin/env sh
set -eu

ROOT_DIR=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$ROOT_DIR"

if ! command -v go >/dev/null 2>&1; then
  echo "Go is required."
  exit 1
fi

OUTPUT="$ROOT_DIR/_scripts/osm-setup.exe"
(cd "$ROOT_DIR/core" && GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o "$OUTPUT" ./cmd/osm-setup)
cp "$OUTPUT" "$ROOT_DIR/osm-setup.exe"
echo "Built $OUTPUT"
