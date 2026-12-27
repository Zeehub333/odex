#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")/.."
(cd core && go run ./osm run "$@")
