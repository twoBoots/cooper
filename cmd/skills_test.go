package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// skillsDir is the single authoritative agent skill tree. The
// slim-cli-validate-first track collapsed the former duplicate under
// internal/scaffold/assets/skills into this one.
const skillsDir = "../skills"

// cooperSkills are the six skills Cooper ships.
var cooperSkills = []string{
	"cooper-setup",
	"cooper-rfc",
	"cooper-new-track",
	"cooper-implement",
	"cooper-review",
	"cooper-status",
}

// requiredMandates must survive the consolidation of the two skill trees. They
// were introduced by the mandate-interactive-question-tools track and existed
// only in the embedded copy, so a naive deletion of that copy would have
// silently dropped them.
var requiredMandates = []string{
	"Interactive Question Protocol",
	"Native File Tools Mandate",
}

func readSkill(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(skillsDir, name, "SKILL.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed reading %s: %v", path, err)
	}
	return string(data)
}

func TestSkills_RetainInteractiveAndFileToolMandates(t *testing.T) {
	for _, skill := range cooperSkills {
		content := readSkill(t, skill)
		for _, mandate := range requiredMandates {
			if !strings.Contains(content, mandate) {
				t.Errorf("skills/%s/SKILL.md is missing required mandate %q", skill, mandate)
			}
		}
	}
}

// subNumberedH2 matches a sub-numbered heading rendered at H2 level, such as
// "## 6.2 Title". Cooper's skill convention is "## N." for a section and
// "### N.M" for a subsection, so an H2 sub-number is a hierarchy regression.
var subNumberedH2 = regexp.MustCompile(`(?m)^## \d+\.\d+\s`)

func TestSkills_HeadingHierarchyIsWellFormed(t *testing.T) {
	for _, skill := range cooperSkills {
		content := readSkill(t, skill)
		if matches := subNumberedH2.FindAllString(content, -1); len(matches) > 0 {
			for _, m := range matches {
				t.Errorf("skills/%s/SKILL.md has sub-numbered heading at H2 level: %q (expected H3)",
					skill, strings.TrimSpace(m))
			}
		}
	}
}

// TestInstructions_NoFabricatedAttestationTemplate enforces the cli spec
// scenario "No Fabricated Attestation Templates In Agent Instructions".
//
// The deleted track.RecordCheckpoint was faithfully implementing the Git Note
// template in cooper-implement's SKILL.md, which supplied a pre-filled passing
// result and user approval for the agent to copy verbatim. Removing the Go
// function while leaving the instruction intact would reintroduce the defect by
// hand at the next checkpoint.
func TestInstructions_NoFabricatedAttestationTemplate(t *testing.T) {
	forbidden := []string{
		"Automated Tests: PASSED",
		"Manual Verification: APPROVED by user",
	}

	roots := []string{"../skills", "../.agents/skills", "../.cooper/definition"}

	for _, root := range roots {
		if _, err := os.Stat(root); err != nil {
			continue
		}

		err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".md") {
				return err
			}

			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			for _, needle := range forbidden {
				if strings.Contains(string(data), needle) {
					t.Errorf("%s supplies a pre-filled verification attestation %q; "+
						"the template must instruct the agent to record actual outcomes",
						filepath.ToSlash(path), needle)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("failed walking %s: %v", root, err)
		}
	}
}

// TestSkills_InstalledCopyMatchesSource guards the one legitimate second copy.
// Cooper dogfoods itself, so .agents/skills holds the installed instance of its
// own skills, exactly as a consumer project would. That copy is expected to
// exist, but it must not drift from the skills/ source -- undetected drift
// between two copies is the defect this track exists to remove.
func TestSkills_InstalledCopyMatchesSource(t *testing.T) {
	for _, skill := range cooperSkills {
		source := readSkill(t, skill)

		installedPath := filepath.Join("..", ".agents", "skills", skill, "SKILL.md")
		installed, err := os.ReadFile(installedPath)
		if err != nil {
			t.Errorf("failed reading installed copy %s: %v", installedPath, err)
			continue
		}

		if string(installed) != source {
			t.Errorf(".agents/skills/%s/SKILL.md has drifted from skills/%s/SKILL.md; re-run the installer to resync",
				skill, skill)
		}
	}
}

// TestSkills_NoDuplicateTree asserts that no SKILL.md exists outside the
// authoritative skills/ tree and its installed .agents/skills counterpart. The
// embedded tree under internal/scaffold/assets previously diverged with no sync
// step or parity check, so the installer and 'cooper init' produced different
// frameworks.
func TestSkills_NoDuplicateTree(t *testing.T) {
	var found []string

	err := filepath.Walk("..", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == ".git" || info.Name() == ".worktrees" {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Name() == "SKILL.md" {
			found = append(found, filepath.ToSlash(path))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("failed walking repository: %v", err)
	}

	for _, path := range found {
		if !strings.Contains(path, "/skills/") {
			t.Errorf("unexpected SKILL.md outside the authoritative tree: %s", path)
			continue
		}
		if strings.Contains(path, "internal/") {
			t.Errorf("duplicate SKILL.md tree still present under internal/: %s", path)
		}
	}
}

// rationaleLinkSkills are the skills that restate the Living Files Stand Alone
// rationale-link exception. Each must say how to form the link in a baseline
// repository, where .cooper/archive/ does not exist and track files are deleted
// from main in the final pre-merge commit.
var rationaleLinkSkills = []string{
	"cooper-setup",
	"cooper-rfc",
	"cooper-new-track",
	"cooper-implement",
	"cooper-review",
}

// baselineRationaleClause is the shared wording every rationale-link skill
// carries, so the skills stay in parity with each other and with workflow.md.
const baselineRationaleClause = "in `baseline` mode, a commit permalink to the file + exact heading name, never a `.cooper/archive/` path"

func TestSkills_RationaleLinksAreModeAware(t *testing.T) {
	for _, skill := range rationaleLinkSkills {
		content := readSkill(t, skill)
		if !strings.Contains(content, baselineRationaleClause) {
			t.Errorf("skills/%s/SKILL.md restates the rationale-link exception without the baseline clause %q",
				skill, baselineRationaleClause)
		}
	}

	extras := map[string][]string{
		// The review check must actively reject archive links in baseline repos.
		"cooper-review": {"In `baseline` mode, confirm each rationale link is a commit permalink"},
		// Setup audits baseline repos and migrates archive links on a mode switch.
		"cooper-setup": {
			"In `baseline` mode, also flag any rationale link into `.cooper/archive/`",
			"rewrite rationale links in `.cooper/definition/` and `.cooper/specs/` that point into `.cooper/archive/`",
		},
		// Implement writes the link at finalisation, so it must pin the commit.
		"cooper-implement": {"before the final pre-merge commit deletes `.cooper/active/<track_id>/`"},
	}
	for skill, needles := range extras {
		content := readSkill(t, skill)
		for _, needle := range needles {
			if !strings.Contains(content, needle) {
				t.Errorf("skills/%s/SKILL.md missing baseline rationale-link instruction %q", skill, needle)
			}
		}
	}
}

// rationaleLinksBlock returns the Rationale Links exception from a workflow
// file: the "Rationale Links" item and its nested lines, up to the next
// exception.
func rationaleLinksBlock(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed reading %s: %v", path, err)
	}

	var block []string
	inBlock := false
	for _, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "**Rationale Links:**") {
			inBlock = true
		} else if inBlock && strings.Contains(line, "**Open Known Gaps:**") {
			break
		}
		if inBlock {
			block = append(block, line)
		}
	}
	if len(block) == 0 {
		t.Fatalf("%s has no Rationale Links exception", path)
	}
	return strings.Join(block, "\n")
}

func TestWorkflow_RationaleLinksAreModeAwareAndInParity(t *testing.T) {
	living := rationaleLinksBlock(t, filepath.Join("..", ".cooper", "definition", "workflow.md"))
	template := rationaleLinksBlock(t, filepath.Join("..", "templates", "workflow.md"))

	if living != template {
		t.Errorf("Rationale Links wording has drifted between .cooper/definition/workflow.md and templates/workflow.md\nliving:\n%s\ntemplate:\n%s",
			living, template)
	}

	for _, needle := range []string{
		"**`full` mode:**",
		"`.cooper/archive/<track_id>/design.md#<Heading Name>`",
		"**`baseline` mode:**",
		"commit permalink",
		"never a `.cooper/archive/` path",
	} {
		if !strings.Contains(template, needle) {
			t.Errorf("templates/workflow.md Rationale Links exception missing %q", needle)
		}
	}
}

func TestSkills_DocumentBaselineAndFullModes(t *testing.T) {
	expectations := map[string][]string{
		"cooper-setup": {
			".cooper/config.json",
			"baseline",
			"full",
		},
		"cooper-new-track": {
			"baseline",
			"full",
		},
		"cooper-implement": {
			".cooper/config.json",
			"baseline",
		},
		"cooper-review": {
			".cooper/config.json",
			"baseline",
			"proposal.md",
			"design.md",
			"final pre-merge commit",
		},
		"cooper-rfc": {
			".cooper/config.json",
			"baseline",
			"Draft PR body",
		},
		"cooper-status": {
			".cooper/config.json",
			"baseline",
		},
	}

	for skill, needles := range expectations {
		content := readSkill(t, skill)
		for _, needle := range needles {
			if !strings.Contains(content, needle) {
				t.Errorf("skills/%s/SKILL.md missing mode requirement %q", skill, needle)
			}
		}
	}
}
