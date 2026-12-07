#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail

BRANCH="sync/main-to-alpha"

if ! git diff --quiet || ! git diff --cached --quiet; then
  echo "Working tree has uncommitted changes. Commit or stash them first." >&2
  exit 1
fi

git fetch origin main alpha

if git merge-base --is-ancestor origin/main origin/alpha; then
  echo "alpha already contains all commits from main."
  exit 0
fi

git checkout -B "$BRANCH" origin/alpha
git merge --no-edit -m "chore: sync main into alpha" origin/main
git push --force origin "$BRANCH"

existing=$(gh pr list --base alpha --head "$BRANCH" --state open --json url --jq '.[0].url')
if [[ -n "$existing" ]]; then
  echo "Updated existing sync PR: $existing"
  exit 0
fi

gh pr create \
  --base alpha \
  --head "$BRANCH" \
  --title "chore: sync main into alpha" \
  --body 'Sync `main` into `alpha`. Merge using **Create a merge commit** to preserve git ancestry between `main` and `alpha`.'
