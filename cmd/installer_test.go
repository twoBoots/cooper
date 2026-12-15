package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/twoBoots/cooper/internal/validator"
)

const installScript = "../install.sh"

func requireBash(t *testing.T) string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available on this platform")
	}
	return bash
}

func TestInstallScript_SyntaxIsValid(t *testing.T) {
	bash := requireBash(t)

	out, err := exec.Command(bash, "-n", installScript).CombinedOutput()
	if err != nil {
		t.Fatalf("install.sh failed syntax check: %v\n%s", err, out)
	}
}

// TestInstallScript_BinaryInstallIsNonFatal enforces the installer spec
// scenario "Graceful Zero-Binary Fallback". install.sh runs under `set -e`, so
// any unguarded failure in the binary step would abort scaffolding. The step is
// therefore a function that must return 0 even when no toolchain, no download
// tool, and no writable target directory are available.
func TestInstallScript_BinaryInstallIsNonFatal(t *testing.T) {
	bash := requireBash(t)

	scriptPath, err := filepath.Abs(installScript)
	if err != nil {
		t.Fatalf("failed resolving install.sh: %v", err)
	}

	// An empty PATH removes go, curl, wget, git and every other helper, which
	// is the worst case the fallback must survive. Note this exits early at
	// bin-dir resolution; the download-failure path is covered separately by
	// TestInstallScript_FailedDownloadPreservesExistingBinary.
	emptyBin := t.TempDir()
	target := t.TempDir()

	// Source the script in library mode, then invoke only the binary step.
	program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
install_cooper_binary "` + target + `"
echo "RETURNED:$?"
`

	cmd := exec.Command(bash, "-c", program)
	cmd.Env = append(os.Environ(), "PATH="+emptyBin, "HOME="+target)
	out, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("install_cooper_binary aborted when the binary was unobtainable; "+
			"scaffolding must continue without it.\nerror: %v\noutput:\n%s", err, out)
	}
	if !strings.Contains(string(out), "RETURNED:0") {
		t.Errorf("expected install_cooper_binary to return 0 in zero-binary fallback, got:\n%s", out)
	}
}

// TestInstallScript_FailedDownloadPreservesExistingBinary exercises the Tier 2
// download-failure path with a writable bin directory, which the test above
// does not reach.
//
// Writing the download straight to the destination truncates it before the
// transfer completes, so a failed download on an offline or rate-limited host
// silently uninstalled a working cooper. Each tier now stages into a temp file
// and only replaces the destination on success.
func TestInstallScript_FailedDownloadPreservesExistingBinary(t *testing.T) {
	bash := requireBash(t)

	scriptPath, err := filepath.Abs(installScript)
	if err != nil {
		t.Fatalf("failed resolving install.sh: %v", err)
	}

	binDir := t.TempDir()
	existing := filepath.Join(binDir, "cooper")
	const sentinel = "existing working cooper"

	if err := os.WriteFile(existing, []byte("#!/bin/sh\necho \""+sentinel+"\"\n"), 0755); err != nil {
		t.Fatalf("failed seeding an existing binary: %v", err)
	}

	// SCRIPT_DIR is redirected away from the repository so Tier 1 cannot
	// compile, and the release URL is pointed at a path that cannot resolve so
	// Tier 2 must fail.
	program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
SCRIPT_DIR="` + t.TempDir() + `"
COOPER_RELEASE_BASE_URL="https://127.0.0.1:1/nonexistent"
install_cooper_binary "` + binDir + `"
echo "RETURNED:$?"
`

	cmd := exec.Command(bash, "-c", program)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("install_cooper_binary aborted on download failure: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "RETURNED:0") {
		t.Errorf("expected return 0 on download failure, got:\n%s", out)
	}

	data, err := os.ReadFile(existing)
	if err != nil {
		t.Fatalf("a failed download removed the previously installed binary at %s: %v", existing, err)
	}
	if !strings.Contains(string(data), sentinel) {
		t.Errorf("a failed download corrupted the previously installed binary; content is now:\n%s", data)
	}
}

// TestInstallScript_RelocatesTroopReferences enforces the installer spec
// requirement "Troop Reference Relocation" together with the scaffolding
// scenario that every path referenced by the installed AGENTS.md must exist.
//
// install.sh moves TROOP.md into .cooper/TROOP.md, but the AGENTS.md written by
// the Troop installer links to the original root path. Relocating the file
// without rewriting the reference leaves a dangling link that 'cooper validate'
// reports in every freshly scaffolded project.
func TestInstallScript_RelocatesTroopReferences(t *testing.T) {
	bash := requireBash(t)

	scriptPath, err := filepath.Abs(installScript)
	if err != nil {
		t.Fatalf("failed resolving install.sh: %v", err)
	}

	target := t.TempDir()

	agentsPath := filepath.Join(target, "AGENTS.md")
	original := "# Agent Guidelines\n\nSee [Troop Reference](TROOP.md) for worktree commands.\nAlso see `TROOP.md` for details.\n"
	if err := os.WriteFile(agentsPath, []byte(original), 0644); err != nil {
		t.Fatalf("failed seeding AGENTS.md: %v", err)
	}
	if err := os.WriteFile(filepath.Join(target, "TROOP.md"), []byte("# Troop\n"), 0644); err != nil {
		t.Fatalf("failed seeding TROOP.md: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(target, ".cooper"), 0755); err != nil {
		t.Fatalf("failed creating .cooper: %v", err)
	}

	program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
cd "` + target + `"
relocate_troop_reference
`

	cmd := exec.Command(bash, "-c", program)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("relocate_troop_reference failed: %v\n%s", err, out)
	}

	if _, statErr := os.Stat(filepath.Join(target, ".cooper", "TROOP.md")); statErr != nil {
		t.Errorf("TROOP.md was not relocated into .cooper/: %v", statErr)
	}

	updated, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("failed reading AGENTS.md: %v", err)
	}

	got := string(updated)
	if strings.Contains(got, "](TROOP.md)") {
		t.Errorf("AGENTS.md still contains a dangling markdown link to the relocated TROOP.md:\n%s", got)
	}
	if strings.Contains(got, "`TROOP.md`") {
		t.Errorf("AGENTS.md still contains a dangling inline-code reference to the relocated TROOP.md:\n%s", got)
	}
	if !strings.Contains(got, ".cooper/TROOP.md") {
		t.Errorf("AGENTS.md does not reference the relocated .cooper/TROOP.md:\n%s", got)
	}
}

// TestInstallScript_LibraryModeDoesNotScaffold asserts the sourcing guard used
// by the test above does not itself perform an installation, so sourcing the
// script is side-effect free.
func TestInstallScript_LibraryModeDoesNotScaffold(t *testing.T) {
	bash := requireBash(t)

	scriptPath, err := filepath.Abs(installScript)
	if err != nil {
		t.Fatalf("failed resolving install.sh: %v", err)
	}

	target := t.TempDir()

	program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
cd "` + target + `"
. "` + scriptPath + `"
echo "SOURCED_OK"
`

	cmd := exec.Command(bash, "-c", program)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sourcing install.sh in library mode failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "SOURCED_OK") {
		t.Fatalf("expected clean sourcing, got:\n%s", out)
	}

	if _, statErr := os.Stat(filepath.Join(target, ".cooper")); statErr == nil {
		t.Error("sourcing install.sh in library mode scaffolded .cooper/; it must be side-effect free")
	}
}

// TestInstallScript_ClaudeBridge_Greenfield verifies that running setup_claude_bridge
// creates .claude/skills as a symlink pointing to ../.agents/skills and CLAUDE.md
// containing @AGENTS.md when neither exists.
func TestInstallScript_ClaudeBridge_Greenfield(t *testing.T) {
	bash := requireBash(t)

	scriptPath, err := filepath.Abs(installScript)
	if err != nil {
		t.Fatalf("failed resolving install.sh: %v", err)
	}

	target := t.TempDir()

	program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
cd "` + target + `"
setup_claude_bridge
`

	cmd := exec.Command(bash, "-c", program)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("setup_claude_bridge failed: %v\n%s", err, out)
	}

	linkPath := filepath.Join(target, ".claude", "skills")
	dest, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("expected %s to be a symlink: %v", linkPath, err)
	}
	if dest != "../.agents/skills" {
		t.Errorf("expected symlink to point to '../.agents/skills', got %q", dest)
	}

	claudeMdPath := filepath.Join(target, "CLAUDE.md")
	content, err := os.ReadFile(claudeMdPath)
	if err != nil {
		t.Fatalf("expected %s to exist: %v", claudeMdPath, err)
	}
	if !strings.Contains(string(content), "@AGENTS.md") {
		t.Errorf("expected CLAUDE.md to contain '@AGENTS.md', got: %s", string(content))
	}
}

// TestInstallScript_ClaudeBridge_PreservesExistingSkills verifies that an existing
// entity at .claude/skills is not clobbered or overwritten.
func TestInstallScript_ClaudeBridge_PreservesExistingSkills(t *testing.T) {
	bash := requireBash(t)

	scriptPath, err := filepath.Abs(installScript)
	if err != nil {
		t.Fatalf("failed resolving install.sh: %v", err)
	}

	target := t.TempDir()
	claudeDir := filepath.Join(target, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		t.Fatalf("failed creating .claude dir: %v", err)
	}

	customSkillsDir := filepath.Join(claudeDir, "skills")
	if err := os.MkdirAll(customSkillsDir, 0755); err != nil {
		t.Fatalf("failed creating custom skills dir: %v", err)
	}
	markerFile := filepath.Join(customSkillsDir, "custom.txt")
	if err := os.WriteFile(markerFile, []byte("custom content"), 0644); err != nil {
		t.Fatalf("failed creating marker file: %v", err)
	}

	program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
cd "` + target + `"
setup_claude_bridge
`

	cmd := exec.Command(bash, "-c", program)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("setup_claude_bridge failed: %v\n%s", err, out)
	}

	// Must remain a directory, not replaced by a symlink
	fi, err := os.Lstat(customSkillsDir)
	if err != nil {
		t.Fatalf("failed stating skills path: %v", err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		t.Errorf("expected %s to remain a directory, but it became a symlink", customSkillsDir)
	}
	if _, err := os.Stat(markerFile); err != nil {
		t.Errorf("marker file in custom skills was removed: %v", err)
	}
}

// TestInstallScript_ClaudeBridge_AppendsToExistingClaudeMd verifies that if CLAUDE.md
// already exists without @AGENTS.md, @AGENTS.md is appended.
func TestInstallScript_ClaudeBridge_AppendsToExistingClaudeMd(t *testing.T) {
	bash := requireBash(t)

	scriptPath, err := filepath.Abs(installScript)
	if err != nil {
		t.Fatalf("failed resolving install.sh: %v", err)
	}

	target := t.TempDir()
	claudeMdPath := filepath.Join(target, "CLAUDE.md")
	const existingContent = "# My Existing Project Rules\n\n- rule 1\n"
	if err := os.WriteFile(claudeMdPath, []byte(existingContent), 0644); err != nil {
		t.Fatalf("failed writing initial CLAUDE.md: %v", err)
	}

	program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
cd "` + target + `"
setup_claude_bridge
`

	cmd := exec.Command(bash, "-c", program)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("setup_claude_bridge failed: %v\n%s", err, out)
	}

	data, err := os.ReadFile(claudeMdPath)
	if err != nil {
		t.Fatalf("failed reading CLAUDE.md: %v", err)
	}
	content := string(data)
	if !strings.HasPrefix(content, existingContent) {
		t.Errorf("expected CLAUDE.md to preserve existing content, got: %s", content)
	}
	if !strings.Contains(content, "@AGENTS.md") {
		t.Errorf("expected CLAUDE.md to append '@AGENTS.md', got: %s", content)
	}

	// Run again to verify idempotency (no duplicate @AGENTS.md)
	cmd2 := exec.Command(bash, "-c", program)
	if out2, err2 := cmd2.CombinedOutput(); err2 != nil {
		t.Fatalf("second run of setup_claude_bridge failed: %v\n%s", err2, out2)
	}
	data2, err := os.ReadFile(claudeMdPath)
	if err != nil {
		t.Fatalf("failed reading CLAUDE.md on second read: %v", err)
	}
	if strings.Count(string(data2), "@AGENTS.md") != 1 {
		t.Errorf("expected exactly one '@AGENTS.md' occurrence, got: %s", string(data2))
	}
}

func TestInstallScript_ParseInstallArgs(t *testing.T) {
	bash := requireBash(t)
	scriptPath, err := filepath.Abs(installScript)
	if err != nil {
		t.Fatalf("failed resolving install.sh: %v", err)
	}

	t.Run("defaults to baseline mode", func(t *testing.T) {
		program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
parse_install_args
echo "MODE=$COOPER_MODE"
`
		out, err := exec.Command(bash, "-c", program).CombinedOutput()
		if err != nil {
			t.Fatalf("parse_install_args failed: %v\n%s", err, out)
		}
		if !strings.Contains(string(out), "MODE=baseline") {
			t.Errorf("expected MODE=baseline, got:\n%s", out)
		}
	})

	t.Run("accepts --mode full and target dir", func(t *testing.T) {
		program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
parse_install_args --mode full /tmp/example-repo
echo "MODE=$COOPER_MODE"
echo "DIR=$TARGET_DIR"
`
		out, err := exec.Command(bash, "-c", program).CombinedOutput()
		if err != nil {
			t.Fatalf("parse_install_args failed: %v\n%s", err, out)
		}
		if !strings.Contains(string(out), "MODE=full") || !strings.Contains(string(out), "DIR=/tmp/example-repo") {
			t.Errorf("unexpected output:\n%s", out)
		}
	})

	t.Run("rejects invalid mode", func(t *testing.T) {
		program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
parse_install_args --mode bogus
`
		out, err := exec.Command(bash, "-c", program).CombinedOutput()
		if err == nil {
			t.Fatalf("expected non-zero exit for invalid mode, got success:\n%s", out)
		}
		if !strings.Contains(string(out), "baseline") || !strings.Contains(string(out), "full") {
			t.Errorf("expected error to list supported modes (baseline, full), got:\n%s", out)
		}
	})
}

func TestInstallScript_ScaffoldModeFiles(t *testing.T) {
	bash := requireBash(t)
	scriptPath, err := filepath.Abs(installScript)
	if err != nil {
		t.Fatalf("failed resolving install.sh: %v", err)
	}

	prepareBaseTree := func(t *testing.T) string {
		t.Helper()
		target := t.TempDir()
		for _, rel := range []string{
			".cooper/definition/product.md",
			".cooper/definition/product-guidelines.md",
			".cooper/definition/tech-stack.md",
			".cooper/definition/workflow.md",
			".cooper/code_styleguides/go.md",
			".cooper/specs/sample/spec.md",
			".agents/skills/cooper-setup/SKILL.md",
		} {
			full := filepath.Join(target, rel)
			if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
				t.Fatalf("mkdir %s: %v", rel, err)
			}
			content := "# Stub\n"
			if strings.HasSuffix(rel, "spec.md") {
				content = "# Capability Specification: Sample\n\n## Requirements\n\n### Requirement: Sample\nThe system SHALL work.\n\n#### Scenario: Works\n- GIVEN input\n- WHEN invoked\n- THEN it succeeds.\n"
			}
			if err := os.WriteFile(full, []byte(content), 0644); err != nil {
				t.Fatalf("write %s: %v", rel, err)
			}
		}
		return target
	}

	t.Run("baseline mode writes config.json, omits tracks.md/archive, and validates cleanly", func(t *testing.T) {
		target := prepareBaseTree(t)
		program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
cd "` + target + `"
scaffold_cooper_mode_files "baseline"
`
		if out, err := exec.Command(bash, "-c", program).CombinedOutput(); err != nil {
			t.Fatalf("scaffold_cooper_mode_files baseline failed: %v\n%s", err, out)
		}

		cfgBytes, err := os.ReadFile(filepath.Join(target, ".cooper", "config.json"))
		if err != nil {
			t.Fatalf("missing .cooper/config.json: %v", err)
		}
		if !strings.Contains(string(cfgBytes), `"baseline"`) {
			t.Errorf("expected baseline in config.json, got: %s", string(cfgBytes))
		}
		if _, err := os.Stat(filepath.Join(target, ".cooper", "tracks.md")); !os.IsNotExist(err) {
			t.Errorf("expected .cooper/tracks.md not to exist in baseline mode")
		}
		if _, err := os.Stat(filepath.Join(target, ".cooper", "archive")); !os.IsNotExist(err) {
			t.Errorf("expected .cooper/archive not to exist in baseline mode")
		}
		indexBytes, err := os.ReadFile(filepath.Join(target, ".cooper", "index.md"))
		if err != nil {
			t.Fatalf("missing .cooper/index.md: %v", err)
		}
		if strings.Contains(string(indexBytes), "tracks.md") || strings.Contains(string(indexBytes), "./archive/") {
			t.Errorf("baseline index.md should not link tracks.md or archive/: %s", string(indexBytes))
		}

		errs, err := validator.ValidateRepository(target)
		if err != nil {
			t.Fatalf("ValidateRepository error: %v", err)
		}
		if len(errs) != 0 {
			t.Fatalf("expected 0 validation errors on baseline scaffold, got: %+v", errs)
		}
	})

	t.Run("full mode writes config.json, creates tracks.md and archive, and validates cleanly", func(t *testing.T) {
		target := prepareBaseTree(t)
		program := `
set -e
export COOPER_INSTALL_LIB_ONLY=1
. "` + scriptPath + `"
cd "` + target + `"
scaffold_cooper_mode_files "full"
`
		if out, err := exec.Command(bash, "-c", program).CombinedOutput(); err != nil {
			t.Fatalf("scaffold_cooper_mode_files full failed: %v\n%s", err, out)
		}

		cfgBytes, err := os.ReadFile(filepath.Join(target, ".cooper", "config.json"))
		if err != nil {
			t.Fatalf("missing .cooper/config.json: %v", err)
		}
		if !strings.Contains(string(cfgBytes), `"full"`) {
			t.Errorf("expected full in config.json, got: %s", string(cfgBytes))
		}
		if _, err := os.Stat(filepath.Join(target, ".cooper", "tracks.md")); err != nil {
			t.Errorf("expected .cooper/tracks.md to exist in full mode: %v", err)
		}
		if info, err := os.Stat(filepath.Join(target, ".cooper", "archive")); err != nil || !info.IsDir() {
			t.Errorf("expected .cooper/archive directory to exist in full mode: %v", err)
		}
		indexBytes, err := os.ReadFile(filepath.Join(target, ".cooper", "index.md"))
		if err != nil {
			t.Fatalf("missing .cooper/index.md: %v", err)
		}
		if !strings.Contains(string(indexBytes), "tracks.md") || !strings.Contains(string(indexBytes), "./archive/") {
			t.Errorf("full index.md should link tracks.md and archive/: %s", string(indexBytes))
		}

		errs, err := validator.ValidateRepository(target)
		if err != nil {
			t.Fatalf("ValidateRepository error: %v", err)
		}
		if len(errs) != 0 {
			t.Fatalf("expected 0 validation errors on full scaffold, got: %+v", errs)
		}
	})
}
