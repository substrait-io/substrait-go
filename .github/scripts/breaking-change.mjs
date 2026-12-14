// SPDX-License-Identifier: Apache-2.0

/**
 * Usage: node .github/scripts/breaking-change.mjs "<PR title>" ["<PR body>"]
 * Prints true if the PR declares a breaking change, otherwise false.
 * Exits with status 1 if the title is missing.
 */

import { isBreakingNote } from '@conventional-changelog/template';
import conventionalCommits from 'conventional-changelog-conventionalcommits';
import { CommitParser } from 'conventional-commits-parser';

const [title, body = ''] = process.argv.slice(2);
if (!title) {
  console.error('Usage: breaking-change.mjs <title> [body]');
  process.exit(1);
}

const parser = new CommitParser(conventionalCommits().parser);
const commit = parser.parse(`${title}\n\n${body}`);

console.log(commit.notes.some(isBreakingNote));
