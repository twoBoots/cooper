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

test('Release workflow is removed and CI runs Node.js tests and docs build without Go', () => {
  const releaseWorkflow = path.join(repoRoot, '.github', 'workflows', 'release.yml');
  assert.equal(fs.existsSync(releaseWorkflow), false, '.github/workflows/release.yml must be removed');

  const ciWorkflow = path.join(repoRoot, '.github', 'workflows', 'ci.yml');
  assert.ok(fs.existsSync(ciWorkflow), '.github/workflows/ci.yml must exist');
  const content = fs.readFileSync(ciWorkflow, 'utf8');

  assert.ok(content.includes('actions/setup-node'), 'ci.yml must setup Node.js');
  assert.ok(content.includes('npm test'), 'ci.yml must run npm test');
  assert.ok(content.includes('npm run docs:build'), 'ci.yml must run npm run docs:build');

  for (const forbidden of ['setup-go', 'gofmt', 'go vet', 'go test', 'go run . validate']) {
    assert.equal(
      content.includes(forbidden),
      false,
      `ci.yml must not contain Go/CLI step ${JSON.stringify(forbidden)}`
    );
  }
});
