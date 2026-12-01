// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import test from 'node:test';

const script = fileURLToPath(new URL('./breaking-change.mjs', import.meta.url));

for (const [name, title, body] of [
  ['footer in body', 'feat: add API', 'Details\n\nRelease-As: 10.0.0-alpha.0'],
  ['footer with breaking declaration', 'feat!: remove API', 'Release-As: 10.0.0-alpha.0'],
  ['case-insensitive footer', 'feat: add API', 'release-as: 10.0.0-alpha.0'],
  ['indented CRLF footer', 'feat: add API', 'Details\r\n\r\n  Release-As: 10.0.0-alpha.0\r\n'],
  ['override in title', 'Release-As: 10.0.0-alpha.0', ''],
]) {
  test(`rejects ${name}`, () => {
    const result = spawnSync(process.execPath, [script, title, body], { encoding: 'utf8' });
    assert.equal(result.status, 1);
    assert.equal(result.stdout, '');
    assert.match(result.stderr, /Release-As footers are not allowed/);
    assert.match(result.stderr, /release-please-config-alpha\.json/);
  });
}

for (const [name, title, body, expected] of [
  ['breaking title', 'feat!: remove API', '', 'true\n'],
  ['breaking footer', 'feat: remove API', 'BREAKING CHANGE: removed API', 'true\n'],
  ['ordinary PR', 'fix: preserve precision', '', 'false\n'],
  ['footer mentioned in prose', 'docs: explain releases', 'Do not use Release-As: footers.', 'false\n'],
  ['alpha config setting', 'ci: start alpha series', 'Set "release-as": "10.0.0-alpha.0" in the alpha config.', 'false\n'],
]) {
  test(`allows ${name}`, () => {
    const result = spawnSync(process.execPath, [script, title, body], { encoding: 'utf8' });
    assert.equal(result.status, 0, result.stderr);
    assert.equal(result.stdout, expected);
  });
}
