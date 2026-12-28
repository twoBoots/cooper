import { test } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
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

test('install.sh passes bash syntax check and contains no CLI binary installation logic', () => {
  const installScript = path.join(repoRoot, 'install.sh');
  assert.ok(fs.existsSync(installScript), 'install.sh must exist');

  execFileSync('bash', ['-n', installScript], { stdio: 'pipe' });

  const content = fs.readFileSync(installScript, 'utf8');
  for (const forbidden of [
    'COOPER_RELEASE_BASE_URL',
    'resolve_bin_dir',
    'install_cooper_binary',
    '_cooper_mktemp',
    '_cooper_install_staged',
    '_cooper_post_process_binary',
    'cooper validate',
    '[7/7]',
  ]) {
    assert.equal(
      content.includes(forbidden),
      false,
      `install.sh must not contain CLI binary reference ${JSON.stringify(forbidden)}`
    );
  }

  for (const step of ['[1/6]', '[2/6]', '[3/6]', '[4/6]', '[5/6]', '[6/6]']) {
    assert.ok(content.includes(step), `install.sh must include step ${step}`);
  }
});

test('Public documentation omits Cooper CLI references, Go CLI prerequisites, and release badge', () => {
  const docFiles = ['README.md', 'docs/index.md', 'docs/guide/getting-started.md'];
  const forbidden = [
    'cooper validate',
    'cooper update',
    'Cooper CLI',
    'Go CLI',
    'release.yml',
    'building the CLI from source',
    'Optional CLI Binary',
    'The `cooper` CLI',
  ];

  for (const rel of docFiles) {
    const full = path.join(repoRoot, rel);
    const content = fs.readFileSync(full, 'utf8');
    for (const needle of forbidden) {
      assert.equal(
        content.includes(needle),
        false,
        `${rel} must not contain removed CLI reference ${JSON.stringify(needle)}`
      );
    }
  }
});
