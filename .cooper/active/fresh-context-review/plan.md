# Implementation Plan: Fresh-Context Subagent Execution for `cooper-review`

## Phase 1: Skill & Workflow Specification Updates
- [x] Task: Update `cooper-review` skill and local mirror (`skills/cooper-review/SKILL.md`, `.agents/skills/cooper-review/SKILL.md`) (821ab65)
  - [x] Sub-task: Write failing unit tests in `tests/fresh-context-review.test.mjs` validating fresh-context subagent delegation, read-only ownership split, shell-access fallback, in-session fallback disclosure, optional Critical/High re-review recommendation, and mirror parity (Red)
  - [x] Sub-task: Update `skills/cooper-review/SKILL.md` and `.agents/skills/cooper-review/SKILL.md` to satisfy all test assertions (Green)
  - [x] Sub-task: Refine wording for clarity and verify tests pass (Refactor)
- [x] Task: Update workflow definitions and documentation (`workflow.md`, `templates/workflow.md`, `docs/guide/workflow.md`) (78039c0)
  - [x] Sub-task: Write failing unit tests in `tests/fresh-context-review.test.mjs` validating Fresh-Context Code Review rules in `.cooper/definition/workflow.md`, `templates/workflow.md`, Living Files Stand Alone compliance, and `docs/guide/workflow.md` (Red)
  - [x] Sub-task: Update `.cooper/definition/workflow.md`, `templates/workflow.md`, and `docs/guide/workflow.md` (Green)
  - [x] Sub-task: Verify full test suite (`npm test`) and VitePress docs build (`npm run docs:build`) pass cleanly (Refactor)
- [x] Task: Phase 1 Verification & Checkpoint [checkpoint: 8e10748]
  - [x] Sub-task: Run `git fetch origin main` to sync workflow rules and living specs
  - [x] Sub-task: Run `CI=true npm test` and `npm run docs:build`
  - [x] Sub-task: Present manual verification plan and await user confirmation
  - [x] Sub-task: Create checkpoint commit with Git Note and push `origin fresh-context-review`
