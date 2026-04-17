package api

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"skills-repository/exporter"
	"skills-repository/manager"
	"skills-repository/registry"
	"skills-repository/search"
	"skills-repository/types"
)

// skillsHome returns the base directory for skills storage (mirrors exporter logic).
func skillsHome() string {
	if h := os.Getenv("SKILLS_HOME"); h != "" {
		return h
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".skills"
	}
	return filepath.Join(home, ".skills")
}

// handleListSkills handles GET /api/skills
func handleListSkills(w http.ResponseWriter, _ *http.Request) {
	index, _, err := registry.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, index.Skills)
}

// handleGetSkill handles GET /api/skills/:id
func handleGetSkill(w http.ResponseWriter, _ *http.Request, id string) {
	skill, err := manager.GetSkill(id)
	if err != nil {
		var nfe *types.SkillNotFoundError
		if errors.As(err, &nfe) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, skill)
}

// handleCreateSkill handles POST /api/skills
func handleCreateSkill(w http.ResponseWriter, r *http.Request) {
	var meta types.SkillMeta
	if err := json.NewDecoder(r.Body).Decode(&meta); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	created, err := manager.AddSkill(meta)
	if err != nil {
		// Validation errors from AddSkill are user errors → 400
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// handleUpdateSkill handles PUT /api/skills/:id
func handleUpdateSkill(w http.ResponseWriter, r *http.Request, id string) {
	var updates types.SkillMeta
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	updated, err := manager.UpdateSkill(id, updates)
	if err != nil {
		var nfe *types.SkillNotFoundError
		if errors.As(err, &nfe) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// handleDeleteSkill handles DELETE /api/skills/:id
func handleDeleteSkill(w http.ResponseWriter, _ *http.Request, id string) {
	err := manager.DeleteSkill(id)
	if err != nil {
		var nfe *types.SkillNotFoundError
		if errors.As(err, &nfe) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleSearchSkills handles GET /api/skills/search
func handleSearchSkills(w http.ResponseWriter, r *http.Request) {
	q := types.SearchQuery{
		Keyword:  r.URL.Query().Get("keyword"),
		Category: r.URL.Query().Get("category"),
	}
	if raw := r.URL.Query().Get("tags"); raw != "" {
		for _, t := range strings.Split(raw, ",") {
			if t = strings.TrimSpace(t); t != "" {
				q.Tags = append(q.Tags, t)
			}
		}
	}

	index, _, err := registry.Load()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	results := search.Search(index, q)
	writeJSON(w, http.StatusOK, results)
}

// handleExportSkill handles POST /api/skills/:id/export
// If the skill was imported from a file, the original file is returned verbatim.
// Otherwise the skill's files are re-packaged into a zip.
func handleExportSkill(w http.ResponseWriter, _ *http.Request, id string) {
	// Verify the skill exists
	skill, err := manager.GetSkill(id)
	if err != nil {
		var nfe *types.SkillNotFoundError
		if errors.As(err, &nfe) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	skillDir := filepath.Join(skillsHome(), "skills", id)

	// --- Try to return the original uploaded file ---
	origDir := filepath.Join(skillDir, "_original")
	if entries, err := os.ReadDir(origDir); err == nil && len(entries) > 0 {
		origFile := entries[0] // there is exactly one original file
		data, err := os.ReadFile(filepath.Join(origDir, origFile.Name()))
		if err == nil {
			// Detect content type from extension
			ct := "application/octet-stream"
			lower := strings.ToLower(origFile.Name())
			switch {
			case strings.HasSuffix(lower, ".zip"):
				ct = "application/zip"
			case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
				ct = "application/gzip"
			case strings.HasSuffix(lower, ".tar"):
				ct = "application/x-tar"
			case strings.HasSuffix(lower, ".md"):
				ct = "text/markdown; charset=utf-8"
			}
			w.Header().Set("Content-Type", ct)
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, origFile.Name()))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}
	}

	// --- Fallback: re-package files into a zip ---
	entries, err := os.ReadDir(skillDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "reading skill directory")
		return
	}

	dirName := strings.ReplaceAll(skill.Title, "/", "_")
	if strings.TrimSpace(dirName) == "" {
		dirName = id
	}

	zipName := dirName + ".zip"
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, zipName))
	w.WriteHeader(http.StatusOK)

	zw := zip.NewWriter(w)
	defer zw.Close()

	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "skill.json" {
			continue
		}
		fw, err := zw.Create(dirName + "/" + entry.Name())
		if err != nil {
			return
		}
		f, err := os.Open(filepath.Join(skillDir, entry.Name()))
		if err != nil {
			return
		}
		_, _ = io.Copy(fw, f)
		f.Close()
	}
}

// handleExportAll handles GET /api/export
// It archives the entire skills home directory and streams it as a zip attachment.
func handleExportAll(w http.ResponseWriter, _ *http.Request) {
	tmp, err := os.CreateTemp("", "skills-export-*.zip")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "creating temp file")
		return
	}
	tmpPath := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpPath)

	if err := exporter.Archive(tmpPath); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	f, err := os.Open(tmpPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "opening archive")
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="skills-export.zip"`)
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, f)
}

// handleShareSkill handles GET /api/skills/:id/share
// Returns a LAN-accessible download URL for the skill.
func handleShareSkill(w http.ResponseWriter, r *http.Request, id string) {
	skill, err := manager.GetSkill(id)
	if err != nil {
		var nfe *types.SkillNotFoundError
		if errors.As(err, &nfe) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	ip := getLANIP(r)
	url := fmt.Sprintf("http://%s:%d/api/skills/%s/export", ip, ServerPort, id)
	writeJSON(w, http.StatusOK, map[string]string{
		"url":      url,
		"filename": skill.Title,
	})
}

// getLANIP returns the machine's LAN IP address.
// Falls back to the request's host if detection fails.
func getLANIP(r *http.Request) string {
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				var ip net.IP
				switch v := addr.(type) {
				case *net.IPNet:
					ip = v.IP
				case *net.IPAddr:
					ip = v.IP
				}
				if ip == nil || ip.IsLoopback() {
					continue
				}
				if ip4 := ip.To4(); ip4 != nil {
					return ip4.String()
				}
			}
		}
	}
	// Fallback: use the host from the request
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return host
}
