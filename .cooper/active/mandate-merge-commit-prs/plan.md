# Implementation Plan: Mandate Merge Commits for Pull Requests

## Phase 1: Workflow Rules, Skills, Docs & Regression Tests
- [x] Task: Add Failing TDD Tests for Mandatory Merge Commits (Red) (0aa959b)
  - [x] Sub-task: Add test in `tests/docs-guides.test.mjs` asserting workflow docs, templates, `cooper-review` skills, `.cooper/COOPER.md`, `docs/guide/workflow.md`, and `README.md` mandate merge commits, prohibit squash-merge and rebase-merge, and omit `"Prefer squash-merge"`
  - [x] Sub-task: Run `CI=true npm test` and confirm the new test fails as expected (Red)
- [x] Task: Update Workflow Definitions & Templates (Green) (0aa959b)
  - [x] Sub-task: Add Guiding Principle 16 (`Merge Commits Mandatory for PRs`) and update `Track Finalization` in `.cooper/definition/workflow.md` and `templates/workflow.md`
- [x] Task: Update `cooper-review` Skill & Reference Docs (Green) (0aa959b)
  - [x] Sub-task: Update `Pre-PR Finalisation & Pull Request Preparation` in `skills/cooper-review/SKILL.md` and `.agents/skills/cooper-review/SKILL.md` (keeping both identical)
  - [x] Sub-task: Update `.cooper/COOPER.md`, `docs/guide/workflow.md`, and `README.md` with the mandatory merge-commit rule and context-preservation rationale
  - [x] Sub-task: Run `CI=true npm test` and confirm all tests pass (Green)
- [x] Task: Phase 1 Verification & Checkpoint [checkpoint: 9036e1a]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Run `CI=true npm test`
  - [x] Sub-task: Present manual verification summary, create checkpoint commit with Git Note, and push to origin
