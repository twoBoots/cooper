# Design: Configurable Repository Modes (`baseline` vs `full`)

## 1. Configuration Contract (`.cooper/config.json`)

```json
{
  "mode": "baseline"
}
```

- Valid values for `mode`: `"baseline"` | `"full"`.
- **Resolution & Backward Compatibility (`ResolveRepoMode(cooperDir string)`):**
  1. If `.cooper/config.json` exists: parse JSON and validate `mode` is `"baseline"` or `"full"`. Invalid JSON or unknown mode produces a `ValidationError` (`config/json-syntax` or `config/mode-valid`).
  2. If `.cooper/config.json` does **not** exist:
     - If `.cooper/tracks.md` or `.cooper/archive/` exists, infer `"full"` so existing Cooper repositories continue validating without breaking.
     - Otherwise, default to `"baseline"`.

## 2. Validator Changes (`internal/validator`)

### New `config.go` (+ `config_test.go`)
- `RepoConfig` struct with `Mode string`.
- `RepoModeBaseline = "baseline"`, `RepoModeFull = "full"`.
- `LoadRepoConfig(cooperDir string) (mode string, errs []ValidationError)`: parses `.cooper/config.json` or falls back to backward-compatible inference.

### `engine.go` & `metadata.go`
- In `ValidateRepository(rootDir string)`:
  1. Call `LoadRepoConfig(cooperDir)` and append any config errors.
  2. Living specs validation (`.cooper/specs/`) and active track validation (`.cooper/active/`) run identically in both modes (active tracks exist on track branches during development in both modes).
  3. **In `full` mode:** run `ValidateTracksRegistryParity(cooperDir)` as today.
  4. **In `baseline` mode:**
     - Skip `ValidateTracksRegistryParity`.
     - Run `ValidateBaselineCleanliness(cooperDir)`:
       - Report error (`baseline/no-tracks-registry`) if `.cooper/tracks.md` exists.
       - Report error (`baseline/no-archive-dir`) if `.cooper/archive/` exists and is non-empty (or exists at all on the repo tree).
  5. Audit markdown links (`AuditRepositoryLinks`) as today.

## 3. Installer Changes (`install.sh` & `cmd/installer_test.go`)

- Add CLI flag parsing to `install.sh`:
  - Supports `--mode baseline` (default), `--mode full`, `--mode=baseline`, `--mode=full`, plus positional `[target_directory]`.
  - Rejects invalid `--mode` values with non-zero exit and clear usage message.
- Extract a testable helper function `scaffold_cooper_mode_files <mode>` (callable in `COOPER_INSTALL_LIB_ONLY=1` test mode):
  - Writes `.cooper/config.json` with `{"mode": "<mode>"}`.
  - In `baseline` mode:
    - Creates `.cooper/definition`, `.cooper/code_styleguides`, `.cooper/specs`, `.agents/skills` (does **not** create `.cooper/archive/` or `.cooper/tracks.md`).
    - Writes `.cooper/index.md` without the `Tracks` section linking to `tracks.md` / `archive/` (so `cooper validate`'s link auditor passes cleanly).
  - In `full` mode:
    - Creates `.cooper/archive` and initializes `.cooper/tracks.md` if missing.
    - Writes `.cooper/index.md` including `Tracks Registry`, `Active Tracks`, and `Archive`.
- Note on Conductor migration: if `conductor/tracks` is migrated and mode was not explicitly set to `baseline`, warn or keep migrated archive only in `full` mode.

## 4. Skill & Workflow Updates

All 6 skills under `skills/cooper-*/SKILL.md` (and mirrored to `.agents/skills/cooper-*/SKILL.md` to satisfy `TestSkills_InstalledCopyMatchesSource`):

1. **`cooper-setup`:**
   - Prompts user to confirm repository mode (`baseline` recommended default vs `full` audit opt-in) via interactive question tool.
   - Writes `.cooper/config.json`, scaffolds mode-appropriate `.cooper/index.md`, and creates `.cooper/tracks.md` + `.cooper/archive/` only in `full` mode.
   - Supports switching modes in brownfield repos (e.g. migrating `full` -> `baseline` removes `tracks.md`/`archive/` links from `index.md`).

2. **`cooper-new-track`:**
   - Reads `.cooper/config.json` to determine mode.
   - In `baseline` mode: skips updating `.cooper/tracks.md` during registration (Step 5); still commits `.cooper/active/<track_id>/` on the track branch and pushes to remote for backup and handoff.
   - In `full` mode: retains `.cooper/tracks.md` registration.

3. **`cooper-implement`:**
   - Reads `.cooper/config.json`.
   - Identifies active track via `git troop` (and `.cooper/tracks.md` only in `full` mode).
   - Git Notes are framed as optional local scratch in `baseline` mode (retained on merge-commit, dropped on squash/rebase).
   - At track completion (Step 4): skips updating `.cooper/tracks.md` in `baseline` mode.

4. **`cooper-review`:**
   - Reads `.cooper/config.json`.
   - Identifies track via `git troop` / worktree path (and `.cooper/tracks.md` only in `full` mode).
   - **PR Preparation (`baseline` mode):**
     - **Required:** Distil `proposal.md` and `design.md` (intent, architecture, trade-offs) into `prbody.md` because the PR description is the durable copy of rationale after teardown.
     - Remind user/agent that track files remain on the branch through review fixes, and the **final pre-merge commit** syncs `origin/main`, applies `spec-deltas/` to `.cooper/specs/` (enforcing Living Files Stand Alone), and deletes `.cooper/active/<track_id>/`.
     - Note merge strategy guidance: squash-merge or merge-commit keep `main` clean (merge-commit also preserves Git Notes if pushed); avoid rebase-merge.
   - **PR Preparation (`full` mode):**
     - Apply `spec-deltas/` to `.cooper/specs/` and move `.cooper/active/<track_id>/` to `.cooper/archive/<track_id>/` in the PR's final commit (fixing post-merge branch-protection friction).

5. **`cooper-rfc`:**
   - Reads `.cooper/config.json`.
   - **`baseline` mode:**
     - Draft PR body *is* the RFC (containing problem statement, architecture, alternatives, track breakdown, and Reviewer Actions).
     - Branch proposes living spec (`.cooper/specs/`) and/or `.cooper/definition/` diffs directly rather than committing `rfc.md` to `main`.
     - On approval, skips `.cooper/tracks.md` registration; child tracks are tracked via GitHub Issues / PRs and `git troop`.
   - **`full` mode:** retains existing `rfc.md` + `spec-deltas/` + `.cooper/tracks.md` graduation flow.

6. **`cooper-status`:**
   - Reads `.cooper/config.json` and displays current repository mode (`baseline` or `full`).
   - In `baseline` mode: discovers active tracks from `git troop` and worktree `.cooper/active/` directories without requiring `.cooper/tracks.md`, and omits the `Completed Tracks in Archive` summary.

## 5. Documentation Updates
- Update `.cooper/definition/workflow.md`, `templates/workflow.md`, `.cooper/COOPER.md`, `AGENTS.template.md`, `README.md`, `docs/guide/workflow.md`, and `docs/rfc-draft-prs.md` to document `baseline` vs `full` modes and pre-merge spec-delta application.
- Ensure existing docs tests (`tests/docs-*.test.mjs`) and Go skill/installer tests (`go test ./...`) pass and gain coverage for the new behaviour.
