import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');

test('Go CLI source, tests, and module manifests are removed', () => {
  const removedPaths = ['main.go', 'go.mod', 'go.sum', 'cmd', 'internal'];
  for (const rel of removedPaths) {
    const full = path.join(repoRoot, rel);
    assert.equal(fs.existsSync(full), false, `${rel} must be removed`);
  }
});
