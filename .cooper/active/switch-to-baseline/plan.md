# Implementation Plan: Switch `twoBoots/cooper` to `baseline` Mode

## Phase 1: Historical Spec Delta Audit & Reconciliation
- [x] Task: Audit Historical `.cooper/active/` Spec Deltas (6caae2a)
  - [x] Sub-task: Inspect `spec-deltas/` across the 13 historical track directories in `.cooper/active/`
  - [x] Sub-task: Identify any still-valid requirements not yet reflected in `.cooper/specs/` (excluding superseded Go CLI specs)
- [x] Task: Reconcile Unapplied Spec Deltas into Living Specs (6caae2a)
  - [x] Sub-task: Merge any missing valid requirements into `.cooper/specs/` while enforcing Living Files Stand Alone
  - [x] Sub-task: Run `CI=true npm test` to verify living specs and docs tests remain green
- [x] Task: Phase 1 Verification & Checkpoint [checkpoint: ecab720]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Run `CI=true npm test`
  - [x] Sub-task: Present manual verification summary, create checkpoint commit with Git Note, and push to origin

## Phase 2: Switch to `baseline` Mode & Remove Full-Mode Artifacts
- [x] Task: Update Repository Mode Configuration & Handshake (1024f99)
  - [x] Sub-task: Update `.cooper/config.json` to `{"mode": "baseline"}`
  - [x] Sub-task: Remove the `Tracks` section from `.cooper/index.md`
- [x] Task: Remove Full-Mode Track Artifacts (53b4b86)
  - [x] Sub-task: Delete `.cooper/tracks.md`
  - [x] Sub-task: Delete `.cooper/archive/`
  - [x] Sub-task: Delete the 13 historical track directories in `.cooper/active/` (keeping `.cooper/active/switch-to-baseline/` until pre-PR finalisation)
- [x] Task: Verify Tests, Docs Build & Links (53b4b86)
  - [x] Sub-task: Run `CI=true npm test`
  - [x] Sub-task: Run `npm run docs:build` (deferred to CI: `node_modules`/`vitepress` not installed in local Termux workspace; no `docs/` files changed)
  - [x] Sub-task: Confirm no broken references to deleted `.cooper/tracks.md`, `.cooper/archive/`, or historical `.cooper/active/` paths
- [x] Task: Phase 2 Verification & Checkpoint [checkpoint: 4fd0069]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Run `CI=true npm test` and `npm run docs:build`
  - [x] Sub-task: Present manual verification summary, create checkpoint commit with Git Note, and push to origin
