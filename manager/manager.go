package manager

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"skills-repository/registry"
	"skills-repository/types"
)

// skillsDir returns the path to the skills storage directory.
func skillsDir() string {
	if h := os.Getenv("SKILLS_HOME"); h != "" {
		return filepath.Join(h, "skills")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".skills", "skills")
	}
	return filepath.Join(home, ".skills", "skills")
}

// skillDir returns the directory for a specific skill by ID.
func skillDir(id string) string {
	return filepath.Join(skillsDir(), id)
}

// AddSkill validates required fields, creates the skill directory, writes skill.json,
// and updates the registry index. Sets createdAt, updatedAt, and version "1.0.0".
func AddSkill(meta types.SkillMeta) (types.SkillMeta, error) {
	// Validate required fields
	if strings.TrimSpace(meta.Title) == "" {
		return types.SkillMeta{}, fmt.Errorf("title is required")
	}
	if strings.TrimSpace(meta.Category) == "" {
		return types.SkillMeta{}, fmt.Errorf("category is required")
	}
	if strings.TrimSpace(meta.Description) == "" {
		return types.SkillMeta{}, fmt.Errorf("description is required")
	}

	// Generate UUID
	meta.ID = uuid.New().String()

	// Set timestamps and initial version
	now := time.Now().UTC().Format(time.RFC3339)
	meta.CreatedAt = now
	meta.UpdatedAt = now
	meta.Version = "1.0.0"

	// Initialize slices if nil
	if meta.Tags == nil {
		meta.Tags = []string{}
	}
	if meta.Compatibility == nil {
		meta.Compatibility = []string{}
	}
	if meta.Files == nil {
		meta.Files = []string{}
	}

	// Create skill directory
	dir := skillDir(meta.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return types.SkillMeta{}, fmt.Errorf("creating skill directory: %w", err)
	}

	// Write skill.json
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return types.SkillMeta{}, fmt.Errorf("serializing skill: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "skill.json"), data, 0o644); err != nil {
		return types.SkillMeta{}, fmt.Errorf("writing skill.json: %w", err)
	}

	// Update registry
	index, _, err := registry.Load()
	if err != nil {
		return types.SkillMeta{}, fmt.Errorf("loading registry: %w", err)
	}
	index.Skills = append(index.Skills, meta)
	if err := registry.Save(index); err != nil {
		return types.SkillMeta{}, fmt.Errorf("saving registry: %w", err)
	}

	return meta, nil
}

// GetSkill retrieves a skill by ID from the registry.
func GetSkill(id string) (types.SkillMeta, error) {
	index, _, err := registry.Load()
	if err != nil {
		return types.SkillMeta{}, fmt.Errorf("loading registry: %w", err)
	}
	for _, s := range index.Skills {
		if s.ID == id {
			return s, nil
		}
	}
	return types.SkillMeta{}, &types.SkillNotFoundError{ID: id}
}

// UpdateSkill updates the specified fields of an existing skill, increments the patch
// version, and updates the updatedAt timestamp.
func UpdateSkill(id string, updates types.SkillMeta) (types.SkillMeta, error) {
	index, _, err := registry.Load()
	if err != nil {
		return types.SkillMeta{}, fmt.Errorf("loading registry: %w", err)
	}

	idx := -1
	for i, s := range index.Skills {
		if s.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return types.SkillMeta{}, &types.SkillNotFoundError{ID: id}
	}

	existing := index.Skills[idx]

	// Apply non-zero updates
	if strings.TrimSpace(updates.Title) != "" {
		existing.Title = updates.Title
	}
	if strings.TrimSpace(updates.Description) != "" {
		existing.Description = updates.Description
	}
	if strings.TrimSpace(updates.Category) != "" {
		existing.Category = updates.Category
	}
	if updates.Tags != nil {
		existing.Tags = updates.Tags
	}
	if updates.Compatibility != nil {
		existing.Compatibility = updates.Compatibility
	}
	if updates.Rating != 0 {
		existing.Rating = updates.Rating
	}
	if updates.Files != nil {
		existing.Files = updates.Files
	}

	// Increment patch version
	newVersion, err := incrementPatch(existing.Version)
	if err != nil {
		return types.SkillMeta{}, fmt.Errorf("incrementing version: %w", err)
	}
	existing.Version = newVersion
	existing.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	index.Skills[idx] = existing

	// Persist skill.json
	dir := skillDir(id)
	data, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return types.SkillMeta{}, fmt.Errorf("serializing skill: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "skill.json"), data, 0o644); err != nil {
		return types.SkillMeta{}, fmt.Errorf("writing skill.json: %w", err)
	}

	if err := registry.Save(index); err != nil {
		return types.SkillMeta{}, fmt.Errorf("saving registry: %w", err)
	}

	return existing, nil
}

// DeleteSkill removes the skill directory and its registry entry.
// Returns SkillNotFoundError if the ID does not exist.
func DeleteSkill(id string) error {
	index, _, err := registry.Load()
	if err != nil {
		return fmt.Errorf("loading registry: %w", err)
	}

	idx := -1
	for i, s := range index.Skills {
		if s.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return &types.SkillNotFoundError{ID: id}
	}

	// Remove directory
	dir := skillDir(id)
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("removing skill directory: %w", err)
	}

	// Remove from index
	index.Skills = append(index.Skills[:idx], index.Skills[idx+1:]...)
	if err := registry.Save(index); err != nil {
		return fmt.Errorf("saving registry: %w", err)
	}

	return nil
}

// incrementPatch parses a semver string and increments the patch component.
func incrementPatch(version string) (string, error) {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid semver: %q", version)
	}
	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return "", fmt.Errorf("invalid patch in version %q: %w", version, err)
	}
	return fmt.Sprintf("%s.%s.%d", parts[0], parts[1], patch+1), nil
}
