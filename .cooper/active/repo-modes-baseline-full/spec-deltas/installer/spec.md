# Spec Delta: Installer & Repo Structure (`installer`)

## Requirements

+ ### Requirement: Configurable Repository Mode Scaffolding
+ The Cooper installer (`install.sh`) and `cooper-setup` skill SHALL support `baseline` (default) and `full` repository modes recorded in `.cooper/config.json`.
+
+ #### Scenario: Default Baseline Mode Installation
+ - GIVEN a user running `install.sh` without a `--mode` flag (or with `--mode baseline`)
+ - WHEN scaffolding completes
+ - THEN `.cooper/config.json` MUST be written with `{"mode": "baseline"}`
+ - AND `.cooper/tracks.md` and `.cooper/archive/` MUST NOT be created
+ - AND `.cooper/index.md` MUST omit links to `tracks.md` and `archive/`.
+
+ #### Scenario: Full Mode Opt-In Installation
+ - GIVEN a user running `install.sh --mode full`
+ - WHEN scaffolding completes
+ - THEN `.cooper/config.json` MUST be written with `{"mode": "full"}`
+ - AND `.cooper/tracks.md` and `.cooper/archive/` MUST be created
+ - AND `.cooper/index.md` MUST include links to `tracks.md`, `active/`, and `archive/`.
+
+ #### Scenario: Reject Invalid Installer Mode Flag
+ - GIVEN a user running `install.sh --mode invalid`
+ - WHEN arguments are parsed
+ - THEN the installer MUST exit with a non-zero status code and print supported mode options (`baseline`, `full`).
+
+ #### Scenario: Interactive Mode Configuration in cooper-setup
+ - GIVEN a user running `cooper-setup`
+ - WHEN configuring repository structure
+ - THEN `cooper-setup` MUST prompt the user to select `baseline` (recommended default) or `full` via an interactive question tool and persist the choice in `.cooper/config.json`.
