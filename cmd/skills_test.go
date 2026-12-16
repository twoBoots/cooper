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
			"Pre-PR Finalisation Commit",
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

func TestWorkflow_DocumentsReuseBeforeBuilding(t *testing.T) {
	files := []string{
		"../templates/workflow.md",
		"../.cooper/definition/workflow.md",
	}

	requiredPhrases := []string{
		"Reuse Before Building",
		"The codebase",
		"preferred libraries",
		"declared dependency",
		"transitive dependency",
		"tech-stack change",
		"design.md",
	}

	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("failed reading %s: %v", path, err)
		}
		content := string(data)
		lower := strings.ToLower(content)

		for _, phrase := range requiredPhrases {
			if !strings.Contains(lower, strings.ToLower(phrase)) {
				t.Errorf("%s missing Reuse Before Building phrase %q", path, phrase)
			}
		}

		// Verify strict lookup order: codebase -> preferred libraries -> declared dependency.
		sectionIdx := strings.Index(lower, "reuse before building")
		if sectionIdx == -1 {
			continue
		}
		section := lower[sectionIdx:]
		codebaseIdx := strings.Index(section, "the codebase")
		preferredIdx := strings.Index(section, "preferred libraries")
		declaredIdx := strings.Index(section, "declared dependency")
		if codebaseIdx == -1 || preferredIdx == -1 || declaredIdx == -1 {
			continue
		}
		if !(codebaseIdx < preferredIdx && preferredIdx < declaredIdx) {
			t.Errorf("%s Reuse Before Building lookup order must be codebase -> preferred libraries -> declared dependency", path)
		}
	}
}

func TestTechStack_DocumentsPreferredLibrariesSlot(t *testing.T) {
	files := []string{
		"../templates/tech-stack.md",
		"../.cooper/definition/tech-stack.md",
	}

	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("failed reading %s: %v", path, err)
		}
		content := string(data)
		if !strings.Contains(content, "## Preferred Libraries") {
			t.Errorf("%s missing optional '## Preferred Libraries' section", path)
		}
		if !strings.Contains(strings.ToLower(content), "optional") {
			t.Errorf("%s should document that Preferred Libraries is optional", path)
		}
	}
}

func TestSkills_DocumentReuseBeforeBuilding(t *testing.T) {
	expectations := map[string][]string{
		"cooper-new-track": {
			"Reuse check",
			"Reuse check: none",
			"preferred libraries",
			"declared dependencies",
			"transitive",
			"tech-stack change",
		},
		"cooper-review": {
			"Reuse Before Building",
			"Reuse check",
			"preferred librar",
			"declared dependenc",
			"transitive",
		},
	}

	for skill, needles := range expectations {
		content := readSkill(t, skill)
		lower := strings.ToLower(content)
		for _, needle := range needles {
			if !strings.Contains(lower, strings.ToLower(needle)) {
				t.Errorf("skills/%s/SKILL.md missing Reuse Before Building requirement %q", skill, needle)
			}
		}
	}
}

func TestPrePRTrackFinalisation(t *testing.T) {
	forbidden := []string{
		"pre-merge",
		"through review fixes",
		"through pr review fixes",
	}

	skillExpectations := map[string][]string{
		"cooper-review": {
			"Pre-PR Finalisation",
			"outside the repository",
			"Pre-PR Finalisation Commit",
			"without recreating `.cooper/active/<track_id>/`",
			"gh pr create",
		},
		"cooper-implement": {
			"pre-PR finalisation",
			"Do not open the PR before applying",
		},
		"cooper-new-track": {
			"deleted before opening the pull request",
		},
		"cooper-setup": {
			"deleted before opening the pull request",
			"pre-PR spec-delta application",
		},
	}

	for skill, required := range skillExpectations {
		content := readSkill(t, skill)
		lower := strings.ToLower(content)
		for _, needle := range required {
			if !strings.Contains(content, needle) {
				t.Errorf("skills/%s/SKILL.md missing pre-PR finalisation phrase %q", skill, needle)
			}
		}
		for _, bad := range forbidden {
			if strings.Contains(lower, bad) {
				t.Errorf("skills/%s/SKILL.md still contains obsolete phrase %q", skill, bad)
			}
		}
	}

	reviewContent := readSkill(t, "cooper-review")
	commitIdx := strings.Index(reviewContent, "Pre-PR Finalisation Commit")
	prIdx := strings.Index(reviewContent, "gh pr create --title")
	if commitIdx == -1 || prIdx == -1 || commitIdx >= prIdx {
		t.Errorf("skills/cooper-review/SKILL.md must place Pre-PR Finalisation Commit before gh pr create")
	}

	workflowFiles := []string{
		"../templates/workflow.md",
		"../.cooper/definition/workflow.md",
	}
	workflowRequired := []string{
		"deleted before opening the pull request",
		"Pre-PR Finalization Commit",
		"outside the repository",
		"without recreating `.cooper/active/<track_id>/`",
		"gh pr create",
	}
	for _, path := range workflowFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("failed reading %s: %v", path, err)
		}
		content := string(data)
		lower := strings.ToLower(content)
		for _, needle := range workflowRequired {
			if !strings.Contains(content, needle) {
				t.Errorf("%s missing pre-PR finalisation phrase %q", path, needle)
			}
		}
		for _, bad := range forbidden {
			if strings.Contains(lower, bad) {
				t.Errorf("%s still contains obsolete phrase %q", path, bad)
			}
		}
		finalIdx := strings.Index(content, "Pre-PR Finalization Commit")
		ghIdx := strings.Index(content, "gh pr create --title")
		if finalIdx == -1 || ghIdx == -1 || finalIdx >= ghIdx {
			t.Errorf("%s must place Pre-PR Finalization Commit before gh pr create", path)
		}
	}

	cooperDocPath := "../.cooper/COOPER.md"
	cooperDocBytes, err := os.ReadFile(cooperDocPath)
	if err != nil {
		t.Fatalf("failed reading %s: %v", cooperDocPath, err)
	}
	cooperDoc := string(cooperDocBytes)
	cooperDocLower := strings.ToLower(cooperDoc)
	for _, bad := range forbidden {
		if strings.Contains(cooperDocLower, bad) {
			t.Errorf("%s still contains obsolete phrase %q", cooperDocPath, bad)
		}
	}
	cooperFinalIdx := strings.Index(cooperDoc, "pre-PR finalisation commit")
	cooperPRIdx := strings.Index(cooperDoc, "gh pr create")
	if cooperFinalIdx == -1 || cooperPRIdx == -1 || cooperFinalIdx >= cooperPRIdx {
		t.Errorf("%s must document pre-PR finalisation commit before gh pr create", cooperDocPath)
	}
}
