# Spec Delta: Framework Documentation & Guidelines (`documentation`)

## Requirements

### Requirement: Living Files Stand Alone

- #### Scenario: Rationale links outside requirement text cite frozen artifacts by file path and heading name
- - GIVEN prose outside requirement text and `GIVEN`/`WHEN`/`THEN` scenario steps in `.cooper/definition/` or `.cooper/specs/`
- - WHEN referencing design rationale in an archived track, an approved or archived RFC, or a frozen macro contract
- - THEN the note MAY link that artifact by repository file path and exact heading name
- - AND it MUST NOT use bare section numbers, ticket numbers, or decision markers.

+ #### Scenario: Rationale links outside requirement text cite frozen artifacts by file path and heading name
+ - GIVEN prose outside requirement text and `GIVEN`/`WHEN`/`THEN` scenario steps in `.cooper/definition/` or `.cooper/specs/`
+ - WHEN referencing design rationale in an archived track, an approved or archived RFC, or a frozen macro contract
+ - THEN the note MAY link that artifact by file path and exact heading name
+ - AND it MUST NOT use bare section numbers, ticket numbers, or decision markers.
+
+ #### Scenario: Full mode rationale links target the archive on main
+ - GIVEN a `full` mode repository
+ - WHEN a living file links design rationale in a completed track
+ - THEN the link MAY target the archived file on `main` (`.cooper/archive/<track_id>/<file>.md`) plus the exact heading name.
+
+ #### Scenario: Baseline mode rationale links use commit permalinks
+ - GIVEN a `baseline` mode repository, which has no `.cooper/archive/` and deletes track files from `main` in the final pre-merge commit
+ - WHEN a living file links design rationale in a track file or in another file that is no longer on `main`
+ - THEN the link MUST be a commit permalink to the file at a pushed commit that still carries it, plus the exact heading name
+ - AND for a track's own files the commit MUST precede the final pre-merge commit that deletes `.cooper/active/<track_id>/`
+ - AND the link MUST NOT target a path under `.cooper/archive/`.
+
+ #### Scenario: Framework instructions state the rationale-link form for both modes
+ - GIVEN `.cooper/definition/workflow.md`, `templates/workflow.md`, and every Cooper skill that restates the rationale-link exception
+ - WHEN the exception is described
+ - THEN it MUST give the `full` mode archive form and the `baseline` mode commit permalink form
+ - AND `.cooper/definition/workflow.md` and `templates/workflow.md` MUST carry identical Rationale Links wording.
+
+ #### Scenario: Switching from full to baseline mode rewrites archive rationale links
+ - GIVEN a `full` mode repository whose living files link into `.cooper/archive/`
+ - WHEN `cooper-setup` switches it to `baseline` mode
+ - THEN each such link MUST be rewritten as a commit permalink to a commit that still carries the archived file, plus the exact heading name, before `.cooper/archive/` leaves `main`.
