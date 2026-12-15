# Spec Delta: Cooper Go CLI & Validator (`cli`)

## Requirements

+ ### Requirement: Mode-Aware Repository Validation
+ The Cooper CLI validator SHALL read repository mode (`baseline` or `full`) from `.cooper/config.json` and enforce mode-appropriate repository invariants.
+
+ #### Scenario: Parse Explicit Repository Mode Config
+ - GIVEN a repository containing `.cooper/config.json` with `{"mode": "baseline"}` or `{"mode": "full"}`
+ - WHEN running `cooper validate`
+ - THEN the validator MUST apply validation rules for the configured mode
+ - AND if `.cooper/config.json` contains invalid JSON or an unsupported mode value, `cooper validate` MUST report a validation error and exit non-zero.
+
+ #### Scenario: Backward-Compatible Mode Inference Without Config File
+ - GIVEN a repository without `.cooper/config.json`
+ - WHEN running `cooper validate`
+ - THEN the validator MUST infer `full` mode if `.cooper/tracks.md` or `.cooper/archive/` exists
+ - AND MUST default to `baseline` mode otherwise.
+
+ #### Scenario: Baseline Mode Skips Tracks Registry Parity and Flags Archive Artefacts
+ - GIVEN a repository configured in `baseline` mode
+ - WHEN running `cooper validate`
+ - THEN the validator MUST NOT require `.cooper/tracks.md`
+ - AND MUST report a validation error if `.cooper/tracks.md` exists
+ - AND MUST report a validation error if `.cooper/archive/` exists.
+
+ #### Scenario: Full Mode Enforces Tracks Registry Parity
+ - GIVEN a repository configured in `full` mode
+ - WHEN running `cooper validate`
+ - THEN the validator MUST verify `.cooper/tracks.md` exists and references every active track in `.cooper/active/`.
