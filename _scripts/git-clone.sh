#!/usr/bin/env sh
set -eu

REPO_URL="${1:-https://github.com/Zeehub333/odex.git}"
TARGET_DIR="${2:-$(pwd)/odex}"

if [ -e "$TARGET_DIR" ]; then
  echo "Target already exists: $TARGET_DIR"
  exit 1
fi

echo "Cloning $REPO_URL..."
git clone "$REPO_URL" "$TARGET_DIR"
echo "Clone completed: $TARGET_DIR"
