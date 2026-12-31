# Spec Delta: Framework Documentation & Guidelines (`documentation`)

## Added Requirements

+### Requirement: Fresh-Context Subagent Execution for Code Review
+Cooper workflow documentation and the `cooper-review` skill SHALL mandate delegating track audits to a dedicated, read-only fresh-context subagent whenever the host agent runtime supports subagents, with a clearly disclosed in-session fallback and a strict ownership split between audit findings and remediation.
+
+#### Scenario: Default Fresh-Context Subagent Delegation
+- GIVEN a Cooper track undergoing `cooper-review`
+- AND the host agent runtime supports spawning subagents
+- WHEN the parent agent initiates the `Review Protocol`
+- THEN the parent agent MUST spawn a dedicated, read-only fresh-context subagent to execute the audit (diff inspection, Spec Delta Compliance, Styleguide Compliance, Correctness & Security, Living Files Stand Alone Compliance, Reuse Before Building Compliance, and Test Suite & Coverage verification)
+- AND the subagent prompt MUST provide objective track inputs without injecting implementation-session author rationalizations
+- AND the Review Report MUST record `Fresh-Context Subagent` as the execution mode.
+
+#### Scenario: Read-Only Subagent Without Shell Execution Access
+- GIVEN a host agent runtime whose read-only subagent cannot execute shell commands
+- WHEN the parent agent prepares to delegate the `cooper-review` audit
+- THEN the parent agent MUST collect the branch diff and test/coverage command output beforehand and pass them verbatim to the fresh-context subagent
+- AND the subagent MUST still perform the full audit in a read-only, fresh-context session.
+
+#### Scenario: Graceful In-Session Fallback
+- GIVEN a Cooper track undergoing `cooper-review`
+- AND the host agent runtime cannot spawn subagents
+- WHEN the agent executes the `Review Protocol`
+- THEN the agent MAY execute `cooper-review` in-session
+- AND the Review Report MUST explicitly state that the review ran as an in-session fallback because subagents were unavailable in the host runtime.
+
+#### Scenario: Ownership Split Between Subagent Audit and Parent Remediation
+- GIVEN a fresh-context subagent executing `cooper-review`
+- WHEN findings are produced
+- THEN the subagent MUST return structured findings only and MUST NOT modify workspace files or create commits
+- AND the parent session MUST present Remediation Action choices via an interactive question tool, apply approved fixes using native file tools, run tests, commit accepted fixes, recommend an optional fresh-context re-review when Critical or High findings were fixed, and execute `Pre-PR Finalisation & Pull Request Preparation`.
