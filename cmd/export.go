package cmd

import (
	"fmt"
	"os"

	"skills-repository/exporter"
)

func runExport(args []string) {
	fs := newFlagSet("export")
	output := fs.String("output", "skills-backup.zip", "Output path for the archive file")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: skills export [--output <path>]\n\n")
		fs.PrintDefaults()
	}

	parseFlags(fs, args)

	if err := exporter.Archive(*output); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating archive: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Repository exported to %s\n", *output)
}
