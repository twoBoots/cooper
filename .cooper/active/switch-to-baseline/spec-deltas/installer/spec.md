# Spec Delta: Installer & Repo Structure

Target Living Spec: `.cooper/specs/installer/spec.md`

## Requirement: Configurable Repository Mode Scaffolding

+#### Scenario: Brownfield Full-to-Baseline Migration
+- GIVEN an existing repository configured in `full` mode with `.cooper/tracks.md` and `.cooper/archive/`
+- WHEN migrating the repository to `baseline` mode
+- THEN `.cooper/config.json` MUST be updated to `{"mode": "baseline"}`
+- AND `.cooper/index.md` MUST omit links to `tracks.md`, `active/`, and `archive/`
+- AND `.cooper/tracks.md`, `.cooper/archive/`, and any stale historical track directories in `.cooper/active/` MUST be removed from `main` after reconciling any unapplied spec deltas into `.cooper/specs/`.
