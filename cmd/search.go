package cmd

import (
	"fmt"
	"os"
	"strings"

	"skills-repository/registry"
	"skills-repository/search"
	"skills-repository/types"
)

func runSearch(args []string) {
	fs := newFlagSet("search")
	keyword := fs.String("keyword", "", "Keyword to search in title, description, and tags")
	category := fs.String("category", "", "Category prefix filter, e.g. frontend")
	tagsStr := fs.String("tags", "", "Comma-separated tags (AND logic)")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: skills search [--keyword <kw>] [--category <cat>] [--tags <t1,t2>]\n\n")
		fs.PrintDefaults()
	}

	parseFlags(fs, args)

	query := types.SearchQuery{
		Keyword:  strings.TrimSpace(*keyword),
		Category: strings.TrimSpace(*category),
	}
	if *tagsStr != "" {
		query.Tags = splitTrimmed(*tagsStr)
	}

	index, warnings, err := registry.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading registry: %v\n", err)
		os.Exit(1)
	}
	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", w)
	}

	results := search.Search(index, query)

	if len(results) == 0 {
		fmt.Println("No skills found matching the given filters.")
		return
	}

	printTable(results)
}

// printTable renders skills as a simple ASCII table.
func printTable(skills []types.SkillMeta) {
	// Column widths
	const (
		idW       = 36
		titleW    = 30
		categoryW = 20
		tagsW     = 25
		ratingW   = 6
	)

	header := fmt.Sprintf("%-*s  %-*s  %-*s  %-*s  %*s",
		idW, "ID",
		titleW, "TITLE",
		categoryW, "CATEGORY",
		tagsW, "TAGS",
		ratingW, "RATING",
	)
	sep := strings.Repeat("-", len(header))

	fmt.Println(header)
	fmt.Println(sep)

	for _, s := range skills {
		tags := strings.Join(s.Tags, ",")
		rating := fmt.Sprintf("%.1f", s.Rating)
		fmt.Printf("%-*s  %-*s  %-*s  %-*s  %*s\n",
			idW, truncate(s.ID, idW),
			titleW, truncate(s.Title, titleW),
			categoryW, truncate(s.Category, categoryW),
			tagsW, truncate(tags, tagsW),
			ratingW, rating,
		)
	}
	fmt.Printf("\n%d skill(s) found.\n", len(skills))
}

// truncate shortens a string to maxLen, appending "…" if needed.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return "…"
	}
	return s[:maxLen-1] + "…"
}
