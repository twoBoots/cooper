# Design: Mandate Merge Commits for Pull Requests

## Reuse Check
Reuse check: none

## Component Changes

### 1. Workflow Definitions (`.cooper/definition/workflow.md` & `templates/workflow.md`)
- Add **Guiding Principle 16 (`Merge Commits Mandatory for PRs`)**:
  - Pull Requests MUST be merged using a **merge commit** (GitHub "Create a merge commit" / `git merge --no-ff`) in both `baseline` and `full` modes.
  - **Squash-merge** and **rebase-merge** MUST NOT be used: squash-merge discards track branch history (permanently losing `.cooper/active/<track_id>/` artifacts deleted during pre-PR finalisation in `baseline` mode, per-task TDD commits, phase checkpoints, and Git Notes), and rebase-merge rewrites commit SHAs, breaking Git Notes and checkpoint references.
- Update `Track Finalization` step 2 in both files:
  - Replace *"Prefer squash-merge or merge-commit (merge-commit preserves Git Notes if pushed); avoid rebase-merge."* with an explicit rule that applies to both modes: merge PRs using a **merge commit** only (never squash-merge or rebase-merge) to preserve full track context, TDD/checkpoint history, and Git Notes.

### 2. Review Skill (`skills/cooper-review/SKILL.md` & `.agents/skills/cooper-review/SKILL.md`)
- Keep both files byte-for-byte identical.
- In `Pre-PR Finalisation & Pull Request Preparation`:
  - Remove the squash-merge endorsement from the `baseline` mode bullet.
  - Add an explicit merge-strategy requirement applying to both `baseline` and `full` modes: PRs MUST be merged via **merge commit** (never squash-merge or rebase-merge) so track context, TDD/checkpoint history, and Git Notes are preserved in git history.

### 3. Reference & User Documentation (`.cooper/COOPER.md`, `docs/guide/workflow.md`, `README.md`)
- `.cooper/COOPER.md`: Document under `Code Review, Pull Request & Teardown` that PRs MUST be merged with a **merge commit** (never squash-merge or rebase-merge) to preserve track history and Git Notes.
- `docs/guide/workflow.md`: Document under `Quality Review - /cooper-review` that PRs MUST be merged using a **merge commit** (never squash-merge or rebase-merge) so track artifacts, TDD commits, checkpoints, and Git Notes are not lost.
- `README.md`: Update `Workflow Summary` step 5 to note merging via **merge commit** (not squash or rebase) before worktree teardown.

### 4. Automated Tests (`tests/docs-guides.test.mjs`)
- Add a TDD test verifying:
  - `.cooper/definition/workflow.md`, `templates/workflow.md`, `skills/cooper-review/SKILL.md`, `.agents/skills/cooper-review/SKILL.md`, `.cooper/COOPER.md`, and `docs/guide/workflow.md` mandate merge commits and prohibit squash-merge / rebase-merge.
  - None of those files still contain the old `"Prefer squash-merge"` guidance.
  - `skills/cooper-review/SKILL.md` and `.agents/skills/cooper-review/SKILL.md` remain identical.
