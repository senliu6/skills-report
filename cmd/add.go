package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"skills-repository/manager"
	"skills-repository/types"
)

func runAdd(args []string) {
	fs := newFlagSet("add")
	title := fs.String("title", "", "Skill title (required)")
	category := fs.String("category", "", "Category path, e.g. frontend/react (required)")
	description := fs.String("description", "", "Description of the skill (required)")
	tagsStr := fs.String("tags", "", "Comma-separated tags, e.g. hook,performance")
	compatStr := fs.String("compatibility", "", "Comma-separated compatibility strings, e.g. node>=18,react>=17")
	ratingStr := fs.String("rating", "0", "Quality rating 1-5 (optional)")
	filesStr := fs.String("file", "", "Comma-separated file paths to attach to the skill")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: skills add --title <title> --category <cat> --description <desc> [flags]\n\n")
		fs.PrintDefaults()
	}

	parseFlags(fs, args)

	// Build metadata
	meta := types.SkillMeta{}
	meta.Title = strings.TrimSpace(*title)
	meta.Category = strings.TrimSpace(*category)
	meta.Description = strings.TrimSpace(*description)

	if *tagsStr != "" {
		meta.Tags = splitTrimmed(*tagsStr)
	}
	if *compatStr != "" {
		meta.Compatibility = splitTrimmed(*compatStr)
	}
	if r, err := strconv.ParseFloat(*ratingStr, 64); err == nil && r > 0 {
		meta.Rating = r
	}

	// Add the skill
	created, err := manager.AddSkill(meta)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Attach extra files if provided
	if *filesStr != "" {
		filePaths := splitTrimmed(*filesStr)
		if copyErr := attachFiles(created.ID, filePaths); copyErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not attach some files: %v\n", copyErr)
		}
	}

	fmt.Printf("Skill added successfully.\n")
	fmt.Printf("  ID:       %s\n", created.ID)
	fmt.Printf("  Title:    %s\n", created.Title)
	fmt.Printf("  Category: %s\n", created.Category)
	fmt.Printf("  Version:  %s\n", created.Version)
}

// attachFiles copies the given source files into the skill's storage directory.
func attachFiles(skillID string, paths []string) error {
	skillsHome := skillsHomeDir()
	destDir := filepath.Join(skillsHome, "skills", skillID)

	for _, src := range paths {
		src = strings.TrimSpace(src)
		if src == "" {
			continue
		}
		name := filepath.Base(src)
		dst := filepath.Join(destDir, name)
		if err := copyFilePath(src, dst); err != nil {
			return fmt.Errorf("copying %s: %w", src, err)
		}
	}
	return nil
}

// copyFilePath copies a file from src to dst.
func copyFilePath(src, dst string) error {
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

// skillsHomeDir returns the base skills home directory.
func skillsHomeDir() string {
	if h := os.Getenv("SKILLS_HOME"); h != "" {
		return h
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".skills"
	}
	return filepath.Join(home, ".skills")
}

// splitTrimmed splits a comma-separated string and trims whitespace from each part.
func splitTrimmed(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
