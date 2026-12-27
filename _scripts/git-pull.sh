#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

echo "Pulling origin/main..."
git fetch origin
git pull --ff-only origin main
echo "Pull completed."
