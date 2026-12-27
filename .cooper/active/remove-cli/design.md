# Technical Design: Remove the Cooper Go CLI

## Architecture Decisions

### 1. Complete Removal of Go Codebase & Module Manifests
Delete all Go source, test, and module files:
- `main.go`
- `go.mod`
- `go.sum`
- `cmd/` (`root.go`, `root_test.go`, `version.go`, `version_test.go`, `update.go`, `update_test.go`, `validate.go`, `validate_test.go`, `installer_test.go`, `skills_test.go`)
- `internal/` (`internal/validator/*`)

No Go code or `go.mod` remains in the repository.

### 2. CI & Release Workflow Restructuring
- **Delete `.github/workflows/release.yml`**: The release workflow exists solely to auto-tag from `cmd/version.go`, cross-compile Go binaries, and publish them to GitHub Releases.
- **Update `.github/workflows/ci.yml`**: Replace the Go validation job with a Node.js CI job using `actions/setup-node@v4` (Node 20, npm cache) that executes:
  1. `npm ci`
  2. `npm test` (`node --test tests/*.test.mjs`)
  3. `npm run docs:build` (verifies VitePress documentation compiles cleanly)

### 3. Installer Simplification (`install.sh`)
Strip all binary download/build helpers and step 7 from `install.sh`:
- Remove `COOPER_RELEASE_BASE_URL`
- Remove `resolve_bin_dir()`, `install_cooper_binary()`, `_cooper_mktemp()`, `_cooper_install_staged()`, and `_cooper_post_process_binary()`
- Remove the step 7 call (`install_cooper_binary`) and update step progress labels from `[1/7]`..`[6/7]` to `[1/6]`..`[6/6]`
- Update the comment in `relocate_troop_reference()` to remove the reference to `'cooper validate'`

### 4. Documentation & Living Specs Cleanup
- **`README.md`**:
  - Remove the Release workflow badge (`release.yml`).
  - Remove "and CLI" / "plus an optional Go CLI for deterministic spec validation" phrasing.
  - Remove item 6 ("Optional CLI Binary") from "What `install.sh` Does".
  - Remove the entire `## 🚀 The cooper CLI` section (including "Why validation is the whole CLI", "Scaffolding and track management", and the v1.2.0 removal note).
- **`docs/index.md`**:
  - Update Quickstart copy from "Install the Cooper CLI with a single command:" to "Install Cooper with a single command:".
- **`docs/guide/getting-started.md`**:
  - Remove `- **Go** 1.27+ (if building the CLI from source)` from Prerequisites.
  - Update Installation copy from "You can install the Cooper CLI using the official installer:" to "You can install Cooper using the official installer:".
  - Remove the `cooper validate` block from "Initializing Cooper in a Repository".
- **Living Specs**:
  - Remove `.cooper/specs/cli/` completely when applying `spec-deltas/cli/spec.md`.
  - Apply `spec-deltas/installer/spec.md` to `.cooper/specs/installer/spec.md`.
  - Apply `spec-deltas/documentation/spec.md` to `.cooper/specs/documentation/spec.md`.

### 5. Verification Strategy (TDD)
- Add Node.js tests under `tests/` (run by `npm test`) verifying:
  - No Go CLI artifacts (`main.go`, `go.mod`, `go.sum`, `cmd/`, `internal/`) or `.github/workflows/release.yml` exist.
  - `.github/workflows/ci.yml` runs `npm test` and `npm run docs:build` and contains no Go or `cooper validate` steps.
  - `install.sh` passes `bash -n` syntax validation and contains no binary download/install logic (`install_cooper_binary`, `COOPER_RELEASE_BASE_URL`).
  - `README.md`, `docs/index.md`, and `docs/guide/getting-started.md` contain no `cooper validate`, `cooper update`, or `Cooper CLI` references.

## Reuse check
Reuse check: none
