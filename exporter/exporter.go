package exporter

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"skills-repository/registry"
	"skills-repository/types"
)

// skillsHome returns the base directory for skills storage.
func skillsHome() string {
	if h := os.Getenv("SKILLS_HOME"); h != "" {
		return h
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".skills"
	}
	return filepath.Join(home, ".skills")
}

// skillDir returns the directory for a specific skill by ID.
func skillDir(id string) string {
	return filepath.Join(skillsHome(), "skills", id)
}

// Export copies the files of a skill (excluding skill.json) to targetDir.
// It returns an ExportResult containing copied files and any conflicts detected.
// Conflicts are files that already exist in targetDir; they are NOT overwritten —
// the caller (CLI layer) decides how to handle them.
// After a successful copy, usageCount is incremented and the registry is updated.
func Export(skillID, targetDir string) (types.ExportResult, error) {
	result := types.ExportResult{
		SkillID:   skillID,
		TargetDir: targetDir,
	}

	// Load registry to find the skill
	index, _, err := registry.Load()
	if err != nil {
		return result, fmt.Errorf("loading registry: %w", err)
	}

	skillIdx := -1
	for i, s := range index.Skills {
		if s.ID == skillID {
			skillIdx = i
			break
		}
	}
	if skillIdx == -1 {
		return result, &types.SkillNotFoundError{ID: skillID}
	}

	src := skillDir(skillID)

	// Ensure target directory exists
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return result, fmt.Errorf("creating target directory: %w", err)
	}

	// Walk the skill directory and collect files to copy (skip skill.json)
	entries, err := os.ReadDir(src)
	if err != nil {
		return result, fmt.Errorf("reading skill directory: %w", err)
	}

	var toCopy []string
	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "skill.json" {
			continue
		}
		toCopy = append(toCopy, entry.Name())
	}

	// Detect conflicts
	for _, name := range toCopy {
		dest := filepath.Join(targetDir, name)
		if _, err := os.Stat(dest); err == nil {
			result.ConflictFiles = append(result.ConflictFiles, name)
		}
	}

	// Copy non-conflicting files
	for _, name := range toCopy {
		isConflict := false
		for _, c := range result.ConflictFiles {
			if c == name {
				isConflict = true
				break
			}
		}
		if isConflict {
			continue
		}

		if err := copyFile(filepath.Join(src, name), filepath.Join(targetDir, name)); err != nil {
			return result, fmt.Errorf("copying %s: %w", name, err)
		}
		result.CopiedFiles = append(result.CopiedFiles, name)
	}

	// Increment usageCount and persist
	index.Skills[skillIdx].UsageCount++
	index.Skills[skillIdx].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := registry.Save(index); err != nil {
		return result, fmt.Errorf("saving registry: %w", err)
	}

	return result, nil
}

// Archive creates a zip file of the entire skills home directory at outputPath.
func Archive(outputPath string) error {
	src := skillsHome()

	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("creating archive file: %w", err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	defer zw.Close()

	err = filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		// Compute relative path inside the zip
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		w, err := zw.Create(rel)
		if err != nil {
			return fmt.Errorf("creating zip entry %s: %w", rel, err)
		}

		r, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("opening %s: %w", path, err)
		}
		defer r.Close()

		if _, err := io.Copy(w, r); err != nil {
			return fmt.Errorf("writing %s to archive: %w", rel, err)
		}
		return nil
	})

	return err
}

// copyFile copies a single file from src to dst.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
