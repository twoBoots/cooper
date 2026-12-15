# Spec Delta: Framework Documentation & Guidelines

## Capability
`documentation` (`.cooper/specs/documentation/spec.md`)

## Requirements

+ ### Requirement: Reuse Before Building
+ Cooper workflow documentation, tech-stack templates, and agent skills SHALL require agents to check for existing reuse options before introducing a new helper, composable, hook, component, or utility, and to verify compliance during code review.
+
+ #### Scenario: Three-tier lookup order before writing a new helper
+ - GIVEN an agent planning or implementing a track that needs a helper, composable, hook, component, or utility
+ - WHEN evaluating how to provide the behavior
+ - THEN the agent MUST check sources in strict order and take the first that fits:
+   1. The codebase (an existing module in the barrel or a shared workspace package that already does it or does it with a small extension)
+   2. The barrel's preferred libraries named in `tech-stack.md` for that concern
+   3. A declared dependency already present in the project's manifest (`package.json`, `go.mod`, `Cargo.toml`, `pyproject.toml`, or language equivalent)
+ - AND only when none fits MAY the track write a new helper, documenting in `design.md` why each option did not fit.
+
+ #### Scenario: Undeclared transitive dependencies are excluded until declared
+ - GIVEN a library that exists in a lockfile only as a transitive dependency
+ - WHEN an agent checks declared dependencies under Reuse Before Building
+ - THEN the transitive dependency MUST NOT be treated as an available declared dependency
+ - AND declaring a transitive dependency or adding a new dependency MUST be treated as a tech-stack change documented in `tech-stack.md` before implementation.
+
+ #### Scenario: Optional Preferred Libraries slot in tech-stack templates
+ - GIVEN the starter `templates/tech-stack.md` template and `.cooper/definition/tech-stack.md`
+ - WHEN a project or barrel defines its technology stack
+ - THEN the template MUST provide an optional `Preferred Libraries` section organized by concern
+ - AND when the section is empty or omits a concern, the preferred-libraries lookup step MUST be skipped.
+
+ #### Scenario: Reuse check section in track design documents
+ - GIVEN an agent executing `cooper-new-track` to author `.cooper/active/<track_id>/design.md`
+ - WHEN the track introduces one or more new helpers, composables, hooks, components, or utilities
+ - THEN `design.md` MUST include a `Reuse check` section listing, for each new helper, what the codebase, preferred libraries, and declared dependencies offer and why each did not fit
+ - AND when a track introduces no new helpers, `design.md` MUST record the one-line form `Reuse check: none`.
+
+ #### Scenario: Review skill audits new helpers against the Reuse check
+ - GIVEN an agent executing `cooper-review` on a track diff
+ - WHEN the diff introduces any new helper, composable, hook, component, or utility
+ - THEN `cooper-review` MUST verify each new helper against `design.md`'s `Reuse check` section
+ - AND flag any undocumented helper, duplicate of an existing codebase module, listed preferred library, or declared dependency, or import of an undeclared transitive dependency.
