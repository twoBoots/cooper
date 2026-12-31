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
