package validator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// RepoModeBaseline keeps only baseline definitions and living specs on main.
	RepoModeBaseline = "baseline"
	// RepoModeFull retains .cooper/archive/ and .cooper/tracks.md on main.
	RepoModeFull = "full"
)

// RepoConfig represents the schema for .cooper/config.json.
type RepoConfig struct {
	Mode string `json:"mode"`
}

// LoadRepoConfig resolves the repository mode from .cooper/config.json.
// When config.json is absent, it infers "full" if tracks.md or archive/ exist,
// and defaults to "baseline" otherwise.
func LoadRepoConfig(cooperDir string) (string, []ValidationError) {
	configPath := filepath.Join(cooperDir, "config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return inferRepoMode(cooperDir), nil
		}
		return RepoModeBaseline, []ValidationError{{
			File:    configPath,
			Line:    1,
			Message: fmt.Sprintf("Failed to read repository config: %v", err),
			Rule:    "config/read-error",
		}}
	}

	var cfg RepoConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", []ValidationError{{
			File:    configPath,
			Line:    1,
			Message: fmt.Sprintf("Invalid JSON syntax: %v", err),
			Rule:    "config/json-syntax",
		}}
	}

	switch cfg.Mode {
	case RepoModeBaseline, RepoModeFull:
		return cfg.Mode, nil
	default:
		return "", []ValidationError{{
			File:    configPath,
			Line:    1,
			Message: fmt.Sprintf("Invalid repository mode %q. Expected %q or %q", cfg.Mode, RepoModeBaseline, RepoModeFull),
			Rule:    "config/mode-valid",
		}}
	}
}

func inferRepoMode(cooperDir string) string {
	if _, err := os.Stat(filepath.Join(cooperDir, "tracks.md")); err == nil {
		return RepoModeFull
	}
	if info, err := os.Stat(filepath.Join(cooperDir, "archive")); err == nil && info.IsDir() {
		return RepoModeFull
	}
	return RepoModeBaseline
}

// ValidateBaselineCleanliness checks that baseline mode repositories do not
// carry .cooper/tracks.md or .cooper/archive/ artefacts.
func ValidateBaselineCleanliness(cooperDir string) []ValidationError {
	var errs []ValidationError

	tracksPath := filepath.Join(cooperDir, "tracks.md")
	if _, err := os.Stat(tracksPath); err == nil {
		errs = append(errs, ValidationError{
			File:    tracksPath,
			Line:    1,
			Message: "tracks.md is not permitted in baseline mode (remove it or switch .cooper/config.json to full mode)",
			Rule:    "baseline/no-tracks-registry",
		})
	}

	archivePath := filepath.Join(cooperDir, "archive")
	if info, err := os.Stat(archivePath); err == nil && info.IsDir() {
		errs = append(errs, ValidationError{
			File:    archivePath,
			Line:    1,
			Message: ".cooper/archive/ is not permitted in baseline mode (remove it or switch .cooper/config.json to full mode)",
			Rule:    "baseline/no-archive-dir",
		})
	}

	return errs
}
