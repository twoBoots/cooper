# Proposal: Reuse Before Building

## Problem Statement
Agents write new code by default. Nothing in Cooper's workflow template (`templates/workflow.md`), planning skill (`cooper-new-track`), or review skill (`cooper-review`) asks whether the existing codebase, a barrel's preferred library, or an already-declared dependency covers the need.

In real Cooper-scaffolded projects (see GitHub issue #36), this has resulted in hand-rolled composables and utilities (such as custom media-query hooks, outside-click handlers, and manual event listener cleanup across dozens of files) when a preferred library already solved the problem. Worse, when a library is present only as a transitive dependency in a lockfile, importing it directly introduces silent breakage risk whenever the parent dependency drops or updates it.

## Goals & User Benefit
- Establish **Reuse Before Building** as a first-class Guiding Principle in Cooper's workflow definition and starter template.
- Give barrels and projects an optional, explicit **Preferred Libraries** slot in `tech-stack.md` organized by concern so agents know which libraries to reach for first.
- Require track designs (`design.md`) to justify every new helper, composable, hook, component, or utility against a three-tier check — while keeping low-ceremony tracks simple via a one-line `Reuse check: none`.
- Enforce the check during `cooper-review` so the section stays meaningful rather than becoming boilerplate.

## Scope & Decisions
1. **Lookup Order:** Check in strict order and take the first match:
   1. **The codebase:** an existing module in the barrel or a shared workspace package that already does it, or does it with a small extension.
   2. **The barrel's preferred libraries:** the libraries its `tech-stack.md` names for the concern.
   3. **A declared dependency:** a package already in the project's manifest (`package.json`, `go.mod`, `Cargo.toml`, `pyproject.toml`, etc.) that implements it.
2. **Transitive Dependencies Excluded:** A transitive dependency does not count until it is declared in the project manifest. Declaring or adding a dependency is a tech-stack change and must be documented in `tech-stack.md` before implementation.
3. **Optional Preferred Libraries Slot:** `templates/tech-stack.md` (and `.cooper/definition/tech-stack.md`) gains an optional `Preferred Libraries` section grouped by concern. When empty, step 2 of the lookup order is skipped.
4. **Low-Ceremony Empty Case:** Tracks that add no new helpers write a single line in `design.md`: `Reuse check: none`.
5. **Review-Based Enforcement:** Enforced via the workflow rule and `cooper-review` diff audit only — no automated lint or validator rule, because judging whether a new helper duplicates an existing capability requires engineering judgement.
6. **Out of Scope:** Auditing existing repositories in `cooper-setup` brownfield mode for duplicates of preferred libraries is intentionally deferred and out of scope for this track.
