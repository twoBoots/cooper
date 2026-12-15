# Implementation Plan: Configurable Repository Modes (`baseline` vs `full`)

## Phase 1: Validator Mode Resolution & Baseline Enforcement (Go CLI)
- [x] Task: Config Parser & Backward-Compatible Mode Resolution (`internal/validator/config.go`) (591f25b)
  - [x] Sub-task: Write unit tests for `LoadRepoConfig` covering explicit `baseline`, explicit `full`, invalid JSON, unsupported mode, and absent-config inference (`tracks.md`/`archive/` -> `full`, otherwise `baseline`) (Red)
  - [x] Sub-task: Implement `RepoConfig`, `RepoModeBaseline`, `RepoModeFull`, and `LoadRepoConfig` in `internal/validator/config.go` (Green)
  - [x] Sub-task: Refactor and verify >80% coverage (Refactor)
- [x] Task: Mode-Aware Validation Engine (`internal/validator/engine.go`, `internal/validator/metadata.go`) (3564877)
  - [x] Sub-task: Write unit tests for `ValidateBaselineCleanliness` and `ValidateRepository` in `baseline` mode (skips `tracks.md` parity, fails when `.cooper/tracks.md` or `.cooper/archive/` exists) and `full` mode (enforces `tracks.md` parity) (Red)
  - [x] Sub-task: Implement `ValidateBaselineCleanliness` and wire mode-aware branching into `ValidateRepository` (Green)
  - [x] Sub-task: Refactor and verify `go test ./...` passes with >80% coverage (Refactor)
- [x] Task: Phase 1 Verification & Checkpoint [checkpoint: dc9377f]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Run `go test -race -cover ./...` and `go vet ./...`
  - [x] Sub-task: Present manual verification plan and obtain user approval
  - [x] Sub-task: Commit Phase 1 checkpoint with verification Git Note and push

## Phase 2: Installer Mode Scaffolding (`install.sh`)
- [x] Task: Mode Flag Parsing & Scaffolding Helper (`install.sh`, `cmd/installer_test.go`) (bce01d1)
  - [x] Sub-task: Write tests in `cmd/installer_test.go` covering default `baseline` mode (writes `.cooper/config.json`, omits `tracks.md` and `archive/`, clean `index.md`), `--mode full` opt-in, invalid `--mode` rejection, and `cooper validate` passing on both freshly scaffolded layouts (Red)
  - [x] Sub-task: Implement `--mode baseline|full` argument parsing and `scaffold_cooper_mode_files` helper in `install.sh` (Green)
  - [x] Sub-task: Refactor and verify `bash -n install.sh` and `go test ./cmd/...` pass (Refactor)
- [x] Task: Phase 2 Verification & Checkpoint [checkpoint: 1883b64]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Run `go test -race -cover ./...`
  - [x] Sub-task: Present manual verification plan and obtain user approval
  - [x] Sub-task: Commit Phase 2 checkpoint with verification Git Note and push

## Phase 3: Cooper Skills & Skill Parity Tests
- [x] Task: Skill Tests for Mode Awareness (`cmd/skills_test.go`) (93713ee)
  - [x] Sub-task: Write tests in `cmd/skills_test.go` verifying mode configuration in `cooper-setup`, PR rationale distillation and final-commit cleanup in `cooper-review`, Draft PR RFC behaviour in `cooper-rfc`, and `.agents/skills` parity (Red)
  - [x] Sub-task: Update all 6 skills in `skills/cooper-*/SKILL.md` (`cooper-setup`, `cooper-new-track`, `cooper-implement`, `cooper-review`, `cooper-rfc`, `cooper-status`) for `baseline` and `full` modes (Green)
  - [x] Sub-task: Mirror updated skills to `.agents/skills/cooper-*/SKILL.md` and verify `go test ./cmd/...` passes (Refactor)
- [x] Task: Phase 3 Verification & Checkpoint [checkpoint: cce6ef7]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Run `go test -race -cover ./...`
  - [x] Sub-task: Present manual verification plan and obtain user approval
  - [x] Sub-task: Commit Phase 3 checkpoint with verification Git Note and push

## Phase 4: Workflow Templates & Documentation
- [x] Task: Workflow & Reference Docs Update (b6a8050)
  - [x] Sub-task: Update docs test assertions (`tests/docs-workflow.test.mjs`, `tests/docs-guides.test.mjs`) to verify `baseline` vs `full` mode documentation and pre-merge spec-delta finalisation (Red)
  - [x] Sub-task: Update `.cooper/definition/workflow.md`, `templates/workflow.md`, `.cooper/COOPER.md`, `AGENTS.template.md`, `README.md`, `docs/guide/workflow.md`, and `docs/rfc-draft-prs.md` (Green)
  - [x] Sub-task: Verify `npm test`, `go test ./...`, and `cooper validate` all pass cleanly (Refactor)
- [x] Task: Phase 4 Verification & Checkpoint [checkpoint: 44460c2]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Run full Go + Node test suites and `cooper validate`
  - [x] Sub-task: Present manual verification plan and obtain user approval
  - [x] Sub-task: Commit Phase 4 checkpoint with verification Git Note and push
