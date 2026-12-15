# Proposal: Mode-Aware Rationale Links

## Problem

The Living Files Stand Alone rule in `workflow.md` lets living files cite design rationale by file path and exact heading name, and gives one example: `.cooper/archive/<track_id>/design.md#<Heading Name>`.

That example only works in `full` mode. In `baseline` mode there is no `.cooper/archive/`, and track files are deleted from `main` in the final pre-merge commit, so the example can never resolve. Two independent reviews of baseline-mode barrel syncs flagged the dangling example. Neither could fix it locally, because `workflow.md` must stay in parity with the upstream template.

The same `full`-mode assumption appears in five of the six skills (`cooper-new-track`, `cooper-rfc`, `cooper-implement`, `cooper-review`, `cooper-setup`), each of which restates the rationale-link exception without saying how to form the link in a `baseline` repository.

## Proposal

Make the rationale-link exception mode-aware everywhere it is stated:

- **`full` mode:** Unchanged. Link the archived file on `main` by path and exact heading name.
- **`baseline` mode:** Link a commit permalink to the file at a commit that still carries it, plus the exact heading name. Never link into `.cooper/archive/`.

`cooper-setup` also gains a migration step: when switching an existing repository from `full` to `baseline`, rewrite existing archive rationale links in living files as commit permalinks before the archive leaves `main`.

## Scope

- `.cooper/definition/workflow.md` and `templates/workflow.md` (kept in parity).
- `skills/cooper-new-track`, `cooper-rfc`, `cooper-implement`, `cooper-review`, `cooper-setup` (and their installed copies under `.agents/skills/`, kept byte-identical by `TestSkills_InstalledCopyMatchesSource`).
- `cmd/skills_test.go`: new tests pinning the mode-aware wording in the skills and the two workflow files.
- `internal/validator`: regression tests proving `cooper validate` accepts commit permalinks. No validator code change is needed, because both link rules already skip URLs.
- `documentation` living spec: the rationale-link scenario becomes mode-aware.

## Out of Scope

- `cooper-status` and `.cooper/COOPER.md` restate no rationale-link rule; they only reference `.cooper/archive/` as the `full`-mode archive, which is already correctly qualified.
- How a `baseline` repository should cite an RFC whose only durable copy is a Pull Request body. That is a separate question about PR-number citations and is left for its own track.
