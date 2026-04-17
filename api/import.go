package api

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"skills-repository/registry"
	"skills-repository/types"
)

// importResult summarises what was imported.
type importResult struct {
	Imported []types.SkillMeta `json:"imported"`
	Errors   []string          `json:"errors,omitempty"`
}

// archiveFile represents a single file extracted from an archive or a lone .md upload.
type archiveFile struct {
	Name    string // relative path inside archive
	Content []byte
}

// handleImport handles POST /api/import
// Accepts multipart/form-data with a single "file" field.
// Supported formats: .md, .zip, .tar.gz, .tgz, .tar
// One uploaded file = one skill.
func handleImport(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "reading uploaded file")
		return
	}

	name := strings.ToLower(header.Filename)

	var files []archiveFile
	var extractErr error

	switch {
	case strings.HasSuffix(name, ".md"):
		files = []archiveFile{{Name: header.Filename, Content: data}}
	case strings.HasSuffix(name, ".zip"):
		files, extractErr = extractZip(data)
	case strings.HasSuffix(name, ".tar.gz") || strings.HasSuffix(name, ".tgz"):
		files, extractErr = extractTarGz(data)
	case strings.HasSuffix(name, ".tar"):
		files, extractErr = extractTar(data)
	default:
		writeError(w, http.StatusBadRequest, "unsupported file type; use .md, .zip, .tar.gz, .tgz, or .tar")
		return
	}

	if extractErr != nil {
		writeError(w, http.StatusBadRequest, extractErr.Error())
		return
	}

	// Flatten: strip common top-level directory prefix (e.g. "my-skill/foo.md" → "foo.md")
	files = stripTopDir(files)

	// One archive = one skill
	skill, importErr := importOneSkill(header.Filename, data, files)

	var result importResult
	if importErr != nil {
		result.Errors = []string{importErr.Error()}
	} else {
		result.Imported = []types.SkillMeta{skill}
	}

	writeJSON(w, http.StatusOK, result)
}

// importOneSkill creates a single skill from the extracted file list.
// originalData is the raw bytes of the uploaded file, saved verbatim for later export.
func importOneSkill(archiveName string, originalData []byte, files []archiveFile) (types.SkillMeta, error) {
	// --- 1. Determine metadata ---
	var meta types.SkillMeta
	hasMeta := false

	for _, f := range files {
		if filepath.Base(f.Name) == "skill.json" {
			if err := json.Unmarshal(f.Content, &meta); err != nil {
				return types.SkillMeta{}, fmt.Errorf("skill.json is invalid JSON: %w", err)
			}
			hasMeta = true
			break
		}
	}

	if !hasMeta {
		// Try first .md file for description
		description := ""
		for _, f := range files {
			if strings.HasSuffix(strings.ToLower(f.Name), ".md") {
				description = strings.TrimSpace(string(f.Content))
				break
			}
		}
		if description == "" {
			description = archiveName
		}
		meta = types.SkillMeta{
			Title:       archiveTitle(archiveName),
			Category:    "imported",
			Description: description,
		}
	}

	// Validate required fields before allocating resources
	if strings.TrimSpace(meta.Title) == "" {
		meta.Title = archiveTitle(archiveName)
	}
	if strings.TrimSpace(meta.Category) == "" {
		meta.Category = "imported"
	}
	if strings.TrimSpace(meta.Description) == "" {
		meta.Description = meta.Title
	}
	if strings.TrimSpace(meta.Title) == "" {
		return types.SkillMeta{}, fmt.Errorf("could not determine skill title from %q", archiveName)
	}

	// --- 2. Allocate skill ID and directory ---
	meta.ID = uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)
	meta.CreatedAt = now
	meta.UpdatedAt = now
	if meta.Version == "" {
		meta.Version = "1.0.0"
	}
	if meta.Tags == nil {
		meta.Tags = []string{}
	}
	if meta.Compatibility == nil {
		meta.Compatibility = []string{}
	}

	skillsDir := skillsHome()
	dir := filepath.Join(skillsDir, "skills", meta.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return types.SkillMeta{}, fmt.Errorf("creating skill directory: %w", err)
	}

	// --- 3a. Save the original uploaded file verbatim for lossless export ---
	origDir := filepath.Join(dir, "_original")
	if err := os.MkdirAll(origDir, 0o755); err == nil {
		_ = os.WriteFile(filepath.Join(origDir, filepath.Base(archiveName)), originalData, 0o644)
	}

	// --- 3. Write non-skill.json files and track names ---
	var fileNames []string
	for _, f := range files {
		baseName := filepath.Base(f.Name)
		if baseName == "skill.json" {
			continue
		}
		dest := filepath.Join(dir, baseName)
		if err := os.WriteFile(dest, f.Content, 0o644); err != nil {
			// Best-effort: log but continue
			continue
		}
		fileNames = append(fileNames, baseName)
	}
	meta.Files = fileNames

	// --- 4. Write skill.json ---
	skillJSON, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return types.SkillMeta{}, fmt.Errorf("serialising skill.json: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "skill.json"), skillJSON, 0o644); err != nil {
		return types.SkillMeta{}, fmt.Errorf("writing skill.json: %w", err)
	}

	// --- 5. Register in index ---
	index, _, err := registry.Load()
	if err != nil {
		_ = os.RemoveAll(dir) // rollback
		return types.SkillMeta{}, fmt.Errorf("loading registry: %w", err)
	}
	index.Skills = append(index.Skills, meta)
	if err := registry.Save(index); err != nil {
		_ = os.RemoveAll(dir) // rollback
		return types.SkillMeta{}, fmt.Errorf("saving registry: %w", err)
	}

	return meta, nil
}

// archiveTitle converts an archive filename to a human-readable title.
// "my-skill.zip" → "my skill", "cool_tool.tar.gz" → "cool tool"
func archiveTitle(filename string) string {
	base := filepath.Base(filename)
	for _, ext := range []string{".tar.gz", ".tgz", ".tar", ".zip", ".md"} {
		if strings.HasSuffix(strings.ToLower(base), ext) {
			base = base[:len(base)-len(ext)]
			break
		}
	}
	base = strings.ReplaceAll(base, "-", " ")
	base = strings.ReplaceAll(base, "_", " ")
	return strings.TrimSpace(base)
}

// stripTopDir removes a common single top-level directory prefix from all paths.
// e.g. ["skill-a/foo.md", "skill-a/skill.json"] → ["foo.md", "skill.json"]
// If files come from a flat archive (no subdirs), paths are returned as-is.
func stripTopDir(files []archiveFile) []archiveFile {
	if len(files) == 0 {
		return files
	}
	// Find common prefix directory
	prefix := ""
	for _, f := range files {
		parts := strings.SplitN(filepath.ToSlash(f.Name), "/", 2)
		if len(parts) < 2 {
			// At least one file is at root level — nothing to strip
			return files
		}
		if prefix == "" {
			prefix = parts[0]
		} else if prefix != parts[0] {
			return files // multiple top-level dirs — don't strip
		}
	}
	if prefix == "" {
		return files
	}
	stripped := make([]archiveFile, len(files))
	for i, f := range files {
		stripped[i] = archiveFile{
			Name:    strings.TrimPrefix(filepath.ToSlash(f.Name), prefix+"/"),
			Content: f.Content,
		}
	}
	return stripped
}

// --- Archive extraction helpers ---

func extractZip(data []byte) ([]archiveFile, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("invalid zip: %w", err)
	}
	var files []archiveFile
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			continue
		}
		files = append(files, archiveFile{Name: f.Name, Content: b})
	}
	return files, nil
}

func extractTarGz(data []byte) ([]archiveFile, error) {
	gr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("invalid gzip: %w", err)
	}
	defer gr.Close()
	return readTar(tar.NewReader(gr))
}

func extractTar(data []byte) ([]archiveFile, error) {
	return readTar(tar.NewReader(bytes.NewReader(data)))
}

func readTar(tr *tar.Reader) ([]archiveFile, error) {
	var files []archiveFile
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading tar: %w", err)
		}
		if hdr.Typeflag == tar.TypeDir {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			continue
		}
		files = append(files, archiveFile{Name: hdr.Name, Content: b})
	}
	return files, nil
}
