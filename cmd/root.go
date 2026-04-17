// Package cmd implements the skills CLI command interface.
// Commands: add, search, list, use, remove, export, serve
package cmd

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
)

// usage prints the top-level help message.
func usage() {
	fmt.Fprintf(os.Stderr, `skills - personal skills repository CLI

Usage:
  skills <command> [flags]

Commands:
  add      Add a new skill to the repository
  search   Search skills by keyword, category, or tags
  list     List all skills (optionally filtered by category)
  use      Export a skill's files to a target directory
  remove   Remove a skill from the repository
  export   Export the entire repository as a zip archive
  serve    Start the web UI server
  push     Push a skill file or directory to a remote server over LAN

Run 'skills <command> --help' for command-specific help.
`)
}

// Execute is the entry point called from main.
// staticFS is the embedded web/dist filesystem passed from main.go.
func Execute(staticFS fs.FS) {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	// Subcommand dispatch
	switch os.Args[1] {
	case "add":
		runAdd(os.Args[2:])
	case "search":
		runSearch(os.Args[2:])
	case "list":
		runList(os.Args[2:])
	case "use":
		runUse(os.Args[2:])
	case "remove":
		runRemove(os.Args[2:])
	case "export":
		runExport(os.Args[2:])
	case "serve":
		runServe(os.Args[2:], staticFS)
	case "push":
		runPush(os.Args[2:])
	case "--help", "-h", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %q\n\n", os.Args[1])
		usage()
		os.Exit(1)
	}
}

// newFlagSet creates a FlagSet that prints usage to stderr on error.
// --help / -h exits with code 0.
func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	return fs
}

// parseFlags parses args with fs; exits 0 on --help, 1 on other errors.
func parseFlags(fs *flag.FlagSet, args []string) {
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			os.Exit(0)
		}
		os.Exit(1)
	}
}
