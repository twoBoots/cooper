# Technical Design: Reuse Before Building

## Architecture Overview
Introduces the **Reuse Before Building** guiding principle and verification loop across Cooper's workflow policy, starter templates, living documentation specification, and planning/review skills — enforced through `cooper-review` rather than automated lint rules (GitHub issue #36).

```
.cooper/definition/workflow.md      <-- Guiding Principle: Reuse Before Building
templates/workflow.md               <-- Synchronised starter workflow template
.cooper/definition/tech-stack.md    <-- Optional Preferred Libraries slot (dogfooded)
templates/tech-stack.md             <-- Optional Preferred Libraries slot for scaffolded repos
.cooper/specs/documentation/spec.md <-- Canonical Requirement & Scenarios (via spec-delta)
        |
        +-- skills/cooper-new-track/SKILL.md   (design.md Reuse check / "Reuse check: none")
        +-- skills/cooper-review/SKILL.md      (audit new helpers in diff against Reuse check)
                |
                +-- synced byte-for-byte to .agents/skills/<skill>/SKILL.md
```

---

## Component Design

### 1. Workflow Policy & Template (`.cooper/definition/workflow.md` & `templates/workflow.md`)
Add a new Guiding Principle item:
- **Reuse Before Building:** Before writing a new helper, composable, hook, component, or utility, check in order and take the first that does the job:
  1. **The codebase:** an existing module in the barrel or a shared workspace package that already does it, or does it with a small extension.
  2. **The barrel's preferred libraries:** the libraries its `tech-stack.md` names for that concern (skip when empty).
  3. **A declared dependency:** a package already declared in the project's manifest (`package.json`, `go.mod`, `Cargo.toml`, `pyproject.toml`, etc.) that implements it. A transitive dependency does not count until it is declared, and declaring it is a tech-stack change.
- Only when none fits does the track write its own, and `design.md` explains why each option did not fit. Adding or declaring a dependency is a tech-stack change.

### 2. Tech Stack Template & Definition (`templates/tech-stack.md` & `.cooper/definition/tech-stack.md`)
Add an optional `## Preferred Libraries` section grouped by concern (for example: composition utilities, dates/time, validation, state/data fetching) with a concise note explaining that the section is optional and that step 2 of **Reuse Before Building** is skipped when no preferred library is listed for a concern.

### 3. Planning Skill (`skills/cooper-new-track/SKILL.md` & `.agents/skills/cooper-new-track/SKILL.md`)
Under `### 3.3 Draft Track Artifacts` (`2. design.md`):
- Require a **Reuse check** section listing, for each new helper, composable, hook, component, or utility the track introduces, what the three sources (codebase, preferred libraries in `tech-stack.md`, declared dependencies in the project manifest) offer and why each did not fit.
- State explicitly that undeclared transitive dependencies do not count and that adding or declaring a dependency is a tech-stack change.
- Specify the empty case: a track that adds no new helpers writes a single line `Reuse check: none`.

### 4. Review Skill (`skills/cooper-review/SKILL.md` & `.agents/skills/cooper-review/SKILL.md`)
- Under `### 2.2 Verification Checks`, add **Reuse Before Building Compliance**:
  - Check every new helper, composable, hook, component, or utility in the diff against `design.md`'s **Reuse check** section.
  - Flag new helpers missing from the Reuse check, helpers that duplicate an existing codebase module, a listed preferred library in `tech-stack.md`, or an already-declared dependency, and imports of undeclared transitive dependencies or undocumented tech-stack additions.
- Under `## 3. Output Findings`, add a **Reuse Check** row (`[Pass/Fail/N/A]`) to the Verification Matrix.

### 5. Living Capability Specification (`.cooper/specs/documentation/spec.md`)
Add `### Requirement: Reuse Before Building` via `spec-deltas/documentation/spec.md` covering:
1. Three-tier lookup order (codebase, preferred libraries, declared dependencies) before writing a new helper.
2. Exclusion of undeclared transitive dependencies; declaring or adding a dependency is a tech-stack change.
3. Optional `Preferred Libraries` section in `tech-stack.md` (step 2 skipped when empty).
4. `Reuse check` section in `design.md` (and one-line `Reuse check: none` when no helpers are added).
5. `cooper-review` auditing new helpers in the diff against the Reuse check.

### 6. Automated Verification & Validator Alignment
- Add Go tests in `cmd/skills_test.go` verifying:
  - `templates/workflow.md` and `.cooper/definition/workflow.md` define the `Reuse Before Building` principle, lookup order, and transitive-dependency exclusion.
  - `templates/tech-stack.md` and `.cooper/definition/tech-stack.md` include the optional `Preferred Libraries` section.
  - `skills/cooper-new-track/SKILL.md` requires the `Reuse check` section and `Reuse check: none` empty case.
  - `skills/cooper-review/SKILL.md` audits new helpers in the diff against the `Reuse check`.
- Keep `skills/<skill>/SKILL.md` and `.agents/skills/<skill>/SKILL.md` byte-for-byte identical.
- Preserve required mandates (`Interactive Question Protocol`, `Native File Tools Mandate`) and H3 (`### N.M`) subsection headings.
- Ensure `go test ./...`, `go run . validate`, and `CI=true npm test` all pass cleanly.

---

## Reuse check
Reuse check: none
