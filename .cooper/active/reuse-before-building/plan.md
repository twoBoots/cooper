# Implementation Plan: Reuse Before Building

## Phase 1: Workflow Policy & Tech Stack Template
- [x] Task: Add Reuse Before Building to Workflow Policy and Preferred Libraries to Tech Stack Template (fac28e9)
  - [x] Sub-task: Write failing Go tests in `cmd/skills_test.go` asserting `Reuse Before Building` (lookup order, transitive dependency exclusion, tech-stack change rule) in `templates/workflow.md` and `.cooper/definition/workflow.md`, and the optional `Preferred Libraries` section in `templates/tech-stack.md` and `.cooper/definition/tech-stack.md` (Red)
  - [x] Sub-task: Update `templates/workflow.md`, `.cooper/definition/workflow.md`, `templates/tech-stack.md`, and `.cooper/definition/tech-stack.md` to satisfy the new tests (Green)
  - [x] Sub-task: Verify formatting, Living Files Stand Alone compliance, `go test ./...`, and `go run . validate` (Refactor)
- [x] Task: Phase 1 Verification & Checkpoint (eac9539) [checkpoint: eac9539]
  - [x] Sub-task: Synchronize rules (`git fetch origin main`)
  - [x] Sub-task: Run full automated test suites (`go test ./...`, `go run . validate`, `CI=true npm test`)
  - [x] Sub-task: Present manual verification plan and await user confirmation
  - [x] Sub-task: Commit phase checkpoint with Git Note and push (`git push origin reuse-before-building`)

## Phase 2: Agent Skill Instructions (`cooper-new-track` & `cooper-review`)
- [x] Task: Enforce Reuse Check in Planning and Review Skills (`skills/` & `.agents/skills/`) (fbff785)
  - [x] Sub-task: Write failing Go tests in `cmd/skills_test.go` asserting `Reuse check` and `Reuse check: none` requirements in `skills/cooper-new-track/SKILL.md` and Reuse check diff verification in `skills/cooper-review/SKILL.md` (Red)
  - [x] Sub-task: Update `skills/cooper-new-track/SKILL.md` and `skills/cooper-review/SKILL.md` and mirror byte-for-byte to `.agents/skills/cooper-new-track/SKILL.md` and `.agents/skills/cooper-review/SKILL.md` (Green)
  - [x] Sub-task: Verify skill parity, heading hierarchy (`### N.M`), required mandates, code-path validator (`go run . validate`), and full test suites (`go test ./...`, `CI=true npm test`) (Refactor)
- [x] Task: Phase 2 Verification & Checkpoint (acef2e4) [checkpoint: acef2e4]
  - [x] Sub-task: Synchronize rules (`git fetch origin main`)
  - [x] Sub-task: Run full automated test suites (`go test ./...`, `go run . validate`, `CI=true npm test`)
  - [x] Sub-task: Present manual verification plan and await user confirmation
  - [x] Sub-task: Commit phase checkpoint with Git Note and push (`git push origin reuse-before-building`)
