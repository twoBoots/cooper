# Spec Delta: Framework Documentation & Guidelines

Target Living Spec: `.cooper/specs/documentation/spec.md`

## Requirements

+### Requirement: Mandatory Merge Commits for Pull Requests
+Cooper workflow definitions, templates, reference documentation, and the `cooper-review` skill SHALL mandate merging Pull Requests using a merge commit (and prohibit squash-merge and rebase-merge) across both `baseline` and `full` repository modes so track context, TDD/checkpoint history, and Git Notes are preserved in git history.
+
+#### Scenario: Workflow Definitions and Templates Mandate Merge Commits
+- GIVEN `.cooper/definition/workflow.md` and `templates/workflow.md`
+- WHEN defining Guiding Principles and Track Finalization merge strategy
+- THEN both files MUST mandate merge commits for Pull Requests in both `baseline` and `full` modes
+- AND MUST explicitly prohibit squash-merge and rebase-merge, explaining that squash-merge loses track artifacts and commit history while rebase-merge rewrites commit SHAs and detaches Git Notes.
+
+#### Scenario: Review Skill Enforces Merge Commit Strategy
+- GIVEN `skills/cooper-review/SKILL.md` and `.agents/skills/cooper-review/SKILL.md`
+- WHEN documenting Pre-PR Finalisation and Pull Request Preparation
+- THEN both files MUST mandate merging Pull Requests with a merge commit (and prohibit squash-merge and rebase-merge)
+- AND MUST NOT recommend squash-merge as an acceptable merge strategy.
+
+#### Scenario: Public and Reference Documentation Reflect Merge Commit Rule
+- GIVEN `.cooper/COOPER.md`, `docs/guide/workflow.md`, and `README.md`
+- WHEN describing Pull Request merge and worktree teardown
+- THEN they MUST state that Pull Requests are merged via merge commit (not squash-merge or rebase-merge) to preserve track history and context.
