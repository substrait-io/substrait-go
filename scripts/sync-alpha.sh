#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
#
# Creates a sync/main-to-alpha branch from origin/alpha with origin/main merged
# in, pushes it, and opens a PR targeting alpha. Exits without changes if alpha
# already contains main or a sync PR is already open.
set -euo pipefail

git fetch origin
if git merge-base --is-ancestor origin/main origin/alpha; then
  echo "alpha already contains all commits from main."
  exit 0
fi

existing_pr=$(gh pr list --base alpha --head sync/main-to-alpha --state open --json url --jq '.[0].url')
if [[ -n "$existing_pr" ]]; then
  echo "Sync PR already open: $existing_pr"
  exit 0
fi

git checkout -B sync/main-to-alpha origin/alpha
if ! git merge --no-edit -m "chore: sync main into alpha" origin/main; then
  cat >&2 <<'EOF'

Merge conflict between main and alpha. To finish manually:
  1. Resolve conflicts, then run: git add <resolved-files> && git commit
  2. Push the branch:             git push --force-with-lease origin sync/main-to-alpha
  3. Open the PR:                 gh pr create --base alpha --head sync/main-to-alpha --title "chore: sync main into alpha"
  4. Merge the PR using "Create a merge commit" (not squash merge).
EOF
  exit 1
fi

git push --force origin sync/main-to-alpha
pr_url=$(gh pr create --base alpha --head sync/main-to-alpha \
  --title "chore: sync main into alpha" \
  --body 'Sync `main` into `alpha`. Merge using **Create a merge commit** to preserve git ancestry.')
echo "Opened sync PR: $pr_url"
echo 'Next: review and merge using "Create a merge commit" (if opened by CI, close and reopen the PR to trigger checks).'
