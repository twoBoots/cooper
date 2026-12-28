# Proposal: Remove the Cooper Go CLI

## Rationale
Cooper's core value is a self-contained, agent-agnostic Spec-Driven Development (SDD) framework expressed in markdown definitions, living capability specs, agent skills (`.agents/skills/`), and [Troop](https://github.com/twoBoots/troop) worktrees. Maintaining a Go CLI binary (`cooper`), its validator engine, self-updater, and cross-platform release pipeline adds toolchain overhead, binary distribution complexity, and maintenance burden without being required to use Cooper.

## User Benefit
- **Zero-Binary Simplicity:** Cooper becomes a pure markdown, shell-installer, and agent-skill framework with no Go toolchain, binary downloads, or release artifacts to manage.
- **Faster, Cleaner Installation:** `install.sh` focuses strictly on scaffolding `.cooper/`, `.agents/skills/`, `.claude/` bridge, `AGENTS.md`, and Troop worktree setup (6 steps instead of 7).
- **Streamlined CI:** GitHub Actions CI validates the Node.js test suite (`npm test`) and VitePress documentation build (`npm run docs:build`) directly, without Go builds or binary releases.

## Scope Boundaries

### In Scope
- Remove all Go CLI source, tests, and module manifests: `main.go`, `go.mod`, `go.sum`, `cmd/`, and `internal/`.
- Delete `.github/workflows/release.yml` (Go binary cross-compilation and GitHub Releases).
- Update `.github/workflows/ci.yml` to run Node.js `npm test` and `npm run docs:build` instead of Go formatting, linting, coverage, and `go run . validate`.
- Remove binary installation logic (`COOPER_RELEASE_BASE_URL`, `resolve_bin_dir`, `install_cooper_binary`, `_cooper_mktemp`, `_cooper_install_staged`, `_cooper_post_process_binary`, and step 7) from `install.sh` and renumber steps `[1/6]` through `[6/6]`.
- Remove CLI references, commands, Go prerequisites, and the Release badge from `README.md`, `docs/index.md`, and `docs/guide/getting-started.md`.
- Retire `.cooper/specs/cli/spec.md` (removing `.cooper/specs/cli/`) and update living specs for `installer` and `documentation` via Spec Deltas.
- Add Node.js regression tests verifying that CLI files/workflows are absent and documentation/installer contain no stale CLI references.

### Out of Scope
- Migrating former Go installer/skill tests (`cmd/installer_test.go`, `cmd/skills_test.go`) to Node.js (explicitly deleted with Go).
- Removing historical archived tracks under `.cooper/archive/`.
- Changing `.cooper/definition/workflow.md` or agent skill behavior beyond removing any CLI references.
