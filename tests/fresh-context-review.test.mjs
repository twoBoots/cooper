import { test } from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..');

const skillPath = path.join(repoRoot, 'skills', 'cooper-review', 'SKILL.md');
const agentSkillPath = path.join(repoRoot, '.agents', 'skills', 'cooper-review', 'SKILL.md');

test('skills/cooper-review/SKILL.md and .agents/skills/cooper-review/SKILL.md are byte-identical', () => {
  const skill = fs.readFileSync(skillPath, 'utf8');
  const agentSkill = fs.readFileSync(agentSkillPath, 'utf8');
  assert.strictEqual(skill, agentSkill, 'local skill mirror must match skills/cooper-review/SKILL.md');
});

test('cooper-review SKILL.md mandates fresh-context read-only subagent delegation by default', () => {
  const content = fs.readFileSync(skillPath, 'utf8');

  assert.match(content, /fresh-context/i, 'must mandate fresh-context execution');
  assert.match(content, /read-only/i, 'must specify read-only subagent');
  assert.match(content, /subagent/i, 'must require subagent delegation');
  assert.match(
    content,
    /author rationaliz/i,
    'must forbid injecting implementation-session author rationalizations into subagent prompt'
  );
});

test('cooper-review SKILL.md covers shell-access fallback when read-only subagent cannot run commands', () => {
  const content = fs.readFileSync(skillPath, 'utf8');

  assert.match(
    content,
    /shell|command execution/i,
    'must address subagent shell/command execution capability'
  );
  assert.match(
    content,
    /verbatim/i,
    'must instruct parent to pass pre-collected diff and test output verbatim when subagent lacks shell access'
  );
});

test('cooper-review SKILL.md defines graceful in-session fallback and Execution Mode in Review Report', () => {
  const content = fs.readFileSync(skillPath, 'utf8');

  assert.match(content, /Execution Mode/i, 'Review Report template must include Execution Mode');
  assert.match(
    content,
    /In-Session Fallback/i,
    'Review Report must explicitly support In-Session Fallback disclosure'
  );
  assert.match(
    content,
    /Fresh-Context Subagent/i,
    'Review Report must record Fresh-Context Subagent execution mode'
  );
});

test('cooper-review SKILL.md enforces ownership split and optional Critical/High re-review recommendation', () => {
  const content = fs.readFileSync(skillPath, 'utf8');

  assert.match(
    content,
    /findings only|MUST NOT.*edit|MUST NOT modify/i,
    'subagent must return findings only with no file edits'
  );
  assert.match(
    content,
    /parent session/i,
    'parent session ownership of remediation and pre-PR finalisation must be explicit'
  );
  assert.match(
    content,
    /re-review/i,
    'must recommend an optional fresh-context re-review when Critical/High findings are fixed'
  );
});

const workflowPaths = [
  path.join(repoRoot, '.cooper', 'definition', 'workflow.md'),
  path.join(repoRoot, 'templates', 'workflow.md'),
];

test('workflow.md and templates/workflow.md document Fresh-Context Code Review guiding principle', () => {
  for (const wfPath of workflowPaths) {
    const content = fs.readFileSync(wfPath, 'utf8');
    const rel = path.relative(repoRoot, wfPath);

    assert.match(content, /Fresh-Context Code Review/i, `${rel} must include Fresh-Context Code Review principle`);
    assert.match(content, /read-only fresh-context subagent/i, `${rel} must mandate read-only fresh-context subagent`);
    assert.match(content, /in-session/i, `${rel} must document in-session fallback when subagents are unavailable`);
    assert.match(content, /findings only/i, `${rel} must document findings-only subagent ownership split`);

    // Living Files Stand Alone compliance checks on workflow files
    assert.doesNotMatch(content, /#\d+/, `${rel} must not contain ticket/issue/PR numbers`);
    assert.doesNotMatch(content, /\b(?:D|DEC-|OQ-)\d+\b/, `${rel} must not contain decision/open-question markers`);
    assert.doesNotMatch(content, /§\d+/, `${rel} must not contain bare section-symbol numbers`);
  }
});

test('docs/guide/workflow.md documents fresh-context subagent execution for /cooper-review', () => {
  const guidePath = path.join(repoRoot, 'docs', 'guide', 'workflow.md');
  const content = fs.readFileSync(guidePath, 'utf8');

  assert.match(content, /fresh-context/i, 'docs/guide/workflow.md must mention fresh-context subagent review');
  assert.match(content, /read-only/i, 'docs/guide/workflow.md must note the review subagent is read-only');
  assert.match(content, /in-session/i, 'docs/guide/workflow.md must mention in-session fallback');
});

