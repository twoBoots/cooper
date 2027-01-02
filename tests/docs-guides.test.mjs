import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');
const docsDir = path.join(repoRoot, 'docs');

function getMarkdownFiles(dir) {
  let results = [];
  const list = fs.readdirSync(dir);
  for (const file of list) {
    const filePath = path.join(dir, file);
    const stat = fs.statSync(filePath);
    if (stat.isDirectory()) {
      if (file !== '.vitepress') {
        results = results.concat(getMarkdownFiles(filePath));
      }
    } else if (file.endsWith('.md')) {
      results.push(filePath);
    }
  }
  return results;
}

test('Guide markdown files exist', () => {
  const gettingStarted = path.join(docsDir, 'guide', 'getting-started.md');
  const workflow = path.join(docsDir, 'guide', 'workflow.md');

  assert.ok(fs.existsSync(gettingStarted), 'docs/guide/getting-started.md must exist');
  assert.ok(fs.existsSync(workflow), 'docs/guide/workflow.md must exist');
});

test('All Troop references in docs/ link to https://github.com/twoBoots/troop', () => {
  const mdFiles = getMarkdownFiles(docsDir);
  assert.ok(mdFiles.length >= 3, 'Must find documentation markdown files');

  for (const file of mdFiles) {
    const content = fs.readFileSync(file, 'utf8');
    const relativePath = path.relative(repoRoot, file);

    // If Troop is mentioned, it should be linked to upstream repository or docs portal
    if (content.includes('Troop')) {
      const hasUpstreamLink =
        content.includes('https://github.com/twoBoots/troop') ||
        content.includes('https://twoboots.github.io/troop');
      assert.ok(
        hasUpstreamLink,
        `File ${relativePath} mentions Troop but is missing link to https://github.com/twoBoots/troop or https://twoboots.github.io/troop`
      );
    }
  }
});

test('All local markdown links in docs/ resolve to existing files', () => {
  const mdFiles = getMarkdownFiles(docsDir);
  const linkRegex = /\[([^\]]+)\]\(([^)]+)\)/g;

  for (const file of mdFiles) {
    const content = fs.readFileSync(file, 'utf8');
    const fileDir = path.dirname(file);
    let match;
    while ((match = linkRegex.exec(content)) !== null) {
      const linkTarget = match[2].trim();
      if (
        linkTarget.startsWith('http://') ||
        linkTarget.startsWith('https://') ||
        linkTarget.startsWith('mailto:') ||
        linkTarget.startsWith('#')
      ) {
        continue;
      }
      const cleanTarget = linkTarget.split('#')[0].split('?')[0];
      if (!cleanTarget) continue;

      const resolved = path.resolve(fileDir, cleanTarget);
      assert.ok(
        fs.existsSync(resolved),
        `Link [${match[1]}](${linkTarget}) in ${path.relative(repoRoot, file)} points to non-existent file: ${resolved}`
      );
    }
  }
});

test('Workflow docs and templates document baseline and full repository modes', () => {
  const files = [
    'docs/guide/workflow.md',
    '.cooper/definition/workflow.md',
    'templates/workflow.md',
    '.cooper/COOPER.md',
  ];

  for (const rel of files) {
    const full = path.join(repoRoot, rel);
    const content = fs.readFileSync(full, 'utf8');
    assert.ok(content.includes('.cooper/config.json'), `${rel} must document .cooper/config.json`);
    assert.ok(content.includes('baseline'), `${rel} must document baseline mode`);
    assert.ok(content.includes('full'), `${rel} must document full mode`);
  }
});

test('Principle 9 in workflow.md files qualifies .cooper/tracks.md as full mode only', () => {
  for (const rel of ['.cooper/definition/workflow.md', 'templates/workflow.md']) {
    const content = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    const principle9 = content.split('\n').find((line) => line.startsWith('9. '));
    assert.ok(principle9, `${rel} must contain Principle 9`);
    assert.ok(
      principle9.includes('(registered in `.cooper/tracks.md` in `full` mode)'),
      `${rel} Principle 9 must qualify .cooper/tracks.md as full mode only`
    );
  }
});

test('Workflow docs, templates, and README document pre-PR finalisation without stale pre-merge text', () => {
  const files = [
    'docs/guide/workflow.md',
    'templates/workflow.md',
    '.cooper/definition/workflow.md',
    '.cooper/COOPER.md',
    'README.md',
  ];

  for (const rel of files) {
    const content = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    const lower = content.toLowerCase();
    assert.ok(!lower.includes('pre-merge'), `${rel} must not reference post-approval pre-merge finalisation`);
    assert.ok(!lower.includes('through review fixes'), `${rel} must not keep .cooper/active/ through review fixes`);
    assert.ok(!lower.includes('through pr review fixes'), `${rel} must not keep .cooper/active/ through PR review fixes`);
  }

  const guideWorkflow = fs.readFileSync(path.join(repoRoot, 'docs/guide/workflow.md'), 'utf8');
  assert.ok(
    guideWorkflow.includes('pre-PR finalisation'),
    'docs/guide/workflow.md must document pre-PR finalisation'
  );
  assert.ok(
    guideWorkflow.includes('without recreating `.cooper/active/<track_id>/`'),
    'docs/guide/workflow.md must note that PR review fixes do not recreate .cooper/active/<track_id>/'
  );
});

test('Workflow docs, templates, skills, and README mandate merge commits and prohibit squash/rebase merges', () => {
  const files = [
    '.cooper/definition/workflow.md',
    'templates/workflow.md',
    'skills/cooper-review/SKILL.md',
    '.agents/skills/cooper-review/SKILL.md',
    '.cooper/COOPER.md',
    'docs/guide/workflow.md',
    'README.md',
  ];

  for (const rel of files) {
    const content = fs.readFileSync(path.join(repoRoot, rel), 'utf8');
    const lower = content.toLowerCase();
    assert.ok(
      !lower.includes('prefer squash-merge'),
      `${rel} must not recommend squash-merge`
    );
    assert.ok(
      lower.includes('merge commit') || lower.includes('merge-commit'),
      `${rel} must document mandatory merge commits`
    );
    assert.ok(
      lower.includes('squash') && lower.includes('rebase'),
      `${rel} must explicitly prohibit squash-merge and rebase-merge`
    );
    assert.match(
      lower,
      /(never\s+squash-merge|squash-merge.*must not)/,
      `${rel} must explicitly prohibit squash-merge`
    );
  }

  const srcReview = fs.readFileSync(path.join(repoRoot, 'skills/cooper-review/SKILL.md'), 'utf8');
  const installedReview = fs.readFileSync(path.join(repoRoot, '.agents/skills/cooper-review/SKILL.md'), 'utf8');
  assert.equal(srcReview, installedReview, 'Installed cooper-review SKILL.md must match source');
});


