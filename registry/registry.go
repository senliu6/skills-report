package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"skills-repository/types"
)

// defaultSkillsHome returns the base directory for skills storage.
// It respects the SKILLS_HOME environment variable, falling back to ~/.skills.
func defaultSkillsHome() string {
	if h := os.Getenv("SKILLS_HOME"); h != "" {
		return h
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".skills"
	}
	return filepath.Join(home, ".skills")
}

// registryPath returns the full path to registry.json.
func registryPath() string {
	return filepath.Join(defaultSkillsHome(), "registry.json")
}

// Load reads registry.json and returns the SkillIndex.
// If the file does not exist, an empty SkillIndex is returned.
// If individual skill entries are invalid, they are skipped and warnings are collected.
func Load() (*types.SkillIndex, []string, error) {
	path := registryPath()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist yet — return an empty registry
			return &types.SkillIndex{Version: "1", Skills: []types.SkillMeta{}}, nil, nil
		}
		return nil, nil, fmt.Errorf("reading registry: %w", err)
	}

	// First, unmarshal into a raw structure so we can handle per-entry errors
	var raw struct {
		Version string            `json:"version"`
		Skills  []json.RawMessage `json:"skills"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, fmt.Errorf("parsing registry JSON: %w", err)
	}

	index := &types.SkillIndex{
		Version: raw.Version,
		Skills:  make([]types.SkillMeta, 0, len(raw.Skills)),
	}

	var warnings []string
	for i, rawSkill := range raw.Skills {
		var skill types.SkillMeta
		if err := json.Unmarshal(rawSkill, &skill); err != nil {
			warnings = append(warnings, fmt.Sprintf("skipping entry %d: %v", i, err))
			continue
		}
		index.Skills = append(index.Skills, skill)
	}

	return index, warnings, nil
}

// Save serializes the SkillIndex and writes it to registry.json.
// The parent directory is created if it does not exist.
func Save(index *types.SkillIndex) error {
	path := registryPath()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating registry directory: %w", err)
	}

	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return fmt.Errorf("serializing registry: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing registry: %w", err)
	}

	return nil
}
