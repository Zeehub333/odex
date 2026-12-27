#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

COMMIT_MESSAGE="${1:-chore: update project files}"
git add -A

if git diff --cached --quiet; then
  echo "No staged changes."
else
  git commit -m "$COMMIT_MESSAGE"
fi

echo "Pushing main..."
git push -u origin main
echo "Push completed."
