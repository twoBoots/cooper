# Proposal: Mandate Fresh-Context Subagent Execution for `cooper-review`

## Context & Problem
When `cooper-review` executes in the same agent conversation that implemented a track, author confirmation bias and anchored context cause the reviewer to overlook real defects. For example, during `twoBoots/scribe#1`, an in-session `cooper-review` reported zero blocking issues, whereas spawning a fresh-context subagent immediately identified 3 High-severity and 4 Medium-severity bugs (including a missing `workerUrl` option, Cache API writes blocking streaming progress and doubling peak RAM, and async `Worker`/`MediaStream` teardown races).

Tracked in GitHub issue `twoBoots/cooper#40`.

## Goal & User Benefit
Mandate that `cooper-review` delegates its audit phase to a dedicated, read-only fresh-context subagent whenever the host agent runtime supports subagents. This removes implementation-session anchoring bias, improves defect detection before PR creation, and establishes a clear ownership boundary between auditing (subagent) and remediation/finalisation (parent session).

## Scope
### In Scope
- Update `skills/cooper-review/SKILL.md` and its project-local mirror `.agents/skills/cooper-review/SKILL.md` to:
  1. Mandate fresh-context subagent delegation by default for the `cooper-review` audit (diff inspection, Spec Delta check, styleguide check, correctness/security check, Living Files Stand Alone check, Reuse Check, and test/coverage verification) whenever the host runtime supports subagents.
  2. Handle runtimes where read-only subagents lack shell access by allowing the parent session to collect `git diff` and test/coverage outputs and pass them into the fresh-context subagent.
  3. Define a graceful fallback to in-session execution only when the host runtime cannot spawn subagents, requiring an explicit execution-mode note in the Review Report.
  4. Enforce a clear ownership split: the subagent returns findings only (no file edits); the parent session presents Remediation Action choices via an interactive question tool (`ask_question`), applies approved fixes, runs tests, recommends an optional fresh-context re-review when Critical/High findings are fixed, and executes Pre-PR Finalisation.
- Update `.cooper/definition/workflow.md` and `templates/workflow.md` to document fresh-context subagent review as a Guiding Principle / Track Finalization requirement.
- Update `docs/guide/workflow.md` to reflect fresh-context subagent auditing in the `/cooper-review` lifecycle section.
- Add automated Node.js tests in `tests/` verifying all updated files and mirror parity.

### Out of Scope
- Changing other Cooper skills (`cooper-implement`, `cooper-new-track`, `cooper-rfc`, `cooper-setup`, `cooper-status`).
- Introducing runtime-specific tool names as hard requirements (instructions remain runtime-agnostic while giving concrete examples).
- Mandating automatic multi-round review loops (re-review after Critical/High fixes is recommended, not forced).
