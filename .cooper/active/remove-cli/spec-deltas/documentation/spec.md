# Spec Delta: Framework Documentation & Guidelines

## Added Requirements

+ ### Requirement: Framework-Only Documentation & CI Validation
+ Cooper documentation and Continuous Integration workflows SHALL describe and validate Cooper as a pure markdown and agent-skill framework without referencing a Go CLI binary or binary release pipeline.
+
+ #### Scenario: Public Documentation Omits CLI Usage and Binary Releases
+ - GIVEN `README.md`, `docs/index.md`, and `docs/guide/getting-started.md`
+ - WHEN a user reads installation and usage instructions
+ - THEN the documentation MUST present Cooper as a pure markdown and agent-skill framework
+ - AND MUST NOT include `cooper validate`, `cooper update`, Go CLI build prerequisites, or a binary release badge.
+
+ #### Scenario: Continuous Integration Validates Tests and Documentation Build
+ - GIVEN a push or pull request targeting the `main` branch
+ - WHEN GitHub Actions CI (`.github/workflows/ci.yml`) executes
+ - THEN it MUST run the Node.js test suite (`npm test`) and verify the VitePress documentation build (`npm run docs:build`)
+ - AND MUST NOT depend on a Go toolchain or `cooper` CLI binary.
