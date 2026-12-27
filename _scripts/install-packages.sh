#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")/.."
npm install --prefix shell
(cd core && go mod tidy)
(cd core && go run ./osm update)
echo "REX packages installed"
