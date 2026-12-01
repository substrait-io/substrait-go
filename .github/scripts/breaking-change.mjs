// SPDX-License-Identifier: Apache-2.0

import conventionalCommits from 'conventional-changelog-conventionalcommits';
import { CommitParser } from 'conventional-commits-parser';

const [title, body = ''] = process.argv.slice(2);
if (!title) {
  console.error('Usage: breaking-change.mjs <title> [body]');
  process.exit(1);
}

const message = `${title}\n\n${body}`;
if (/^[ \t]*Release-As:/im.test(message)) {
  console.error('Release-As footers are not allowed. Select alpha versions in release-please-config-alpha.json instead.');
  process.exit(1);
}

const parser = new CommitParser(conventionalCommits().parser);
const commit = parser.parse(message);

console.log(commit.notes.length > 0);
