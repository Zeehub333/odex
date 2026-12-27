#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")/.."

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "Git repository not found."
  exit 1
fi

if ! git remote get-url origin >/dev/null 2>&1; then
  echo 'Git remote "origin" is not configured.'
  exit 1
fi

COMMIT_MESSAGE="${1:-chore: update project files}"
git add -A

if git diff --cached --quiet; then
  echo "No staged changes."
else
  git commit -m "$COMMIT_MESSAGE"
fi

BRANCH=$(git branch --show-current)
if [ -z "$BRANCH" ]; then
  echo "Detached HEAD is not supported."
  exit 1
fi

echo "Pushing $BRANCH..."
git push -u origin "$BRANCH"
echo "Push completed."
