# Spec Delta: Framework Documentation & Guidelines (`documentation`)

## Requirements

+ ### Requirement: Mode-Aware Track Finalisation and Rationale Preservation
+ Cooper workflow documentation and agent skills SHALL define pre-merge spec-delta integration for both `baseline` and `full` modes, and require rationale distillation into the Pull Request description in `baseline` mode.
+
+ #### Scenario: Baseline Mode Track Finalisation
+ - GIVEN a track ready to merge in a `baseline` mode repository
+ - WHEN executing `cooper-review` and PR finalisation
+ - THEN `cooper-review` MUST distil `proposal.md` and `design.md` into the Pull Request description
+ - AND track files under `.cooper/active/<track_id>/` MUST remain committed on the branch through review fixes
+ - AND the final pre-merge commit MUST sync `origin/main`, apply `spec-deltas/` into `.cooper/specs/` (enforcing Living Files Stand Alone), and delete `.cooper/active/<track_id>/` so track files never enter `main`'s tree.
+
+ #### Scenario: Full Mode Track Finalisation
+ - GIVEN a track ready to merge in a `full` mode repository
+ - WHEN executing PR finalisation
+ - THEN the final pre-merge commit MUST sync `origin/main`, apply `spec-deltas/` into `.cooper/specs/` (enforcing Living Files Stand Alone), and move `.cooper/active/<track_id>/` to `.cooper/archive/<track_id>/` within the Pull Request.
+
+ #### Scenario: Baseline Mode Status Discovery Without Tracks Registry
+ - GIVEN a repository configured in `baseline` mode
+ - WHEN running `cooper-status`, `cooper-implement`, or `cooper-review`
+ - THEN active tracks MUST be discovered via `git troop` and worktree `.cooper/active/` directories without requiring `.cooper/tracks.md`.
