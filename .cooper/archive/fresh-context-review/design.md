# Design: Fresh-Context Subagent Execution for `cooper-review`

## Architecture Overview
This track updates Cooper's review protocol across the skill definitions, workflow specifications, documentation guide, and automated test suite so that `cooper-review` operates with a clean two-role split:

1. **Audit Role (Fresh-Context Subagent — Read-Only):**
   - Spawned by the parent agent with a fresh conversation context (no implementation history or author rationale beyond the track's committed files and artifacts).
   - Strictly read-only: MUST NOT edit files, stage changes, or commit.
   - Executes all verification checks from the `Review Protocol` section:
     - Diff inspection (smart chunking for >300 lines)
     - Spec Delta Compliance
     - Styleguide Compliance
     - Correctness & Security
     - Test Suite & Coverage (>80%)
     - Living Files Stand Alone Compliance
     - Reuse Before Building Compliance
   - **Shell Access Handling:** When the subagent runtime supports shell/command execution (without file edits), the subagent runs `git diff` and the test suite directly. When the host's read-only subagent cannot run shell commands, the parent session collects the diff (`git diff --shortstat origin/main...HEAD` and full/chunked diff) and test/coverage command output beforehand and passes them verbatim in the subagent prompt (alongside track artifact paths and worktree path).
   - Returns only the structured Review Report (Summary, Verification Matrix, Findings with suggested diffs).

2. **Orchestration, Remediation & Finalisation Role (Parent Session):**
   - Performs Handshake & Context Identification (locates `.cooper/index.md`, reads `.cooper/config.json`, confirms `<track_id>` and worktree path).
   - Checks whether the host runtime supports spawning subagents:
     - **Supported (Default):** Spawns the fresh-context read-only subagent with only objective inputs (worktree path, track ID, artifact paths, and—if the subagent lacks shell access—pre-collected diff and test output). Does NOT inject author rationalizations or bias into the subagent prompt.
     - **Unsupported (Fallback):** Executes the audit in-session and MUST explicitly record `Execution Mode: In-Session Fallback (subagents unavailable in host runtime)` in the Review Report.
   - Presents the Review Report to the user.
   - If findings exist, presents Remediation Action choices via interactive question tool (`ask_question`): Apply Fixes, Manual Edit, or Accept as Is.
   - When applying fixes: edits files in the worktree via native file tools, runs the test suite, commits `fix(cooper): Apply review suggestions`, and recommends an optional fresh-context re-review pass if any Critical or High findings were fixed.
   - Executes Pre-PR Finalisation and Pull Request preparation (`prbody.md`, spec-delta integration, mode-aware archive/delete, push, `gh pr create`, teardown).

## File Changes
1. **`skills/cooper-review/SKILL.md` & `.agents/skills/cooper-review/SKILL.md`** (kept byte-identical):
   - Add **Fresh-Context Subagent Delegation (Mandatory)** to `Operational Standards`.
   - Update `Review Protocol` to define the fresh-context subagent delegation procedure, read-only constraint, shell-access fallback (parent pre-collection of diff + test output), and in-session fallback condition.
   - Update `Output Findings` Review Report template to include an `Execution Mode` metadata line (`Fresh-Context Subagent` or `In-Session Fallback (subagents unavailable)`).
   - Update `Remediation & PR Preparation` to make the parent-session ownership explicit and add the optional fresh-context re-review recommendation when Critical/High findings are fixed.
2. **`.cooper/definition/workflow.md` & `templates/workflow.md`**:
   - Add a Guiding Principle for **Fresh-Context Code Review** (mandating read-only fresh-context subagent delegation for `cooper-review` when supported, explicit in-session fallback disclosure, and findings-only vs. parent-remediation ownership split).
   - Reference fresh-context review in the `Track Finalization (PR & Teardown)` intro line.
3. **`docs/guide/workflow.md`**:
   - Update the `## 4. Quality Review - /cooper-review` section to note that `/cooper-review` delegates auditing to a fresh-context read-only subagent by default (with in-session fallback when unavailable) while the parent session handles remediation and pre-PR finalisation.
4. **`tests/fresh-context-review.test.mjs`**:
   - Automated Node.js test suite (`node:test`) asserting:
     - `skills/cooper-review/SKILL.md` and `.agents/skills/cooper-review/SKILL.md` are identical and contain the fresh-context subagent mandate, read-only ownership split, shell-access parent pre-collection guidance, in-session fallback disclosure in the Review Report, and optional re-review recommendation for Critical/High fixes.
     - `.cooper/definition/workflow.md` and `templates/workflow.md` both document Fresh-Context Code Review and satisfy Living Files Stand Alone rules (no ticket/issue numbers, decision markers, or bare section numbers).
     - `docs/guide/workflow.md` documents fresh-context subagent execution for `/cooper-review`.

## Reuse Check
Reuse check: none
