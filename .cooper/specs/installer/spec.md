# Capability Specification: Installer & Repo Structure

## Purpose & Scope
Defines the installation, scaffolding, and repository directory structure requirements for the Cooper Hybrid Framework.

## Requirements

### Requirement: Troop Reference Relocation
The installer SHALL place all [Troop](https://github.com/twoBoots/troop) reference material within the `.cooper/` directory to keep the root directory uncluttered.

#### Scenario: Relocate TROOP.md on Setup
- GIVEN Cooper installer executes in a project
- WHEN the Troop foundation setup completes
- THEN `TROOP.md` MUST be placed or moved into `.cooper/TROOP.md` instead of remaining at the root level.

### Requirement: Workflow Specification Fetching
The installer SHALL scaffold the Cooper workflow specification into `.cooper/definition/workflow.md`.

#### Scenario: Resolve Cooper Definition Workflow
- GIVEN Cooper installer fetches workflow specification
- WHEN resolving Cooper repository assets
- THEN `.cooper/definition/workflow.md` MUST be fetched and placed into `.cooper/definition/workflow.md`.

### Requirement: Scaffold Go Runtime Baseline
The installer and scaffolding templates SHALL provide Go 1.27+ as the default Go runtime baseline in scaffolded tech stack definitions.

#### Scenario: Scaffolding Default Tech Stack Template
- GIVEN a user scaffolding a new Cooper project
- WHEN `.cooper/definition/tech-stack.md` is populated from scaffold templates
- THEN the Go runtime engine entry MUST specify `Go 1.27+`.

### Requirement: Configurable Repository Mode Scaffolding
The Cooper installer (`install.sh`) and `cooper-setup` skill SHALL support `baseline` (default) and `full` repository modes recorded in `.cooper/config.json`.

#### Scenario: Default Baseline Mode Installation
- GIVEN a user running `install.sh` without a `--mode` flag (or with `--mode baseline`)
- WHEN scaffolding completes
- THEN `.cooper/config.json` MUST be written with `{"mode": "baseline"}`
- AND `.cooper/tracks.md` and `.cooper/archive/` MUST NOT be created
- AND `.cooper/index.md` MUST omit links to `tracks.md` and `archive/`.

#### Scenario: Full Mode Opt-In Installation
- GIVEN a user running `install.sh --mode full`
- WHEN scaffolding completes
- THEN `.cooper/config.json` MUST be written with `{"mode": "full"}`
- AND `.cooper/tracks.md` and `.cooper/archive/` MUST be created
- AND `.cooper/index.md` MUST include links to `tracks.md`, `active/`, and `archive/`.

#### Scenario: Reject Invalid Installer Mode Flag
- GIVEN a user running `install.sh --mode invalid`
- WHEN arguments are parsed
- THEN the installer MUST exit with a non-zero status code and print supported mode options (`baseline`, `full`).

#### Scenario: Interactive Mode Configuration in cooper-setup
- GIVEN a user running `cooper-setup`
- WHEN configuring repository structure
- THEN `cooper-setup` MUST prompt the user to select `baseline` (recommended default) or `full` via an interactive question tool and persist the choice in `.cooper/config.json`.

#### Scenario: Brownfield Full-to-Baseline Migration
- GIVEN an existing repository configured in `full` mode with `.cooper/tracks.md` and `.cooper/archive/`
- WHEN migrating the repository to `baseline` mode
- THEN `.cooper/config.json` MUST be updated to `{"mode": "baseline"}`
- AND `.cooper/index.md` MUST omit links to `tracks.md`, `active/`, and `archive/`
- AND `.cooper/tracks.md`, `.cooper/archive/`, and any stale historical track directories in `.cooper/active/` MUST be removed from `main` after reconciling any unapplied spec deltas into `.cooper/specs/`.

### Requirement: Pure Framework Installation Without CLI Binary
The Cooper installer (`install.sh`) SHALL scaffold only the markdown framework, agent skills, rules, Claude compatibility bridge, and [Troop](https://github.com/twoBoots/troop) worktree foundation, without compiling, downloading, or installing any Cooper CLI binary.

#### Scenario: Installer Completes Without Binary Resolution
- GIVEN a user running `install.sh` in a Git repository
- WHEN scaffolding executes from start to finish
- THEN `install.sh` MUST NOT attempt to compile Go source or download release binaries from GitHub Releases
- AND `install.sh` MUST NOT write any `cooper` executable into `/usr/local/bin` or `$HOME/.local/bin`.

### Requirement: Claude Compatibility Bridge Scaffolding
`install.sh` and the `cooper-setup` workflow SHALL scaffold a `.claude/skills` symbolic link pointing to `../.agents/skills` and ensure `CLAUDE.md` bridges to `@AGENTS.md`.

#### Scenario: Greenfield Scaffolding of Claude Bridge
- GIVEN a target repository without `.claude/skills` or `CLAUDE.md`
- WHEN the installer or setup workflow scaffolds agent configuration
- THEN directory `.claude` MUST be created
- AND `.claude/skills` MUST be a symbolic link pointing to `../.agents/skills`
- AND `CLAUDE.md` MUST exist and contain `@AGENTS.md`.

#### Scenario: Preserving Existing Claude Skills Target
- GIVEN a target repository where `.claude/skills` already exists as a symlink, directory, or file
- WHEN the installer runs
- THEN the existing `.claude/skills` MUST remain untouched.

#### Scenario: Appending Bridge to Existing CLAUDE.md
- GIVEN a target repository where `CLAUDE.md` exists and does not contain `@AGENTS.md`
- WHEN the installer runs
- THEN `@AGENTS.md` MUST be appended to `CLAUDE.md`.

#### Scenario: Idempotent Existing CLAUDE.md Bridge
- GIVEN a target repository where `CLAUDE.md` already contains `@AGENTS.md`
- WHEN the installer runs
- THEN `CLAUDE.md` MUST NOT be modified and MUST NOT contain duplicate `@AGENTS.md` entries.

