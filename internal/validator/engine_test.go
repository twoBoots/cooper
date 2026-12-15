package validator

import (
	"os"
	"path/filepath"
	"testing"
)

func setupMinimalBaselineRepo(t *testing.T, mode string) string {
	t.Helper()
	root := t.TempDir()
	cooperDir := filepath.Join(root, ".cooper")
	if err := os.MkdirAll(filepath.Join(cooperDir, "specs"), 0755); err != nil {
		t.Fatalf("failed creating specs dir: %v", err)
	}
	if mode != "" {
		cfg := `{"mode": "` + mode + `"}`
		if err := os.WriteFile(filepath.Join(cooperDir, "config.json"), []byte(cfg), 0644); err != nil {
			t.Fatalf("failed writing config.json: %v", err)
		}
	}
	return root
}

func TestValidateBaselineCleanliness(t *testing.T) {
	t.Run("clean baseline repo passes", func(t *testing.T) {
		root := setupMinimalBaselineRepo(t, RepoModeBaseline)
		errs := ValidateBaselineCleanliness(filepath.Join(root, ".cooper"))
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors for clean baseline repo, got: %+v", errs)
		}
	})

	t.Run("flags tracks.md in baseline mode", func(t *testing.T) {
		root := setupMinimalBaselineRepo(t, RepoModeBaseline)
		cooperDir := filepath.Join(root, ".cooper")
		if err := os.WriteFile(filepath.Join(cooperDir, "tracks.md"), []byte("# Tracks\n"), 0644); err != nil {
			t.Fatalf("failed writing tracks.md: %v", err)
		}

		errs := ValidateBaselineCleanliness(cooperDir)
		if len(errs) != 1 || errs[0].Rule != "baseline/no-tracks-registry" {
			t.Fatalf("expected baseline/no-tracks-registry error, got: %+v", errs)
		}
	})

	t.Run("flags archive directory in baseline mode", func(t *testing.T) {
		root := setupMinimalBaselineRepo(t, RepoModeBaseline)
		cooperDir := filepath.Join(root, ".cooper")
		if err := os.MkdirAll(filepath.Join(cooperDir, "archive"), 0755); err != nil {
			t.Fatalf("failed creating archive dir: %v", err)
		}

		errs := ValidateBaselineCleanliness(cooperDir)
		if len(errs) != 1 || errs[0].Rule != "baseline/no-archive-dir" {
			t.Fatalf("expected baseline/no-archive-dir error, got: %+v", errs)
		}
	})
}

func TestValidateRepository_ModeAware(t *testing.T) {
	t.Run("baseline mode passes without tracks.md even with an active track on branch", func(t *testing.T) {
		root := setupMinimalBaselineRepo(t, RepoModeBaseline)
		trackDir := filepath.Join(root, ".cooper", "active", "my-track")
		if err := os.MkdirAll(trackDir, 0755); err != nil {
			t.Fatalf("failed creating active track dir: %v", err)
		}
		meta := `{"track_id":"my-track","type":"feature","status":"new","created_at":"2026-12-15T00:00:00Z"}`
		if err := os.WriteFile(filepath.Join(trackDir, "metadata.json"), []byte(meta), 0644); err != nil {
			t.Fatalf("failed writing metadata.json: %v", err)
		}

		errs, err := ValidateRepository(root)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors in baseline mode without tracks.md, got: %+v", errs)
		}
	})

	t.Run("baseline mode fails if tracks.md or archive exist", func(t *testing.T) {
		root := setupMinimalBaselineRepo(t, RepoModeBaseline)
		cooperDir := filepath.Join(root, ".cooper")
		if err := os.WriteFile(filepath.Join(cooperDir, "tracks.md"), []byte("# Tracks\n"), 0644); err != nil {
			t.Fatalf("failed writing tracks.md: %v", err)
		}
		if err := os.MkdirAll(filepath.Join(cooperDir, "archive"), 0755); err != nil {
			t.Fatalf("failed creating archive dir: %v", err)
		}

		errs, err := ValidateRepository(root)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(errs) != 2 {
			t.Fatalf("expected 2 baseline cleanliness errors, got: %+v", errs)
		}
	})

	t.Run("full mode enforces tracks.md parity", func(t *testing.T) {
		root := setupMinimalBaselineRepo(t, RepoModeFull)
		errs, err := ValidateRepository(root)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(errs) == 0 || errs[0].Rule != "registry/tracks-file" {
			t.Fatalf("expected registry/tracks-file error in full mode without tracks.md, got: %+v", errs)
		}
	})

	t.Run("invalid config.json surfaces validation error", func(t *testing.T) {
		root := setupMinimalBaselineRepo(t, "")
		if err := os.WriteFile(filepath.Join(root, ".cooper", "config.json"), []byte(`{"mode":"bogus"}`), 0644); err != nil {
			t.Fatalf("failed writing config.json: %v", err)
		}
		errs, err := ValidateRepository(root)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(errs) == 0 || errs[0].Rule != "config/mode-valid" {
			t.Fatalf("expected config/mode-valid error, got: %+v", errs)
		}
	})
}
