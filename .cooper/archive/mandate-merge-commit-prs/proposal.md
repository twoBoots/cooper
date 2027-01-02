# Proposal: Mandate Merge Commits for Pull Requests

## Context & Problem
Cooper's workflow documentation (`workflow.md`, `templates/workflow.md`) and `cooper-review` skill currently advise: *"Prefer squash-merge or merge-commit (merge-commit preserves Git Notes if pushed); avoid rebase-merge."*

Allowing squash-merge directly undermines Cooper's context preservation:
- In **`baseline` mode**, `.cooper/active/<track_id>/` (`proposal.md`, `design.md`, `plan.md`, `spec-deltas/`) is committed on the track branch during implementation and deleted in the pre-PR finalisation commit. Squash-merging collapses the branch into a single commit on `main` where those track artifacts never existed, permanently losing them from `main`'s git history.
- In **both `baseline` and `full` modes**, squash-merge destroys per-task TDD commits, phase checkpoint commits, and Git Notes attached to task/checkpoint SHAs; rebase-merge rewrites commit SHAs, detaching Git Notes and checkpoint references.
- A standard **merge commit** (`--no-ff` / GitHub "Create a merge commit") keeps `main`'s working tree clean (no `.cooper/active/` files on `main`) and `git log --first-parent` concise, while preserving the full branch history, track artifacts, checkpoints, and Git Notes in git history.

## Proposed Solution
Make **merge commits mandatory** for merging Cooper Pull Requests across both `baseline` and `full` repository modes, explicitly prohibiting squash-merge and rebase-merge:
1. Add a Guiding Principle and update `Track Finalization` in `.cooper/definition/workflow.md` and `templates/workflow.md`.
2. Update `skills/cooper-review/SKILL.md` and `.agents/skills/cooper-review/SKILL.md` (`Pre-PR Finalisation & Pull Request Preparation`) to mandate merge commits and prohibit squash-merge and rebase-merge.
3. Update `.cooper/COOPER.md`, `docs/guide/workflow.md`, and `README.md` to document the merge-commit rule and rationale.
4. Add a requirement and scenarios to `.cooper/specs/documentation/spec.md` via Spec Delta.
5. Add automated regression tests in `tests/docs-guides.test.mjs` verifying that workflow docs, templates, and `cooper-review` skills mandate merge commits and do not recommend squash-merge.

## Scope

### In Scope
- `.cooper/definition/workflow.md` and `templates/workflow.md`
- `skills/cooper-review/SKILL.md` and `.agents/skills/cooper-review/SKILL.md`
- `.cooper/COOPER.md`, `docs/guide/workflow.md`, `README.md`
- `.cooper/specs/documentation/spec.md` (via Spec Delta)
- `tests/docs-guides.test.mjs`

### Out of Scope
- Changing GitHub repository settings via API (maintainers configure branch protection / merge button settings in GitHub UI).
- Modifying `install.sh` or other skills beyond `cooper-review`.
