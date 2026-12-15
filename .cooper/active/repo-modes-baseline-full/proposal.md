# Proposal: Configurable Repository Modes (`baseline` vs `full`)

## Context & Problem
Issue: `twoBoots/cooper#31`

Merging `.cooper/active/` and `.cooper/archive/` into `main` introduces PR diff noise, unbounded archive growth, and stale historical context for future agent sessions. In addition, post-merge spec-delta integration clashes with GitHub branch protection on `main`.

Most track artefacts (`plan.md`, `metadata.json`, `spec-deltas/`) have high value during track execution and near-zero value after merge. The only durable post-merge value—design rationale from `proposal.md` and `design.md`—is better preserved in the PR description (for historical context) and directly in living specs or `.cooper/definition/` (for architectural constraints). Permanent in-repo track archives are only necessary in regulated environments or no-PR workflows.

## Proposed Solution
Introduce a configurable repository mode stored in `.cooper/config.json` (`{"mode": "baseline"}` or `{"mode": "full"}`) with **`baseline` as the default**:

- **`baseline` (default):** Only baseline definitions and living specs live on `main` (no `.cooper/archive/` or `.cooper/tracks.md`). Track files are committed on the track branch for remote backup, mid-track handoff, and review-fix continuity, then deleted in the final pre-merge commit alongside applying `spec-deltas/` to `.cooper/specs/`. `cooper-review` distils `proposal.md` and `design.md` into the PR description. `cooper-rfc` uses the Draft PR body as the RFC and proposes living spec / `definition/` diffs directly.
- **`full` (audit opt-in):** Retains `.cooper/archive/` and `.cooper/tracks.md` on `main` for teams requiring a permanent in-repo audit trail. Spec-delta application and track archival also move into the PR's final commit to eliminate post-merge branch-protection friction.

## Scope

### In Scope
- `.cooper/config.json` schema and mode resolution in `internal/validator` (with backward-compatible inference when `.cooper/config.json` is absent).
- Mode-aware validation in `cooper validate` (skip `tracks.md` parity in `baseline` mode; flag `.cooper/archive/` or `.cooper/tracks.md` when present in `baseline` mode).
- `install.sh` support for `--mode baseline|full` (default `baseline`), scaffolding `.cooper/config.json` and mode-appropriate `.cooper/index.md` and directories.
- Updates to all 6 Cooper skills (`skills/cooper-*/SKILL.md` and synced `.agents/skills/cooper-*/SKILL.md`), workflow docs (`.cooper/definition/workflow.md`, `templates/workflow.md`, `.cooper/COOPER.md`, `AGENTS.template.md`), and VitePress docs (`docs/guide/workflow.md`, `docs/rfc-draft-prs.md`, `README.md`).
- Unit tests in Go (`internal/validator`, `cmd/`) and docs tests (`tests/`).

### Out of Scope
- Migrating `twoBoots/cooper`'s own repository from `full` to `baseline` (tracked separately after this feature ships).
- Sidecar git ref storage (`refs/cooper/tracks/<track_id>`) for track persistence (deferred future option).
- Third-party issue tracker publishing (e.g. Jira) for rationale (optional team-level integration outside core Cooper).
