package manager

import (
	"testing"

	"pgregory.net/rapid"

	"skills-repository/types"
)

// genValidMeta generates a random SkillMeta with all required fields populated.
func genValidMeta(t *rapid.T) types.SkillMeta {
	nonEmpty := rapid.StringMatching(`[A-Za-z][A-Za-z0-9 _-]{0,19}`)
	tag := rapid.StringMatching(`[a-z][a-z0-9-]{0,9}`)
	category := rapid.StringMatching(`[a-z]+(/[a-z]+)?`)

	return types.SkillMeta{
		Title:         nonEmpty.Draw(t, "title"),
		Description:   nonEmpty.Draw(t, "description"),
		Category:      category.Draw(t, "category"),
		Tags:          rapid.SliceOfN(tag, 0, 5).Draw(t, "tags"),
		Compatibility: rapid.SliceOfN(rapid.StringMatching(`[a-z]+>=\d+\.\d+`), 0, 3).Draw(t, "compat"),
		Rating:        float64(rapid.IntRange(1, 5).Draw(t, "rating")),
	}
}

// TestAddThenRetrieveRoundTrip is the property test for Property 1.
// Feature: skills-repository, Property 1: Add then retrieve round trip
// Validates: Requirements 1.1, 1.3, 6.1
func TestAddThenRetrieveRoundTrip(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)

		input := genValidMeta(rt)
		added, err := AddSkill(input)
		if err != nil {
			rt.Fatalf("AddSkill failed: %v", err)
		}

		got, err := GetSkill(added.ID)
		if err != nil {
			rt.Fatalf("GetSkill failed: %v", err)
		}

		if got.ID != added.ID {
			rt.Fatalf("ID mismatch: got %q want %q", got.ID, added.ID)
		}
		if got.Title != input.Title {
			rt.Fatalf("Title mismatch: got %q want %q", got.Title, input.Title)
		}
		if got.Description != input.Description {
			rt.Fatalf("Description mismatch: got %q want %q", got.Description, input.Description)
		}
		if got.Category != input.Category {
			rt.Fatalf("Category mismatch: got %q want %q", got.Category, input.Category)
		}
		if got.Version != "1.0.0" {
			rt.Fatalf("Version should be 1.0.0, got %q", got.Version)
		}
		if got.CreatedAt == "" || got.UpdatedAt == "" {
			rt.Fatalf("timestamps not set: createdAt=%q updatedAt=%q", got.CreatedAt, got.UpdatedAt)
		}
	})
}

// TestInvalidInputRejection is the property test for Property 10.
// Feature: skills-repository, Property 10: Invalid input rejection
// Validates: Requirements 1.3
func TestInvalidInputRejection(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)

		// Pick which required field to blank out
		field := rapid.IntRange(0, 2).Draw(rt, "missingField")

		meta := types.SkillMeta{
			Title:       "Valid Title",
			Category:    "backend",
			Description: "Valid description",
		}

		switch field {
		case 0:
			meta.Title = rapid.StringMatching(`\s*`).Draw(rt, "blankTitle")
		case 1:
			meta.Category = rapid.StringMatching(`\s*`).Draw(rt, "blankCategory")
		case 2:
			meta.Description = rapid.StringMatching(`\s*`).Draw(rt, "blankDescription")
		}

		_, err := AddSkill(meta)
		if err == nil {
			rt.Fatalf("expected error for missing required field (case %d), got nil", field)
		}
	})
}

// TestVersionIncrementsOnUpdate is the property test for Property 7.
// Feature: skills-repository, Property 7: Version increments on update
// Validates: Requirements 4.2
func TestVersionIncrementsOnUpdate(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)

		// Add a skill first
		input := genValidMeta(rt)
		added, err := AddSkill(input)
		if err != nil {
			rt.Fatalf("AddSkill failed: %v", err)
		}

		beforeVersion := added.Version

		// Update with a new description
		updated, err := UpdateSkill(added.ID, types.SkillMeta{
			Description: "Updated description for property test",
		})
		if err != nil {
			rt.Fatalf("UpdateSkill failed: %v", err)
		}

		// Version must be strictly greater (patch incremented)
		if !versionGreater(updated.Version, beforeVersion) {
			rt.Fatalf("version did not increase: before=%q after=%q", beforeVersion, updated.Version)
		}
	})
}

// TestDeleteRemovesFromRegistry is the property test for Property 5.
// Feature: skills-repository, Property 5: Delete removes from registry
// Validates: Requirements 5.3
func TestDeleteRemovesFromRegistry(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)

		input := genValidMeta(rt)
		added, err := AddSkill(input)
		if err != nil {
			rt.Fatalf("AddSkill failed: %v", err)
		}

		if err := DeleteSkill(added.ID); err != nil {
			rt.Fatalf("DeleteSkill failed: %v", err)
		}

		_, err = GetSkill(added.ID)
		if err == nil {
			rt.Fatalf("expected SkillNotFoundError after delete, got nil")
		}
		if _, ok := err.(*types.SkillNotFoundError); !ok {
			rt.Fatalf("expected SkillNotFoundError, got %T: %v", err, err)
		}
	})
}

// versionGreater returns true if version a is strictly greater than b (semver patch comparison).
func versionGreater(a, b string) bool {
	aParts := splitVersion(a)
	bParts := splitVersion(b)
	if len(aParts) != 3 || len(bParts) != 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		if aParts[i] > bParts[i] {
			return true
		}
		if aParts[i] < bParts[i] {
			return false
		}
	}
	return false
}

func splitVersion(v string) []int {
	parts := make([]int, 0, 3)
	n := 0
	for _, c := range v + "." {
		if c == '.' {
			parts = append(parts, n)
			n = 0
		} else if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return parts
}
