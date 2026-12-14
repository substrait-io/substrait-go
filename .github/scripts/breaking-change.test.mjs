// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import test from 'node:test';

const script = fileURLToPath(new URL('./breaking-change.mjs', import.meta.url));

for (const [name, title, body, expected] of [
  ['breaking title', 'feat!: remove API', '', 'true\n'],
  ['scoped breaking title', 'fix(types)!: remove API', '', 'true\n'],
  ['breaking footer', 'feat: remove API', 'Details\n\nBREAKING CHANGE: removed API', 'true\n'],
  ['hyphenated footer', 'feat: remove API', 'BREAKING-CHANGE: removed API', 'true\n'],
  ['CRLF footer', 'feat: remove API', 'Details\r\n\r\nBREAKING CHANGE: removed API', 'true\n'],
  ['compatible change', 'fix: preserve precision', '', 'false\n'],
  ['marker mentioned in title', 'docs: explain feat!: syntax', '', 'false\n'],
  ['marker mentioned in prose', 'docs: explain releases', 'Use BREAKING CHANGE: in a footer.', 'false\n'],
  ['release version override', 'feat: add API', 'Release-As: 10.0.0-alpha.0', 'false\n'],
  ['breaking change with version override', 'feat!: remove API', 'Release-As: 10.0.0-alpha.0', 'true\n'],
]) {
  test(name, () => {
    const result = spawnSync(process.execPath, [script, title, body], { encoding: 'utf8' });
    assert.equal(result.status, 0, result.stderr);
    assert.equal(result.stdout, expected);
  });
}

test('body is optional', () => {
  const result = spawnSync(process.execPath, [script, 'feat!: remove API'], { encoding: 'utf8' });
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.stdout, 'true\n');
});

test('missing title prints usage', () => {
  const result = spawnSync(process.execPath, [script], { encoding: 'utf8' });
  assert.equal(result.status, 1);
  assert.equal(result.stdout, '');
  assert.match(result.stderr, /Usage:/);
});
