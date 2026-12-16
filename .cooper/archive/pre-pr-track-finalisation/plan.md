# Implementation Plan: Pre-PR Track Finalisation

## Phase 1: Skills, Templates, Docs & Regression Tests
- [x] Task: Update and expand Go & Node regression tests for pre-PR finalisation (Red) (9a62df3)
  - [x] Sub-task: Update `cmd/skills_test.go` and add pre-PR finalisation assertions (wording, ordering before `gh pr create`, no stale pre-merge text)
  - [x] Sub-task: Add pre-PR finalisation assertions to `tests/docs-guides.test.mjs`
  - [x] Sub-task: Verify new tests fail against existing pre-merge files
- [x] Task: Update Cooper skills (`skills/` and `.agents/skills/` mirrors) (9a62df3)
  - [x] Sub-task: Update `cooper-review`, `cooper-implement`, `cooper-new-track`, and `cooper-setup` SKILL.md files in `skills/` and `.agents/skills/`
- [x] Task: Update workflow templates, Cooper manuals, and user docs (9a62df3)
  - [x] Sub-task: Update `templates/workflow.md`, `.cooper/definition/workflow.md`, and `.cooper/COOPER.md`
  - [x] Sub-task: Update `docs/guide/workflow.md`, `docs/openspec-vs-conductor-comparison.md`, and `README.md`
- [x] Task: Verify Green & Refactor (9a62df3)
  - [x] Sub-task: Run `go test ./...`, `go vet ./...`, `gofmt`, coverage >80%, `npm test`, and `cooper validate`
- [x] Task: Phase 1 Verification & Checkpoint
