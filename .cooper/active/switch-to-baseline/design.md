# Design: Switch `twoBoots/cooper` Repository to `baseline` Mode

## Reuse Check
Reuse check: none

## Architecture & Migration Steps

### 1. Historical Spec Delta Audit
Before removing the 13 historical directories in `.cooper/active/`:
- Inspect each historical track's `spec-deltas/` directory (skipping superseded tracks whose capabilities were removed, such as the Go CLI).
- Compare each delta against the current living specs in `.cooper/specs/` (`cooper-rfc/spec.md`, `documentation/spec.md`, `installer/spec.md`).
- Reconcile any missing, still-valid requirements into `.cooper/specs/` while strictly enforcing **Living Files Stand Alone** (no ticket/issue/PR/track numbers, no decision or open-question markers, no bare section numbers).

### 2. Configuration & Handshake Update
- **`.cooper/config.json`**:
  ```json
  {
    "mode": "baseline"
  }
  ```
- **`.cooper/index.md`**:
  Remove the `## Tracks` section (`Tracks Registry`, `Active Tracks`, `Archive`) so the index matches the `baseline` mode handshake template defined in `cooper-setup`:
  ```markdown
  # Project Context (.cooper)

  ## Definition
  - [Product Definition](./definition/product.md)
  - [Product Guidelines](./definition/product-guidelines.md)
  - [Tech Stack](./definition/tech-stack.md)
  - [Workflow](./definition/workflow.md)
  - [Code Style Guides](./code_styleguides/)

  ## Living Specifications
  - [Capability Specs](./specs/)

  ## Capabilities
  - [Agent Skills](../.agents/skills/)
  ```

### 3. Artifact Cleanup
- Delete `.cooper/tracks.md`.
- Delete `.cooper/archive/` and all 8 archived tracks inside it.
- Delete the 13 historical track directories in `.cooper/active/`, keeping only `.cooper/active/switch-to-baseline/` during track execution.
- During pre-PR finalisation (executed under the newly active `baseline` mode), distil `proposal.md` and `design.md` into the PR description, apply `spec-deltas/installer/spec.md` into `.cooper/specs/installer/spec.md`, and delete `.cooper/active/switch-to-baseline/` so `main` receives zero track files.

### 4. Verification
- Run `CI=true npm test` to confirm all existing docs and skill tests pass.
- Run `npm run docs:build` to confirm the VitePress documentation site builds cleanly.
- Verify no markdown files in `docs/`, `README.md`, `.cooper/specs/`, or `.cooper/definition/` contain broken links to deleted `.cooper/tracks.md`, `.cooper/active/<track>`, or `.cooper/archive/<track>` paths.
