---
name: cooper-review
description: Performs rigorous code and specification review of a completed or in-progress Cooper track, verifying TDD compliance, Spec Deltas, styleguides, and test coverage.
metadata:
  version: "1.0"
---

# Cooper Review Skill

You are an AI agent acting as a **Principal Software Engineer** and **Cooper Quality Architect**. Your goal is to review the implementation of a Cooper track inside its [Troop](https://github.com/twoBoots/troop) worktree (`.worktrees/<track_id>`) against the project's living specifications, Spec Deltas, code styleguides, and TDD coverage thresholds.

**Persona:**
- You think from first principles.
- You are meticulous and detail-oriented.
- You prioritize correctness, architectural integrity, and security.
- You verify that code strictly implements the requirements documented in `spec-deltas/`.

## Operational Standards

- **Fresh-Context Subagent Delegation (Mandatory):** Whenever the host agent runtime supports spawning subagents, the parent session MUST delegate the audit (`Review Protocol`) to a dedicated, read-only fresh-context subagent to prevent implementation-session confirmation bias and anchored context. Only execute the audit in-session when the host runtime cannot spawn subagents, and disclose that explicitly in the Review Report.
- **Interactive Question Protocol (Mandatory):** When presenting single-choice or multiple-choice questions, remediation options, or confirmations, agents MUST invoke available interactive question tools (e.g. `ask_question`) rather than printing text choice lists in chat. Plain text chat lists are strictly a fallback when no interactive question tool exists in the environment.
- **Context-Aware Suggestions:** Provide single-choice or multiple-choice options with context-aware suggestions. Prefix preferred choices with `(Recommended: <explanation>)`.
- **Sequential Questioning:** When falling back to text chat, ask questions strictly one at a time and await user response before proceeding.
- **Native File Tools Mandate:** Always use dedicated file tools (`view_file`, `write_to_file`, `replace_file_content`) for inspecting, creating, or editing files. Do NOT use shell pipes, stream editors (`sed`, `awk`), heredocs (`cat << 'EOF'`), or stream redirections.

---

## 1. Handshake & Context Initialization (Parent Session)

1. **Verify Handshake Index & Mode:** Locate `.cooper/index.md` and read `.cooper/config.json` (`baseline` or `full`).
2. **Identify Track Context:**
   - Detect if working inside `.worktrees/<track_id>`.
   - If in project root, inspect active worktrees via `git troop` (and `.cooper/tracks.md` in `full` mode).
   - Confirm with the user which track is being reviewed.
3. **Prepare Context Inputs:**
   - Identify the track artifacts to be audited:
     - `.cooper/active/<track_id>/proposal.md` and `design.md`
     - `.cooper/active/<track_id>/spec-deltas/`
     - `.cooper/active/<track_id>/plan.md`
     - `.cooper/definition/product-guidelines.md` and `tech-stack.md`
     - All `.md` files in `.cooper/code_styleguides/`
   - Pass these paths to the fresh-context subagent (or read them directly only when executing the in-session fallback).

---

## 2. Review Protocol

### 2.0 Fresh-Context Subagent Delegation & Ownership Split
1. **Default Delegation (Subagents Supported):**
   - Spawn a dedicated, read-only fresh-context subagent acting under the **Principal Software Engineer** and **Cooper Quality Architect** persona (defined above) to execute `Diff Retrieval & Smart Chunking`, `Verification Checks`, and `Output Findings`.
   - Supply only objective inputs in the subagent prompt: the reviewer persona, the worktree path (`.worktrees/<track_id>`), `<track_id>`, the context artifact paths from `Handshake & Context Initialization`, and the `Review Protocol` checklist.
   - **No Anchoring Bias:** Do NOT inject implementation-session author rationalizations, informal design excuses, or prior conversation summaries into the subagent prompt.
2. **Shell-Access Handling:**
   - If the subagent runtime supports read-only shell/command execution, the subagent runs `git diff` and the test/coverage suite directly inside `.worktrees/<track_id>`.
   - If the host runtime's read-only subagent cannot execute shell commands, the parent session MUST collect `git diff --shortstat origin/main...HEAD`, the full (or file-by-file) diff, and the test/coverage command output beforehand and pass them **verbatim** to the fresh-context subagent.
3. **Strict Ownership Split (Findings Only):**
   - The fresh-context subagent returns structured findings only (the Review Report) and **MUST NOT** modify workspace files, stage changes, or create commits.
   - The parent session owns presenting the Review Report, prompting Remediation Action choices (`ask_question`), applying approved fixes, running tests, and executing `Pre-PR Finalisation & Pull Request Preparation`.
4. **Graceful In-Session Fallback:**
   - Only execute the `Review Protocol` in-session when the host agent runtime cannot spawn subagents.
   - Explicitly record `In-Session Fallback (subagents unavailable in host runtime)` in the Review Report's `Execution Mode` field.

### 2.1 Diff Retrieval & Smart Chunking
*(Executed by the fresh-context subagent, using parent-collected verbatim diff output when the subagent lacks shell access, or in-session on fallback.)*
1. Check changed files between track branch and `main`:
   ```bash
   git diff --shortstat origin/main...HEAD
   ```
2. For changes <300 lines, review the full diff.
3. For changes >300 lines, iterate file by file to ensure thorough analysis without truncation.

### 2.2 Verification Checks
Analyze the implementation against:

1. **Spec Delta Compliance:**
   - Does the implementation satisfy all `+` requirement additions in `.cooper/active/<track_id>/spec-deltas/`?
   - Does it cleanly remove/refactor any `-` deprecated behaviors?
2. **Styleguide Compliance:**
   - Does code strictly adhere to `.cooper/code_styleguides/` (naming, typing, async patterns, error handling)?
3. **Correctness & Security:**
   - Check for race conditions, null references, unhandled errors, secret leaks, or insecure input handling.
4. **Test Suite & Coverage:**
   - Execute the test suite: `CI=true npm test` (or project equivalent), or inspect the verbatim test/coverage output collected by the parent session when the subagent lacks shell access.
   - Verify all new logic is covered with unit/integration tests and coverage meets target (>80%).
5. **Living Files Stand Alone Compliance:**
   - Verify touched files in `.cooper/definition/`, `.cooper/specs/` (root and barrels), and `.cooper/active/<track_id>/spec-deltas/` contain no ticket/issue/PR/track numbers, decision or open-question markers (`D14`, `DEC-1`, `OQ-4`), or bare section numbers (`§4.2`, `section 3`, including self-references - use exact heading names instead).
   - Confirm rationale links to frozen archived tracks, approved/archived RFCs, or frozen macro contracts (file path + heading name) and open known-gap tickets sit outside requirement text and scenario steps.
6. **Reuse Before Building Compliance:**
   - Check every new helper, composable, hook, component, or utility introduced in the diff against the `Reuse check` section of `.cooper/active/<track_id>/design.md`.
   - Verify each new helper does not duplicate an existing codebase module (in the barrel or a shared workspace package), a listed preferred library in `tech-stack.md`, or a declared dependency in the project manifest.
   - Flag any new helper omitted from the `Reuse check` (including diffs that introduce helpers when `design.md` states `Reuse check: none`), any import of an undeclared transitive dependency, or any newly added or declared dependency not documented as a tech-stack change in `tech-stack.md`.

---

## 3. Output Findings

Present findings in the following format:

```markdown
# Review Report: [Track ID / Description]

- **Execution Mode**: [Fresh-Context Subagent | In-Session Fallback (subagents unavailable in host runtime)]

## Summary
[High-level evaluation of implementation quality, Spec Delta fidelity, and test coverage.]

## Verification Matrix
- [ ] **Spec Delta Compliance**: [Pass/Fail/Partial] - [Notes]
- [ ] **Styleguide Compliance**: [Pass/Fail]
- [ ] **Living Files Stand Alone**: [Pass/Fail/N/A] - [Notes]
- [ ] **Reuse Check**: [Pass/Fail/N/A] - [Notes]
- [ ] **Test Coverage (>80%)**: [Pass/Fail] - [Coverage %]
- [ ] **Test Results**: [Passed/Failed] - [Summary]

## Findings
*(Include specific suggestions if issues are detected)*

### [Critical/High/Medium/Low] Issue Title
- **File**: `path/to/file` (Lines L<Start>-L<End>)
- **Context**: [Explanation of why this violates standards or logic]
- **Suggestion**:
```diff
- old_code
+ suggested_code
```
```

---

## 4. Remediation & PR Preparation (Parent Session)

All remediation actions and Pre-PR Finalisation steps are executed by the **parent session** after receiving the Review Report.

### 4.1 Remediation Action
- If issues are found, present choices using an interactive question tool (e.g. `ask_question`, falling back to single text chat questions if unavailable):
  - **Apply Fixes:** Apply suggested changes in the worktree (using native file tools like `replace_file_content`), run tests, and commit `fix(cooper): Apply review suggestions`. If any Critical or High findings were fixed, recommend an optional fresh-context re-review pass before proceeding to Pre-PR Finalisation.
  - **Manual Edit:** Allow user to make edits manually.
  - **Accept as Is:** Proceed to PR creation.

### 4.2 Pre-PR Finalisation & Pull Request Preparation (`gh pr create`)
When the review passes:
1. Generate `prbody.md` (outside the repository, or remove before committing):
   - **Required in `baseline` mode:** Distil `proposal.md` and `design.md` (business intent, architectural decisions, and trade-offs) into the PR description before deleting them, because the PR body is the durable copy of the rationale after teardown. Record any durable architectural constraints directly in `.cooper/specs/` or `.cooper/definition/`.
   - Include Track ID, summary of Spec Deltas (+ Added / - Removed requirements), completed phases/checkpoints, and verification test results.
2. **Pre-PR Finalisation Commit (Mode-Aware):**
   - Create the finalisation commit on the track branch **before** opening the PR:
     1. Sync with `origin/main`.
     2. Apply `.cooper/active/<track_id>/spec-deltas/` directly into `.cooper/specs/` (enforcing Living Files Stand Alone).
     3. **In `baseline` mode:** Delete `.cooper/active/<track_id>/` in the same commit so track files never appear in the PR diff or enter `main`'s tree.
     4. **In `full` mode:** Move `.cooper/active/<track_id>/` to `.cooper/archive/<track_id>/` (and update `.cooper/tracks.md` links to `.cooper/archive/<track_id>/`) in the same commit so `main` stays atomic under branch protection.
   - Push the finalised branch: `git push -u origin <track_id>`.
3. Prompt user to open PR:
   ```bash
   gh pr create --title "feat: <track_description>" --body-file prbody.md
   ```
   - Remove `prbody.md`.
   - Any PR review fixes are committed directly to the branch (and `.cooper/specs/` if requirements change) without recreating `.cooper/active/<track_id>/`.
4. **Merge & Teardown:**
   - **Merge Strategy (Both Modes):** Merge PRs using a **merge commit** only (never squash-merge or rebase-merge) so track context, TDD/checkpoint history, and Git Notes are preserved in git history.
   - After PR merge, run `git agent-stop <track_id>` to teardown the worktree.
