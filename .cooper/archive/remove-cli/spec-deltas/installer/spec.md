# Spec Delta: Installer & Repo Structure

## Added Requirements

+ ### Requirement: Pure Framework Installation Without CLI Binary
+ The Cooper installer (`install.sh`) SHALL scaffold only the markdown framework, agent skills, rules, Claude compatibility bridge, and [Troop](https://github.com/twoBoots/troop) worktree foundation, without compiling, downloading, or installing any Cooper CLI binary.
+
+ #### Scenario: Installer Completes Without Binary Resolution
+ - GIVEN a user running `install.sh` in a Git repository
+ - WHEN scaffolding executes from start to finish
+ - THEN `install.sh` MUST NOT attempt to compile Go source or download release binaries from GitHub Releases
+ - AND `install.sh` MUST NOT write any `cooper` executable into `/usr/local/bin` or `$HOME/.local/bin`.
