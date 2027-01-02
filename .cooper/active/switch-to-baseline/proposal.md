# Proposal: Switch `twoBoots/cooper` Repository to `baseline` Mode

## Context & Problem
The `twoBoots/cooper` repository currently operates in `full` mode (`.cooper/config.json` has `{"mode": "full"}`), even though Cooper recommends `baseline` mode as the default for standard GitHub PR workflows.

Keeping `twoBoots/cooper` in `full` mode has produced the exact overhead `baseline` mode was designed to eliminate:
- `main` currently carries 130 historical track files across 13 completed tracks still sitting in `.cooper/active/` and 8 tracks in `.cooper/archive/`, compared to 3 living spec files in `.cooper/specs/`.
- `.cooper/tracks.md` has drifted (completed tracks still link to `.cooper/active/`, and `rfc-cooper-cli-mcp` remains marked open despite the Go CLI having been removed).
- Future agent sessions inspecting the repository encounter stale proposals, designs, and plans for removed or superseded functionality.
- Dogfooding `full` mode instead of `baseline` mode leaves Cooper's recommended default lifecycle unexercised in its own repository.

## Proposed Solution
Migrate `twoBoots/cooper` from `full` mode to `baseline` mode:
1. Audit the 13 historical tracks currently in `.cooper/active/` for any unapplied `spec-deltas/` and reconcile any still-valid requirements into `.cooper/specs/` (enforcing **Living Files Stand Alone**).
2. Update `.cooper/config.json` from `{"mode": "full"}` to `{"mode": "baseline"}`.
3. Update `.cooper/index.md` to remove the `Tracks` section (links to `tracks.md`, `active/`, and `archive/`).
4. Delete `.cooper/tracks.md`, `.cooper/archive/`, and the 13 historical track directories in `.cooper/active/` (leaving only `.cooper/active/switch-to-baseline/` during execution, which will be deleted in the pre-PR finalisation commit under `baseline` mode).
5. Verify the existing Node.js test suite (`npm test`) and VitePress documentation build (`npm run docs:build`) pass without regressions.

## Scope

### In Scope
- Auditing historical `.cooper/active/` tracks for unapplied spec deltas and reconciling valid ones into `.cooper/specs/`.
- Switching `.cooper/config.json` to `{"mode": "baseline"}`.
- Updating `.cooper/index.md` to match the `baseline` mode handshake format.
- Removing `.cooper/tracks.md`, `.cooper/archive/`, and all 13 historical track directories in `.cooper/active/`.
- Updating `.cooper/specs/installer/spec.md` with a scenario covering brownfield `full`-to-`baseline` migration.

### Out of Scope
- Adding new repo-cleanliness tests in `tests/` (test suite remains focused on docs and skills).
- Changing `install.sh`, `skills/cooper-*/SKILL.md`, or `docs/` content (already mode-aware).
- Modifying git history (historical tracks remain accessible via `git log`).
