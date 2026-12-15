# Implementation Plan: Mode-Aware Rationale Links

## Phase 1: Validator Regression Coverage
- [x] Task: Commit Permalink Rationale Links Pass Validation (`internal/validator/link_auditor_test.go`, `internal/validator/code_path_auditor_test.go`) (b61b4d3)
  - [x] Sub-task: Write tests: an `https://` commit permalink rationale link raises no `link/target-exists` error; a relative `.cooper/archive/` link with no archive directory is reported; a backticked commit permalink in a skill raises no `link/code-path-exists` error (Red, or characterisation if already green)
    - Characterisation: all four passed on first run.
  - [x] Sub-task: Change validator code only if a test fails (Green)
    - No change needed: both link rules already skip URLs.
  - [x] Sub-task: Refactor and verify `go test -cover ./internal/validator/...` stays >80% (Refactor)
    - Coverage 94.9%.
- [x] Task: Phase 1 Verification & Checkpoint [checkpoint: 6586ddb]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Run `go test -race -cover ./...` and `go vet ./...`
  - [x] Sub-task: Present manual verification plan and record the outcome
    - Not requested interactively: unattended run, human verification in PR review.
  - [x] Sub-task: Commit Phase 1 checkpoint with verification Git Note and push

## Phase 2: Mode-Aware Wording in Workflow, Templates, and Skills
- [x] Task: Parity Tests for Mode-Aware Rationale Links (`cmd/skills_test.go`) (7c0e8fa)
  - [x] Sub-task: Write `TestSkills_RationaleLinksAreModeAware` and `TestWorkflow_RationaleLinksAreModeAwareAndInParity` (Red)
    - 13 assertions failed against the old wording.
- [x] Task: Update Workflow and Template (`.cooper/definition/workflow.md`, `templates/workflow.md`) (4ce2477)
  - [x] Sub-task: Replace the Rationale Links exception with the two-mode wording, identical in both files (Green)
- [x] Task: Update Skills (`skills/cooper-new-track`, `cooper-rfc`, `cooper-implement`, `cooper-review`, `cooper-setup`) (2e8dfbd)
  - [x] Sub-task: Add the shared `baseline` clause, the review check, and the `cooper-setup` audit and migration steps (Green)
  - [x] Sub-task: Verify `.agents/skills/` matches `skills/` and run `go test ./cmd/...` (Refactor)
- [x] Task: Phase 2 Verification & Checkpoint [checkpoint: 53a4bc8]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Run `go test -race -cover ./...`, `go vet ./...`, `CI=true npm test`, and `go run . validate`
  - [x] Sub-task: Present manual verification plan and record the outcome
    - Not requested interactively: unattended run, human verification in PR review.
  - [x] Sub-task: Commit Phase 2 checkpoint with verification Git Note and push

## Phase 3: Track Completion
- [x] Task: Apply Spec Delta to `.cooper/specs/documentation/spec.md` and Open Pull Request
  - [x] Sub-task: Apply the `documentation` and `cli` Spec Deltas, enforcing Living Files Stand Alone
  - [x] Sub-task: Mark the track complete in `.cooper/tracks.md` and `metadata.json`
  - [x] Sub-task: Push and open a Pull Request against `main`
    - Moving `.cooper/active/baseline-rationale-links/` to `.cooper/archive/` remains for the final pre-merge commit after approval.
