#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")/.."
(cd core && go run ./osm update)
npm update --prefix shell
(cd core && go mod tidy)
