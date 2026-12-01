// SPDX-License-Identifier: Apache-2.0

import conventionalCommits from 'conventional-changelog-conventionalcommits';
import { CommitParser } from 'conventional-commits-parser';

const [title, body = ''] = process.argv.slice(2);
if (!title) {
  console.error('Usage: breaking-change.mjs <title> [body]');
  process.exit(1);
}

const parser = new CommitParser(conventionalCommits().parser);
const commit = parser.parse(`${title}\n\n${body}`);

console.log(commit.notes.length > 0);
