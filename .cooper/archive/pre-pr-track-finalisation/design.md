# Technical Design: Pre-PR Track Finalisation

## Architecture & Lifecycle Flow

### New Track Finalisation Sequence
Once all phases in `plan.md` are complete and local review (`cooper-review`) passes, **before** running `gh pr create`:
1. **Version Bump (when applicable):** Prompt for version increment (`major`, `minor`, `patch`, or `none`) and update version manifests if selected.
2. **Draft PR Body:** Generate `prbody.md` outside the repository (or remove before committing). In `baseline` mode, distil `proposal.md` and `design.md` (business intent, architectural decisions, trade-offs) into `prbody.md` before deleting the track directory, because the PR description serves as the durable rationale record after teardown.
3. **Pre-PR Finalisation Commit (Mode-Aware):**
   - Sync with `origin/main`.
   - Apply `.cooper/active/<track_id>/spec-deltas/` directly into `.cooper/specs/` (enforcing **Living Files Stand Alone**).
   - **In `baseline` mode:** Delete `.cooper/active/<track_id>/` in this commit so track files never appear in the PR diff or enter `main`'s tree. Prefer squash-merge or merge-commit (merge-commit preserves Git Notes if pushed); avoid rebase-merge.
   - **In `full` mode:** Move `.cooper/active/<track_id>/` to `.cooper/archive/<track_id>/` (and update `.cooper/tracks.md` links accordingly) in this commit so `main` stays atomic under branch protection.
4. **Push Finalised Branch:** `git push -u origin <track_id>`.
5. **Open Pull Request:** Run `gh pr create --title "..." --body-file prbody.md`, then remove `prbody.md`.
6. **PR Review Fixes:** Commit any PR review fixes directly to the branch (and update `.cooper/specs/` if requirements change) without recreating `.cooper/active/<track_id>/`.
7. **Post-Merge Teardown:** Run `git agent-stop <track_id>` after PR merge.

## Files Impacted
- **Skills (`skills/` and `.agents/skills/` mirrors kept byte-identical):**
  - `cooper-review/SKILL.md`: Reorder Section 4.2 to `Pre-PR Finalisation & Pull Request Preparation (gh pr create)`.
  - `cooper-implement/SKILL.md`: Clarify handoff in Section 4 so agents do not open PRs before pre-PR finalisation.
  - `cooper-new-track/SKILL.md`: Update Section 5 `baseline` mode note (`deleted before opening the pull request`).
  - `cooper-setup/SKILL.md`: Update Section 2.6 `baseline` mode and workflow summary bullets.
- **Templates & Project Cooper Docs:**
  - `templates/workflow.md`: Update Principle 11 and `Track Finalization (PR & Teardown)`.
  - `.cooper/definition/workflow.md`: Update Principle 13 and `Track Finalization (PR & Teardown)`.
  - `.cooper/COOPER.md`: Update Section 6 (`Code Review, Pull Request & Teardown`).
- **User Documentation:**
  - `docs/guide/workflow.md`: Update `Repository Modes` and Section 4 (`Quality Review - /cooper-review`).
  - `docs/openspec-vs-conductor-comparison.md`: Update Step 3 sequence diagram to apply spec deltas before opening the PR.
  - `README.md`: Update Value Delivered table and Workflow Summary steps 4–5.
- **Living Specs:**
  - `.cooper/specs/documentation/spec.md`: Update `Requirement: Mode-Aware Track Finalisation and Rationale Preservation` and its `baseline`/`full` mode scenarios.
- **Tests:**
  - `cmd/skills_test.go`: Update `TestSkills_DocumentBaselineAndFullModes` and add `TestPrePRTrackFinalisation` verifying required wording, ordering (finalisation before `gh pr create`), and absence of obsolete pre-merge wording across skills, templates, and `.cooper/` docs.
  - `tests/docs-guides.test.mjs`: Add test verifying `docs/guide/workflow.md`, `templates/workflow.md`, `.cooper/definition/workflow.md`, and `.cooper/COOPER.md` specify pre-PR finalisation without stale pre-merge phrasing.

## Reuse check
Reuse check: none
