#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Creates a sync/main-to-alpha branch from origin/alpha with origin/main merged
# in, pushes it, and opens a PR targeting alpha. Exits without changes if alpha
# already contains main or a sync PR is already open.
set -euo pipefail

git fetch origin main alpha
if git merge-base --is-ancestor origin/main origin/alpha; then
  exit 0
fi

existing_pr=$(gh pr list --base alpha --head sync/main-to-alpha --state open --json url --jq '.[0].url')
if [[ -n "$existing_pr" ]]; then
  exit 0
fi

git checkout -B sync/main-to-alpha origin/alpha
git merge --no-edit -m "chore: sync main into alpha" origin/main
git push --force origin sync/main-to-alpha
gh pr create --base alpha --head sync/main-to-alpha \
  --title "chore: sync main into alpha" \
  --body 'Sync `main` into `alpha`. Merge using **Create a merge commit** to preserve git ancestry.'
