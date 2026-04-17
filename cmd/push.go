package cmd

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func runPush(args []string) {
	fset := newFlagSet("push")
	to := fset.String("to", "", "Target server address, e.g. http://192.168.1.10:8080 (required)")
	fset.Usage = func() {
		fmt.Fprintf(os.Stderr, `Usage: skills push --to <server> <file-or-dir>

Push a skill file or directory to a remote skills server over LAN.

Arguments:
  <file-or-dir>   Path to a .zip / .tar.gz / .md file, or a directory
                  (directories are automatically zipped before upload)

Flags:
`)
		fset.PrintDefaults()
		fmt.Fprintf(os.Stderr, `
Examples:
  skills push --to http://192.168.1.10:8080 ./my-skill.zip
  skills push --to http://192.168.1.10:8080 ./my-skill/
`)
	}
	parseFlags(fset, args)

	if *to == "" {
		fmt.Fprintln(os.Stderr, "Error: --to is required")
		fset.Usage()
		os.Exit(1)
	}
	if fset.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "Error: missing <file-or-dir> argument")
		fset.Usage()
		os.Exit(1)
	}

	target := fset.Arg(0)
	server := strings.TrimRight(*to, "/")

	// Resolve file to upload
	filename, data, err := resolveUpload(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Pushing %q to %s ...\n", filename, server)

	if err := uploadToServer(server, filename, data); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Done.")
}

// resolveUpload returns the filename and bytes to upload.
// If path is a directory, it is zipped in memory first.
func resolveUpload(path string) (string, []byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", nil, fmt.Errorf("cannot access %q: %w", path, err)
	}

	if info.IsDir() {
		return zipDir(path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", nil, fmt.Errorf("reading file: %w", err)
	}
	return filepath.Base(path), data, nil
}

// zipDir zips the contents of dir into memory and returns the archive bytes.
func zipDir(dir string) (string, []byte, error) {
	dir = filepath.Clean(dir)
	name := filepath.Base(dir) + ".zip"

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		fw, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(fw, f)
		return err
	})
	if err != nil {
		return "", nil, fmt.Errorf("zipping directory: %w", err)
	}
	if err := zw.Close(); err != nil {
		return "", nil, err
	}
	return name, buf.Bytes(), nil
}

// uploadToServer posts the file to POST /api/import on the remote server.
func uploadToServer(server, filename string, data []byte) error {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)

	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		return err
	}
	if _, err := fw.Write(data); err != nil {
		return err
	}
	mw.Close()

	url := server + "/api/import"
	resp, err := http.Post(url, mw.FormDataContentType(), &body) //nolint:gosec
	if err != nil {
		return fmt.Errorf("connecting to server: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	fmt.Printf("Server response: %s\n", strings.TrimSpace(string(respBody)))
	return nil
}
