# Proposal: Move Track Finalisation Before Opening Pull Requests

## Summary
Shift Cooper track finalisation—applying `.cooper/active/<track_id>/spec-deltas/` into `.cooper/specs/` and cleaning up `.cooper/active/<track_id>/` (deleting it in `baseline` mode or archiving it to `.cooper/archive/<track_id>/` in `full` mode)—from a post-approval pre-merge commit to a pre-PR finalisation commit executed **before** `gh pr create`.

## Motivation & Value
Previously, Cooper instructed agents to open a pull request while `.cooper/active/<track_id>/` was still on the branch, and only apply spec deltas and delete or archive the track directory in a final pre-merge commit after PR approval. In practice, that sequence caused four problems:
1. **Noisy PR diffs in `baseline` mode:** `.cooper/active/<track_id>/` files appeared in PR diffs despite `baseline` mode's promise of clean `main` and PR diffs.
2. **Accidental merges of unfinalised tracks:** Once a PR was approved, reviewers or maintainers could merge it immediately, accidentally landing `.cooper/active/<track_id>/` on `main` without integrating spec deltas or archiving/deleting the track folder.
3. **Unreviewed living spec diffs:** Reviewers never saw the actual `.cooper/specs/` changes during PR review because spec deltas were only applied after approval.
4. **Extra post-approval CI cycle:** Pushing a finalisation commit after approval re-triggered CI and could dismiss required approvals under branch protection.

Finalising before opening the PR resolves all four issues while preserving remote backup and handoff of `.cooper/active/<track_id>/` during active implementation.

## Scope
- Update Cooper skills (`skills/cooper-{review,implement,new-track,setup}/SKILL.md`) and installed mirrors (`.agents/skills/cooper-*/SKILL.md`).
- Update workflow templates and project Cooper docs (`templates/workflow.md`, `.cooper/definition/workflow.md`, `.cooper/COOPER.md`).
- Update user-facing documentation (`docs/guide/workflow.md`, `docs/openspec-vs-conductor-comparison.md`, `README.md`).
- Update living capability specification (`.cooper/specs/documentation/spec.md`) via Spec Delta.
- Update and expand Go (`cmd/skills_test.go`) and Node (`tests/docs-guides.test.mjs`) regression tests to verify pre-PR finalisation ordering and absence of stale post-approval pre-merge wording.

## Out of Scope
- `cooper-rfc` Draft PR lifecycle (RFCs intentionally use Draft PRs for collaborative design review before track decomposition).
- Changes to the Go CLI `cooper validate` validation rules (no CLI behavior changes required).
