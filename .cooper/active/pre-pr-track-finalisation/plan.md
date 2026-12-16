# Implementation Plan: Pre-PR Track Finalisation

## Phase 1: Skills, Templates, Docs & Regression Tests
- [ ] Task: Update and expand Go & Node regression tests for pre-PR finalisation (Red)
  - [ ] Sub-task: Update `cmd/skills_test.go` and add pre-PR finalisation assertions (wording, ordering before `gh pr create`, no stale pre-merge text)
  - [ ] Sub-task: Add pre-PR finalisation assertions to `tests/docs-guides.test.mjs`
  - [ ] Sub-task: Verify new tests fail against existing pre-merge files
- [ ] Task: Update Cooper skills (`skills/` and `.agents/skills/` mirrors)
  - [ ] Sub-task: Update `cooper-review`, `cooper-implement`, `cooper-new-track`, and `cooper-setup` SKILL.md files in `skills/` and `.agents/skills/`
- [ ] Task: Update workflow templates, Cooper manuals, and user docs
  - [ ] Sub-task: Update `templates/workflow.md`, `.cooper/definition/workflow.md`, and `.cooper/COOPER.md`
  - [ ] Sub-task: Update `docs/guide/workflow.md`, `docs/openspec-vs-conductor-comparison.md`, and `README.md`
- [ ] Task: Verify Green & Refactor
  - [ ] Sub-task: Run `go test ./...`, `go vet ./...`, `gofmt`, coverage >80%, `npm test`, and `cooper validate`
- [ ] Task: Phase 1 Verification & Checkpoint
