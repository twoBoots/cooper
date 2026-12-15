# Spec Delta: Cooper RFC Planning & Review Protocol (`cooper-rfc`)

## Requirements

### Requirement: RFC Graduation & Merge Gate
- The `cooper-rfc` skill SHALL update metadata, register child implementation tracks, mark the PR ready for merge, and enforce human merge approval before downstream execution begins.
+ The `cooper-rfc` skill SHALL mark the PR ready for merge and enforce human merge approval before downstream execution begins, adapting artifact persistence to the configured repository mode (`baseline` or `full`).

#### Scenario: Transition to Approved and Register Tracks
- - GIVEN an approved RFC in `cooper-rfc`
+ - GIVEN an approved RFC in `cooper-rfc` in a `full` mode repository
- WHEN graduating the RFC
- THEN the agent MUST update `metadata.json` status to `approved`, update `rfc.md` status to `Approved`, append decomposed child tracks to `.cooper/tracks.md`, mark the PR ready with `gh pr ready`, and await human maintainer merge to `main`.

+ #### Scenario: Baseline Mode Draft PR as RFC
+ - GIVEN a repository configured in `baseline` mode
+ - WHEN drafting and graduating an RFC with `cooper-rfc`
+ - THEN the Draft PR body MUST serve as the RFC document (problem, architecture, trade-offs, track breakdown, and reviewer actions)
+ - AND the branch MUST propose living specification (`.cooper/specs/`) or `.cooper/definition/` diffs directly without committing `.cooper/active/<rfc_id>/` or `.cooper/tracks.md` to `main`
+ - AND upon approval, the agent MUST mark the PR ready with `gh pr ready` and await human maintainer merge to `main`.
