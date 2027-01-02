# Capability Specification: Framework Documentation & Guidelines

## Purpose & Scope
Defines the standards and guidelines for project-level documentation, framework reference manuals, agent prompts, and templates within the Cooper ecosystem.

## Requirements

### Requirement: External Dependency Attribution & Repository Linking
All framework documentation, manuals, skill instructions, and templates referencing foundational external tools SHALL link directly to their upstream source repositories on primary introduction.

#### Scenario: Primary Mention of Troop in Markdown Documents
- GIVEN a Cooper markdown documentation file (`README.md`, `AGENTS.md`, `docs/*.md`, `.cooper/*.md`, `skills/*/*.md`, or `templates/*.md`)
- WHEN the document mentions the Troop worktree isolation tool
- THEN the first prominent mention of Troop MUST be formatted as a markdown link pointing to `https://github.com/twoBoots/troop` (e.g. `[Troop](https://github.com/twoBoots/troop)`).

#### Scenario: Tool Summary Tables & Capability Listings
- GIVEN a table, overview matrix, or capability list referencing Cooper foundation components
- WHEN Troop is listed as a tool or pillar
- THEN the entry MUST include a direct markdown link to `https://github.com/twoBoots/troop`.

### Requirement: Interactive Question & File Tool Protocols
When interacting with users or performing file operations during skill execution, agents MUST prioritize runtime interactive tools and native file tools over plain text or shell stream redirections.

#### Scenario: Interactive Question Tool Invocations
- GIVEN an agent executing a Cooper skill or workflow step requiring user input, selection, or confirmation
- AND the agent runtime provides an interactive question tool (such as `ask_question`)
- WHEN the agent presents single-choice or multiple-choice options
- THEN the agent MUST invoke the interactive question tool
- AND the agent MUST NOT output plain text numbered/bulleted option lists in chat.

#### Scenario: Fallback to Text Chat for Questions
- GIVEN an agent executing a Cooper skill or workflow step
- AND no interactive question tool is provided in the agent runtime environment
- WHEN the agent needs to ask questions or present choices
- THEN the agent SHALL format the question clearly in text chat, asking questions strictly one at a time.

#### Scenario: Native File Tools Enforcement
- GIVEN an agent runtime providing native file tools (`view_file`, `write_to_file`, `replace_file_content`)
- WHEN the agent needs to view, create, or edit files in the workspace
- THEN the agent MUST use native file tools
- AND the agent MUST NOT use shell commands with stream editors (`sed`, `awk`), heredocs, pipes, or stream redirections (`cat << 'EOF'`, `echo >`, `cat >`) to create or edit files.

### Requirement: Living Files Stand Alone
Files in `.cooper/definition/` and `.cooper/specs/` (at the repo root and in every barrel) SHALL stand alone. They MUST NOT contain ticket, issue, PR, or track numbers; decision or open-question markers (numbered `D`, `DEC`, or `OQ` identifiers); or bare section numbers (section-symbol numbers or positional section references, including self-references), except under the two non-requirement exceptions below.

#### Scenario: Living files reject ticket, decision-marker, and bare section-number references
- GIVEN a file in `.cooper/definition/` or `.cooper/specs/` at the repo root or in a barrel
- WHEN requirement text, GIVEN/WHEN/THEN scenario steps, or living prose is authored
- THEN it MUST NOT include ticket, issue, PR, or track numbers
- AND it MUST NOT include decision or open-question markers (numbered `D`, `DEC`, or `OQ` identifiers)
- AND it MUST NOT use bare section numbers (including self-references), using exact heading names instead
- AND `.cooper/active/` and `.cooper/archive/` remain exempt.

#### Scenario: Rationale links outside requirement text cite frozen artifacts by file path and heading name
- GIVEN prose outside requirement text and `GIVEN`/`WHEN`/`THEN` scenario steps in `.cooper/definition/` or `.cooper/specs/`
- WHEN referencing design rationale in an archived track, an approved or archived RFC, or a frozen macro contract
- THEN the note MAY link that artifact by repository file path and exact heading name
- AND it MUST NOT use bare section numbers, ticket numbers, or decision markers.

#### Scenario: Open known-gap entries outside requirement text cite tracking tickets until resolved
- GIVEN prose outside requirement text in `.cooper/definition/` or `.cooper/specs/` documenting an open known gap
- WHEN the tracking ticket has not shipped
- THEN the entry MAY cite that tracking ticket
- AND once the ticket ships, the entry MUST be removed.

#### Scenario: Spec delta finalization strips planning provenance before merging into living specs
- GIVEN a completed track merging `.cooper/active/<track_id>/spec-deltas/` into `.cooper/specs/<capability>/spec.md`
- WHEN integrating requirement changes during Track Finalization
- THEN ticket numbers, decision or open-question markers, and bare section numbers MUST be stripped or replaced with exact heading names before commit.

#### Scenario: Brownfield audit flags forbidden references in existing living files
- GIVEN a repository audited by `cooper-setup` in brownfield mode
- WHEN scanning `.cooper/definition/` and `.cooper/specs/` at the root and in every barrel
- THEN `cooper-setup` MUST flag ticket numbers, decision or open-question markers, and bare section numbers for cleanup.

### Requirement: Mode-Aware Track Finalisation and Rationale Preservation
Cooper workflow documentation and agent skills SHALL define pre-PR track finalisation—applying spec deltas into living specs and cleaning up or archiving the active track directory before running `gh pr create`—for both `baseline` and `full` modes, and SHALL require rationale distillation into the Pull Request description before deletion in `baseline` mode.

#### Scenario: Baseline Mode Track Finalisation
- GIVEN a track whose phases are complete and local `cooper-review` has passed in a `baseline` mode repository
- WHEN executing pre-PR finalisation before running `gh pr create`
- THEN `cooper-review` MUST distil `proposal.md` and `design.md` into the Pull Request description (drafted outside the repository or removed before committing) before deleting the track directory
- AND the pre-PR finalisation commit MUST sync `origin/main`, apply `spec-deltas/` into `.cooper/specs/` (enforcing Living Files Stand Alone), and delete `.cooper/active/<track_id>/` before pushing the branch and opening the Pull Request so track files never appear in PR diffs or enter `main`'s tree
- AND any subsequent PR review fixes MUST be committed directly to the branch (and `.cooper/specs/` if requirements change) without recreating `.cooper/active/<track_id>/`.

#### Scenario: Full Mode Track Finalisation
- GIVEN a track whose phases are complete and local `cooper-review` has passed in a `full` mode repository
- WHEN executing pre-PR finalisation before running `gh pr create`
- THEN the pre-PR finalisation commit MUST sync `origin/main`, apply `spec-deltas/` into `.cooper/specs/` (enforcing Living Files Stand Alone), and move `.cooper/active/<track_id>/` to `.cooper/archive/<track_id>/` before pushing the branch and opening the Pull Request so `main` stays atomic under branch protection
- AND any subsequent PR review fixes MUST be committed directly to the branch (and `.cooper/specs/` if requirements change) without recreating `.cooper/active/<track_id>/`.

#### Scenario: Baseline Mode Status Discovery Without Tracks Registry
- GIVEN a repository configured in `baseline` mode
- WHEN running `cooper-status`, `cooper-implement`, or `cooper-review`
- THEN active tracks MUST be discovered via `git troop` and worktree `.cooper/active/` directories without requiring `.cooper/tracks.md`.

### Requirement: Framework-Only Documentation & CI Validation
Cooper documentation and Continuous Integration workflows SHALL describe and validate Cooper as a pure markdown and agent-skill framework without referencing a Go CLI binary or binary release pipeline.

#### Scenario: Public Documentation Omits CLI Usage and Binary Releases
- GIVEN `README.md`, `docs/index.md`, and `docs/guide/getting-started.md`
- WHEN a user reads installation and usage instructions
- THEN the documentation MUST present Cooper as a pure markdown and agent-skill framework
- AND MUST NOT include `cooper validate`, `cooper update`, Go CLI build prerequisites, or a binary release badge.

#### Scenario: Continuous Integration Validates Tests and Documentation Build
- GIVEN a push or pull request targeting the `main` branch
- WHEN GitHub Actions CI (`.github/workflows/ci.yml`) executes
- THEN it MUST run the Node.js test suite (`npm test`) and verify the VitePress documentation build (`npm run docs:build`)
- AND MUST NOT depend on a Go toolchain or `cooper` CLI binary.

### Requirement: Fresh-Context Subagent Execution for Code Review
Cooper workflow documentation and the `cooper-review` skill SHALL mandate delegating track audits to a dedicated, read-only fresh-context subagent whenever the host agent runtime supports subagents, with a clearly disclosed in-session fallback and a strict ownership split between audit findings and remediation.

#### Scenario: Default Fresh-Context Subagent Delegation
- GIVEN a Cooper track undergoing `cooper-review`
- AND the host agent runtime supports spawning subagents
- WHEN the parent agent initiates the `Review Protocol`
- THEN the parent agent MUST spawn a dedicated, read-only fresh-context subagent to execute the audit (diff inspection, Spec Delta Compliance, Styleguide Compliance, Correctness & Security, Living Files Stand Alone Compliance, Reuse Before Building Compliance, and Test Suite & Coverage verification)
- AND the subagent prompt MUST provide objective track inputs without injecting implementation-session author rationalizations
- AND the Review Report MUST record `Fresh-Context Subagent` as the execution mode.

#### Scenario: Read-Only Subagent Without Shell Execution Access
- GIVEN a host agent runtime whose read-only subagent cannot execute shell commands
- WHEN the parent agent prepares to delegate the `cooper-review` audit
- THEN the parent agent MUST collect the branch diff and test/coverage command output beforehand and pass them verbatim to the fresh-context subagent
- AND the subagent MUST still perform the full audit in a read-only, fresh-context session.

#### Scenario: Graceful In-Session Fallback
- GIVEN a Cooper track undergoing `cooper-review`
- AND the host agent runtime cannot spawn subagents
- WHEN the agent executes the `Review Protocol`
- THEN the agent MAY execute `cooper-review` in-session
- AND the Review Report MUST explicitly state that the review ran as an in-session fallback because subagents were unavailable in the host runtime.

#### Scenario: Ownership Split Between Subagent Audit and Parent Remediation
- GIVEN a fresh-context subagent executing `cooper-review`
- WHEN findings are produced
- THEN the subagent MUST return structured findings only and MUST NOT modify workspace files or create commits
- AND the parent session MUST present Remediation Action choices via an interactive question tool, apply approved fixes using native file tools, run tests, commit accepted fixes, recommend an optional fresh-context re-review when Critical or High findings were fixed, and execute `Pre-PR Finalisation & Pull Request Preparation`.

### Requirement: Mandatory Merge Commits for Pull Requests
Cooper workflow definitions, templates, reference documentation, and the `cooper-review` skill SHALL mandate merging Pull Requests using a merge commit (and prohibit squash-merge and rebase-merge) across both `baseline` and `full` repository modes so track context, TDD/checkpoint history, and Git Notes are preserved in git history.

#### Scenario: Workflow Definitions and Templates Mandate Merge Commits
- GIVEN `.cooper/definition/workflow.md` and `templates/workflow.md`
- WHEN defining Guiding Principles and Track Finalization merge strategy
- THEN both files MUST mandate merge commits for Pull Requests in both `baseline` and `full` modes
- AND MUST explicitly prohibit squash-merge and rebase-merge, explaining that squash-merge loses track artifacts and commit history while rebase-merge rewrites commit SHAs and detaches Git Notes.

#### Scenario: Review Skill Enforces Merge Commit Strategy
- GIVEN `skills/cooper-review/SKILL.md` and `.agents/skills/cooper-review/SKILL.md`
- WHEN documenting Pre-PR Finalisation and Pull Request Preparation
- THEN both files MUST mandate merging Pull Requests with a merge commit (and prohibit squash-merge and rebase-merge)
- AND MUST NOT recommend squash-merge as an acceptable merge strategy.

#### Scenario: Public and Reference Documentation Reflect Merge Commit Rule
- GIVEN `.cooper/COOPER.md`, `docs/guide/workflow.md`, and `README.md`
- WHEN describing Pull Request merge and worktree teardown
- THEN they MUST state that Pull Requests are merged via merge commit (not squash-merge or rebase-merge) to preserve track history and context.
