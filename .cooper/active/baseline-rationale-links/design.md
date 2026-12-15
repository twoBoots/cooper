# Design: Mode-Aware Rationale Links

## Canonical Wording

The Rationale Links exception in both `workflow.md` files becomes a two-branch rule:

- **`full` mode:** link the archived file on `main` (example `.cooper/archive/<track_id>/design.md#<Heading Name>`).
- **`baseline` mode:** link a commit permalink to the file at a commit that still carries it, plus the exact heading name (example on GitHub: `https://github.com/<org>/<repo>/blob/<commit_sha>/.cooper/active/<track_id>/design.md#<Heading Name>`).

The `#<Heading Name>` suffix keeps the existing convention of naming the exact heading, so both modes cite rationale the same way apart from the location prefix.

## Choosing the Commit

A commit permalink only resolves while the commit is reachable on the remote and the file exists at that commit.

- **A track's own files** (`proposal.md`, `design.md`) never reach `main` in `baseline` mode, so `origin/main` never carries them, including the commit the track branched from. The link must use a pushed commit on the track branch from before the final pre-merge commit deletes `.cooper/active/<track_id>/`. In practice that is the track's last pushed commit before finalisation, which is also when Spec Deltas are applied and the link is written.
- **A file that has since left `main`** (for example a macro contract a track removes) can use any `origin/main` commit that still carried it, such as the commit the track branched from.
- **Reachability after merge:** a merge-commit keeps the track commits in `main`'s history. After a squash-merge, GitHub still serves them through the Pull Request. The workflow already says to avoid rebase-merge; nothing further is required.

## Skill Wording

Each skill keeps its existing sentence and adds one shared clause, so the five skills stay in parity with each other and with `workflow.md`:

> in `baseline` mode, a commit permalink to the file + exact heading name, never a `.cooper/archive/` path

Per skill:

- **`cooper-new-track`** (Draft Track Artifacts, Spec Deltas bullet): shared clause added to the allowed-links parenthetical.
- **`cooper-rfc`** (Spec Deltas section, Living Files Stand Alone bullet): shared clause added to the frozen-artifacts sentence.
- **`cooper-implement`** (Track Completion, spec delta merge bullet): shared clause plus a reminder to pin the permalink to a pushed commit before the final pre-merge commit deletes the track files.
- **`cooper-review`** (Living Files Stand Alone Compliance check): shared clause, plus an explicit `baseline` check that each rationale link is a commit permalink to a pushed commit that still carries the file.
- **`cooper-setup`** (Brownfield audit and mode switching): shared clause in the audit exceptions, a `baseline` audit flag for archive links, and a `full` to `baseline` migration step that rewrites archive links as commit permalinks before the archive leaves `main`.

## Validator

`cooper validate` already accepts commit permalinks:

- `link/target-exists` (`internal/validator/link_auditor.go`) skips `http://` and `https://` targets.
- `link/code-path-exists` (`internal/validator/code_path_auditor.go`) skips any inline-code span containing `://` and only audits operative documents (skills, `AGENTS.md`, `.cooper/index.md`, `.cooper/COOPER.md`), not specs.

No rule rejects permalinks, so no code change is made. Regression tests pin the behaviour so a future rule cannot start rejecting them silently. A relative `.cooper/archive/` markdown link in a `baseline` repository is already reported by `link/target-exists`, which is the correct outcome.

## Tests

- `cmd/skills_test.go`
  - `TestSkills_RationaleLinksAreModeAware`: the five skills that restate the exception each contain `commit permalink` and ``never a `.cooper/archive/` path``.
  - `TestWorkflow_RationaleLinksAreModeAwareAndInParity`: `.cooper/definition/workflow.md` and `templates/workflow.md` carry an identical Rationale Links block that names both the `full` archive path and the `baseline` commit permalink.
- `internal/validator/link_auditor_test.go`: a commit permalink rationale link raises no errors; a relative archive link in a tree without `.cooper/archive/` is reported.
- `internal/validator/code_path_auditor_test.go`: a backticked commit permalink in a skill raises no errors.
