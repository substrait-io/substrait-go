// SPDX-License-Identifier: Apache-2.0

import { appendFileSync, readFileSync } from 'node:fs';
import conventionalCommits from 'conventional-changelog-conventionalcommits';
import { CommitParser } from 'conventional-commits-parser';

const { pull_request: pullRequest } = JSON.parse(readFileSync(process.env.GITHUB_EVENT_PATH, 'utf8'));
const parser = new CommitParser(conventionalCommits().parser);
const commit = parser.parse(`${pullRequest.title}\n\n${pullRequest.body || ''}`);

appendFileSync(process.env.GITHUB_OUTPUT, `is-breaking-change=${commit.notes.length > 0}\n`);
