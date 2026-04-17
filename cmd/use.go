package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"skills-repository/exporter"
)

func runUse(args []string) {
	fs := newFlagSet("use")
	target := fs.String("target", ".", "Target directory to export skill files into")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: skills use <skill-id> [--target <dir>]\n\n")
		fs.PrintDefaults()
	}

	parseFlags(fs, args)

	remaining := fs.Args()
	if len(remaining) == 0 {
		fmt.Fprintln(os.Stderr, "Error: skill-id is required")
		fs.Usage()
		os.Exit(1)
	}
	skillID := remaining[0]

	result, err := exporter.Export(skillID, *target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Handle conflicts: prompt user for each conflicting file
	if len(result.ConflictFiles) > 0 {
		fmt.Printf("The following files already exist in %s:\n", *target)
		for _, f := range result.ConflictFiles {
			fmt.Printf("  - %s\n", f)
		}
		fmt.Print("Overwrite conflicting files? [y/N]: ")

		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))

		if answer == "y" || answer == "yes" {
			// Re-export with force: copy conflicting files manually
			for _, name := range result.ConflictFiles {
				src := skillFileDir(skillID, name)
				dst := fmt.Sprintf("%s/%s", *target, name)
				if copyErr := copyFilePath(src, dst); copyErr != nil {
					fmt.Fprintf(os.Stderr, "Warning: could not overwrite %s: %v\n", name, copyErr)
				} else {
					result.CopiedFiles = append(result.CopiedFiles, name)
					fmt.Printf("  Overwritten: %s\n", name)
				}
			}
		} else {
			fmt.Println("Conflicting files were skipped.")
		}
	}

	if len(result.CopiedFiles) == 0 {
		fmt.Println("No files were exported.")
	} else {
		fmt.Printf("Exported %d file(s) to %s:\n", len(result.CopiedFiles), *target)
		for _, f := range result.CopiedFiles {
			fmt.Printf("  - %s\n", f)
		}
	}
}

// skillFileDir returns the path to a specific file inside a skill's directory.
func skillFileDir(skillID, filename string) string {
	return fmt.Sprintf("%s/skills/%s/%s", skillsHomeDir(), skillID, filename)
}
