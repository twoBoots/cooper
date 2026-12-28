# Implementation Plan: Remove the Cooper Go CLI (`remove-cli`)

## Phase 1: Remove Go CLI Codebase & Update CI/Release Workflows

- [x] Task: Remove Go CLI Source, Tests, and Module Manifests (63121d3)
  - [x] Sub-task: Write failing Node.js test in `tests/cli-removal.test.mjs` asserting `main.go`, `go.mod`, `go.sum`, `cmd/`, and `internal/` are absent (Red)
  - [x] Sub-task: Delete `main.go`, `go.mod`, `go.sum`, `cmd/`, and `internal/` (Green)
  - [x] Sub-task: Refactor & verify `npm test` passes (Refactor)

- [x] Task: Remove Release Workflow & Migrate CI to Node.js (43add4c)
  - [x] Sub-task: Write failing Node.js test in `tests/cli-removal.test.mjs` asserting `.github/workflows/release.yml` is absent and `.github/workflows/ci.yml` runs `npm test` and `npm run docs:build` without Go or `cooper validate` steps (Red)
  - [x] Sub-task: Delete `.github/workflows/release.yml` and update `.github/workflows/ci.yml` to run `npm ci`, `npm test`, and `npm run docs:build` (Green)
  - [x] Sub-task: Refactor & verify `npm test` passes (Refactor)

- [x] Task: Phase 1 Verification & Checkpoint [checkpoint: ae3c56c]

---

## Phase 2: Simplify Installer & Clean Up Documentation

- [x] Task: Remove Binary Installation from `install.sh` (a9062f3)
  - [x] Sub-task: Write failing Node.js test in `tests/cli-removal.test.mjs` verifying `install.sh` passes `bash -n`, has no `install_cooper_binary` or `COOPER_RELEASE_BASE_URL`, and uses 6 numbered steps (Red)
  - [x] Sub-task: Strip binary installation helpers, `COOPER_RELEASE_BASE_URL`, step 7, and stale `cooper validate` comment from `install.sh`, renumbering steps `[1/6]` through `[6/6]` (Green)
  - [x] Sub-task: Refactor & verify `npm test` passes (Refactor)

- [x] Task: Remove CLI References from Public Documentation (5471434)
  - [x] Sub-task: Write failing Node.js test in `tests/cli-removal.test.mjs` asserting `README.md`, `docs/index.md`, and `docs/guide/getting-started.md` contain no `cooper validate`, `cooper update`, `Cooper CLI`, Go CLI build prerequisites, or `release.yml` badge (Red)
  - [x] Sub-task: Update `README.md`, `docs/index.md`, and `docs/guide/getting-started.md` to remove all CLI sections, commands, Go prerequisites, and Release badge (Green)
  - [x] Sub-task: Refactor & verify `npm test` and `npm run docs:build` pass (Refactor)

- [x] Task: Phase 2 Verification & Checkpoint [checkpoint: bf8fe4c]
