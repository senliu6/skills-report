package exporter

import (
	"os"
	"path/filepath"
	"testing"

	"pgregory.net/rapid"

	"skills-repository/manager"
	"skills-repository/types"
)

// genValidMeta generates a random SkillMeta with all required fields populated.
func genValidMeta(t *rapid.T) types.SkillMeta {
	nonEmpty := rapid.StringMatching(`[A-Za-z][A-Za-z0-9 _-]{0,19}`)
	tag := rapid.StringMatching(`[a-z][a-z0-9-]{0,9}`)
	category := rapid.StringMatching(`[a-z]+(/[a-z]+)?`)

	return types.SkillMeta{
		Title:       nonEmpty.Draw(t, "title"),
		Description: nonEmpty.Draw(t, "description"),
		Category:    category.Draw(t, "category"),
		Tags:        rapid.SliceOfN(tag, 0, 5).Draw(t, "tags"),
		Rating:      float64(rapid.IntRange(1, 5).Draw(t, "rating")),
	}
}

// TestUsageCountMonotonicallyIncreases is the property test for Property 6.
// Feature: skills-repository, Property 6: Usage count monotonically increases
// Validates: Requirements 4.1
func TestUsageCountMonotonicallyIncreases(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)

		// Add a skill
		meta := genValidMeta(rt)
		added, err := manager.AddSkill(meta)
		if err != nil {
			rt.Fatalf("AddSkill failed: %v", err)
		}

		// Create a dummy file in the skill directory so there's something to export
		skillSrcDir := filepath.Join(dir, "skills", added.ID)
		dummyFile := filepath.Join(skillSrcDir, "README.md")
		if err := os.WriteFile(dummyFile, []byte("# skill"), 0o644); err != nil {
			rt.Fatalf("writing dummy file: %v", err)
		}

		// Export multiple times and verify usageCount strictly increases each time
		exportCount := rapid.IntRange(1, 5).Draw(rt, "exportCount")
		prevCount := added.UsageCount

		for i := 0; i < exportCount; i++ {
			targetDir := t.TempDir()
			_, err := Export(added.ID, targetDir)
			if err != nil {
				rt.Fatalf("Export %d failed: %v", i+1, err)
			}

			// Re-read from registry to get updated usageCount
			got, err := manager.GetSkill(added.ID)
			if err != nil {
				rt.Fatalf("GetSkill after export %d failed: %v", i+1, err)
			}

			if got.UsageCount <= prevCount {
				rt.Fatalf("usageCount did not increase after export %d: before=%d after=%d",
					i+1, prevCount, got.UsageCount)
			}
			prevCount = got.UsageCount
		}
	})
}

// TestExportConflictDetection verifies that conflicting files are reported and not overwritten.
func TestExportConflictDetection(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SKILLS_HOME", dir)

	meta := types.SkillMeta{
		Title:       "Conflict Test",
		Description: "Testing conflict detection",
		Category:    "test",
	}
	added, err := manager.AddSkill(meta)
	if err != nil {
		t.Fatalf("AddSkill failed: %v", err)
	}

	// Write a file into the skill directory
	skillSrcDir := filepath.Join(dir, "skills", added.ID)
	if err := os.WriteFile(filepath.Join(skillSrcDir, "config.yaml"), []byte("key: value"), 0o644); err != nil {
		t.Fatalf("writing skill file: %v", err)
	}

	// Pre-create the same file in the target directory
	targetDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(targetDir, "config.yaml"), []byte("existing"), 0o644); err != nil {
		t.Fatalf("writing existing file: %v", err)
	}

	result, err := Export(added.ID, targetDir)
	if err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	if len(result.ConflictFiles) != 1 || result.ConflictFiles[0] != "config.yaml" {
		t.Fatalf("expected conflict on config.yaml, got: %v", result.ConflictFiles)
	}

	// The existing file must NOT be overwritten
	content, _ := os.ReadFile(filepath.Join(targetDir, "config.yaml"))
	if string(content) != "existing" {
		t.Fatalf("conflict file was overwritten, expected 'existing' got %q", string(content))
	}
}

// TestArchiveCreatesZip verifies that Archive produces a non-empty zip file.
func TestArchiveCreatesZip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SKILLS_HOME", dir)

	// Add a skill so there's something to archive
	meta := types.SkillMeta{
		Title:       "Archive Test",
		Description: "Testing archive",
		Category:    "test",
	}
	if _, err := manager.AddSkill(meta); err != nil {
		t.Fatalf("AddSkill failed: %v", err)
	}

	outputZip := filepath.Join(t.TempDir(), "backup.zip")
	if err := Archive(outputZip); err != nil {
		t.Fatalf("Archive failed: %v", err)
	}

	info, err := os.Stat(outputZip)
	if err != nil {
		t.Fatalf("zip file not created: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("zip file is empty")
	}
}
