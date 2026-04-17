package registry

import (
	"os"
	"testing"

	"pgregory.net/rapid"

	"skills-repository/types"
)

// genSkillMeta builds a random SkillMeta using rapid generators.
func genSkillMeta(t *rapid.T) types.SkillMeta {
	genNonEmptyString := rapid.StringMatching(`[A-Za-z][A-Za-z0-9 _-]{0,19}`)
	genTag := rapid.StringMatching(`[a-z][a-z0-9-]{0,9}`)

	tags := rapid.SliceOfN(genTag, 0, 5).Draw(t, "tags")
	files := rapid.SliceOfN(rapid.StringMatching(`[a-z][a-z0-9_-]{0,9}\.(go|ts|md|json)`), 0, 4).Draw(t, "files")
	compat := rapid.SliceOfN(rapid.StringMatching(`[a-z]+>=\d+\.\d+`), 0, 3).Draw(t, "compat")

	return types.SkillMeta{
		ID:            rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, "id"),
		Title:         genNonEmptyString.Draw(t, "title"),
		Description:   genNonEmptyString.Draw(t, "description"),
		Category:      rapid.StringMatching(`[a-z]+(/[a-z]+)?`).Draw(t, "category"),
		Tags:          tags,
		Compatibility: compat,
		Rating:        float64(rapid.IntRange(1, 5).Draw(t, "rating")),
		UsageCount:    rapid.IntRange(0, 1000).Draw(t, "usageCount"),
		Version:       rapid.StringMatching(`\d+\.\d+\.\d+`).Draw(t, "version"),
		CreatedAt:     "2024-01-01T00:00:00Z",
		UpdatedAt:     "2024-01-02T00:00:00Z",
		Files:         files,
	}
}

// TestRegistrySerializationRoundTrip is the property test for Property 8.
// Feature: skills-repository, Property 8: Registry serialization round trip
// Validates: Requirements 6.1, 6.2
func TestRegistrySerializationRoundTrip(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		// Use a temp directory so tests don't touch ~/.skills
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)

		// Generate a random SkillIndex
		numSkills := rapid.IntRange(0, 20).Draw(rt, "numSkills")
		skills := make([]types.SkillMeta, numSkills)
		for i := range skills {
			skills[i] = genSkillMeta(rt)
		}
		original := &types.SkillIndex{
			Version: "1",
			Skills:  skills,
		}

		// Save then Load
		if err := Save(original); err != nil {
			rt.Fatalf("Save failed: %v", err)
		}

		loaded, warnings, err := Load()
		if err != nil {
			rt.Fatalf("Load failed: %v", err)
		}
		if len(warnings) > 0 {
			rt.Fatalf("unexpected warnings: %v", warnings)
		}

		// Verify equivalence
		if loaded.Version != original.Version {
			rt.Fatalf("version mismatch: got %q, want %q", loaded.Version, original.Version)
		}
		if len(loaded.Skills) != len(original.Skills) {
			rt.Fatalf("skill count mismatch: got %d, want %d", len(loaded.Skills), len(original.Skills))
		}
		for i, orig := range original.Skills {
			got := loaded.Skills[i]
			if got.ID != orig.ID || got.Title != orig.Title || got.Description != orig.Description ||
				got.Category != orig.Category || got.Version != orig.Version ||
				got.UsageCount != orig.UsageCount || got.Rating != orig.Rating {
				rt.Fatalf("skill[%d] mismatch:\n  got  %+v\n  want %+v", i, got, orig)
			}
		}
	})
}

// TestLoadEmptyRegistry verifies that Load returns an empty index when no file exists.
func TestLoadEmptyRegistry(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SKILLS_HOME", dir)

	index, warnings, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
	if index == nil || len(index.Skills) != 0 {
		t.Fatalf("expected empty index, got %+v", index)
	}
}

// TestLoadCorruptedRegistry verifies that corrupted entries are skipped with warnings (task 2.3).
func TestLoadCorruptedRegistry(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SKILLS_HOME", dir)

	// Write a registry with one valid and one invalid entry
	raw := `{
  "version": "1",
  "skills": [
    {"id":"aaa","title":"Good","description":"ok","category":"backend","tags":[],"compatibility":[],"rating":4,"usageCount":0,"version":"1.0.0","createdAt":"2024-01-01T00:00:00Z","updatedAt":"2024-01-01T00:00:00Z","files":[]},
    "this is not a valid skill object"
  ]
}`
	if err := os.WriteFile(registryPath(), []byte(raw), 0o644); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	index, warnings, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warnings) == 0 {
		t.Fatal("expected at least one warning for the invalid entry")
	}
	if len(index.Skills) != 1 {
		t.Fatalf("expected 1 valid skill, got %d", len(index.Skills))
	}
	if index.Skills[0].ID != "aaa" {
		t.Fatalf("unexpected skill id: %s", index.Skills[0].ID)
	}
}
