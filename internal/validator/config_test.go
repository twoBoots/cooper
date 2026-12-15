package validator

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRepoConfig_ExplicitModes(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		wantMode string
	}{
		{
			name:     "explicit baseline",
			content:  `{"mode": "baseline"}`,
			wantMode: RepoModeBaseline,
		},
		{
			name:     "explicit full",
			content:  `{"mode": "full"}`,
			wantMode: RepoModeFull,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cooperDir := filepath.Join(t.TempDir(), ".cooper")
			if err := os.MkdirAll(cooperDir, 0755); err != nil {
				t.Fatalf("failed creating .cooper dir: %v", err)
			}
			if err := os.WriteFile(filepath.Join(cooperDir, "config.json"), []byte(tc.content), 0644); err != nil {
				t.Fatalf("failed writing config.json: %v", err)
			}

			mode, errs := LoadRepoConfig(cooperDir)
			if len(errs) != 0 {
				t.Fatalf("expected 0 errors, got: %+v", errs)
			}
			if mode != tc.wantMode {
				t.Errorf("expected mode %q, got %q", tc.wantMode, mode)
			}
		})
	}
}

func TestLoadRepoConfig_InvalidJSONAndUnsupportedMode(t *testing.T) {
	t.Run("invalid JSON", func(t *testing.T) {
		cooperDir := filepath.Join(t.TempDir(), ".cooper")
		if err := os.MkdirAll(cooperDir, 0755); err != nil {
			t.Fatalf("failed creating .cooper dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(cooperDir, "config.json"), []byte(`{invalid`), 0644); err != nil {
			t.Fatalf("failed writing config.json: %v", err)
		}

		_, errs := LoadRepoConfig(cooperDir)
		if len(errs) == 0 {
			t.Fatal("expected validation error for invalid JSON, got 0")
		}
		if errs[0].Rule != "config/json-syntax" {
			t.Errorf("expected rule config/json-syntax, got %q", errs[0].Rule)
		}
	})

	t.Run("unsupported mode", func(t *testing.T) {
		cooperDir := filepath.Join(t.TempDir(), ".cooper")
		if err := os.MkdirAll(cooperDir, 0755); err != nil {
			t.Fatalf("failed creating .cooper dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(cooperDir, "config.json"), []byte(`{"mode": "minimal"}`), 0644); err != nil {
			t.Fatalf("failed writing config.json: %v", err)
		}

		_, errs := LoadRepoConfig(cooperDir)
		if len(errs) == 0 {
			t.Fatal("expected validation error for unsupported mode, got 0")
		}
		if errs[0].Rule != "config/mode-valid" {
			t.Errorf("expected rule config/mode-valid, got %q", errs[0].Rule)
		}
	})
}

func TestLoadRepoConfig_AbsentConfigInference(t *testing.T) {
	t.Run("infers full when tracks.md exists", func(t *testing.T) {
		cooperDir := filepath.Join(t.TempDir(), ".cooper")
		if err := os.MkdirAll(cooperDir, 0755); err != nil {
			t.Fatalf("failed creating .cooper dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(cooperDir, "tracks.md"), []byte("# Tracks\n"), 0644); err != nil {
			t.Fatalf("failed writing tracks.md: %v", err)
		}

		mode, errs := LoadRepoConfig(cooperDir)
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors, got: %+v", errs)
		}
		if mode != RepoModeFull {
			t.Errorf("expected inferred mode %q, got %q", RepoModeFull, mode)
		}
	})

	t.Run("infers full when archive directory exists", func(t *testing.T) {
		cooperDir := filepath.Join(t.TempDir(), ".cooper")
		if err := os.MkdirAll(filepath.Join(cooperDir, "archive"), 0755); err != nil {
			t.Fatalf("failed creating archive dir: %v", err)
		}

		mode, errs := LoadRepoConfig(cooperDir)
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors, got: %+v", errs)
		}
		if mode != RepoModeFull {
			t.Errorf("expected inferred mode %q, got %q", RepoModeFull, mode)
		}
	})

	t.Run("defaults to baseline when neither tracks.md nor archive exists", func(t *testing.T) {
		cooperDir := filepath.Join(t.TempDir(), ".cooper")
		if err := os.MkdirAll(cooperDir, 0755); err != nil {
			t.Fatalf("failed creating .cooper dir: %v", err)
		}

		mode, errs := LoadRepoConfig(cooperDir)
		if len(errs) != 0 {
			t.Fatalf("expected 0 errors, got: %+v", errs)
		}
		if mode != RepoModeBaseline {
			t.Errorf("expected default mode %q, got %q", RepoModeBaseline, mode)
		}
	})
}
