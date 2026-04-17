package cmd

import (
	"fmt"
	"os"
	"strings"

	"skills-repository/registry"
	"skills-repository/search"
	"skills-repository/types"
)

func runList(args []string) {
	fs := newFlagSet("list")
	category := fs.String("category", "", "Filter by category prefix")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: skills list [--category <cat>]\n\n")
		fs.PrintDefaults()
	}

	parseFlags(fs, args)

	index, warnings, err := registry.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading registry: %v\n", err)
		os.Exit(1)
	}
	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", w)
	}

	query := types.SearchQuery{
		Category: strings.TrimSpace(*category),
	}

	results := search.Search(index, query)

	if len(results) == 0 {
		fmt.Println("No skills found.")
		return
	}

	printTable(results)
}
