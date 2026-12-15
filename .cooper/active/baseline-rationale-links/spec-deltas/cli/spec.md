# Spec Delta: Cooper CLI (`cli`)

## Requirements

### Requirement: Mode-Aware Repository Validation

+ #### Scenario: Validation Accepts Commit Permalink Rationale Links
+ - GIVEN a living file or skill that links rationale through an `https://` commit permalink
+ - WHEN `cooper validate` runs in either `baseline` or `full` mode
+ - THEN the validator MUST NOT report the permalink under `link/target-exists` or `link/code-path-exists`
+ - AND a relative markdown link into a missing `.cooper/archive/` MUST still be reported under `link/target-exists`.
