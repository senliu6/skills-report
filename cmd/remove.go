package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"skills-repository/manager"
	"skills-repository/types"
)

func runRemove(args []string) {
	fs := newFlagSet("remove")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: skills remove <skill-id>\n\n")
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

	// Confirm before deleting
	fmt.Printf("Are you sure you want to remove skill %q? This cannot be undone. [y/N]: ", skillID)
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))

	if answer != "y" && answer != "yes" {
		fmt.Println("Aborted.")
		return
	}

	if err := manager.DeleteSkill(skillID); err != nil {
		if _, ok := err.(*types.SkillNotFoundError); ok {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Error removing skill: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Skill %q removed successfully.\n", skillID)
}
