# Spec Delta: Framework Documentation & Guidelines

## Capability
`documentation` (`.cooper/specs/documentation/spec.md`)

## Requirements

### Requirement: Mode-Aware Track Finalisation and Rationale Preservation
- Cooper workflow documentation and agent skills SHALL define pre-merge spec-delta integration for both `baseline` and `full` modes, and require rationale distillation into the Pull Request description in `baseline` mode.
+ Cooper workflow documentation and agent skills SHALL define pre-PR track finalisation—applying spec deltas into living specs and cleaning up or archiving the active track directory before running `gh pr create`—for both `baseline` and `full` modes, and SHALL require rationale distillation into the Pull Request description before deletion in `baseline` mode.

#### Scenario: Baseline Mode Track Finalisation
- - GIVEN a track ready to merge in a `baseline` mode repository
- - WHEN executing `cooper-review` and PR finalisation
- - THEN `cooper-review` MUST distil `proposal.md` and `design.md` into the Pull Request description
- - AND track files under `.cooper/active/<track_id>/` MUST remain committed on the branch through review fixes
- - AND the final pre-merge commit MUST sync `origin/main`, apply `spec-deltas/` into `.cooper/specs/` (enforcing Living Files Stand Alone), and delete `.cooper/active/<track_id>/` so track files never enter `main`'s tree.
+ - GIVEN a track whose phases are complete and local `cooper-review` has passed in a `baseline` mode repository
+ - WHEN executing pre-PR finalisation before running `gh pr create`
+ - THEN `cooper-review` MUST distil `proposal.md` and `design.md` into the Pull Request description (drafted outside the repository or removed before committing) before deleting the track directory
+ - AND the pre-PR finalisation commit MUST sync `origin/main`, apply `spec-deltas/` into `.cooper/specs/` (enforcing Living Files Stand Alone), and delete `.cooper/active/<track_id>/` before pushing the branch and opening the Pull Request so track files never appear in PR diffs or enter `main`'s tree
+ - AND any subsequent PR review fixes MUST be committed directly to the branch (and `.cooper/specs/` if requirements change) without recreating `.cooper/active/<track_id>/`.

#### Scenario: Full Mode Track Finalisation
- - GIVEN a track ready to merge in a `full` mode repository
- - WHEN executing PR finalisation
- - THEN the final pre-merge commit MUST sync `origin/main`, apply `spec-deltas/` into `.cooper/specs/` (enforcing Living Files Stand Alone), and move `.cooper/active/<track_id>/` to `.cooper/archive/<track_id>/` within the Pull Request.
+ - GIVEN a track whose phases are complete and local `cooper-review` has passed in a `full` mode repository
+ - WHEN executing pre-PR finalisation before running `gh pr create`
+ - THEN the pre-PR finalisation commit MUST sync `origin/main`, apply `spec-deltas/` into `.cooper/specs/` (enforcing Living Files Stand Alone), and move `.cooper/active/<track_id>/` to `.cooper/archive/<track_id>/` before pushing the branch and opening the Pull Request so `main` stays atomic under branch protection
+ - AND any subsequent PR review fixes MUST be committed directly to the branch (and `.cooper/specs/` if requirements change) without recreating `.cooper/active/<track_id>/`.
