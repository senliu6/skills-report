package main

import (
	"embed"
	"io/fs"

	"skills-repository/cmd"
)

//go:embed web/dist
var staticFiles embed.FS

func main() {
	// Sub-filesystem rooted at web/dist so handlers see files directly.
	distFS, err := fs.Sub(staticFiles, "web/dist")
	if err != nil {
		panic(err)
	}
	cmd.Execute(distFS)
}
