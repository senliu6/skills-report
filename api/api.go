package api

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
)

// ServerPort holds the port the server is listening on, used for share links.
var ServerPort int = 8080

// NewRouter returns an http.Handler with all API routes registered.
// Static file serving is wired in cmd/serve.go after the frontend is built.
func NewRouter() http.Handler {
	mux := http.NewServeMux()

	// Skills collection
	mux.HandleFunc("/api/skills", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleListSkills(w, r)
		case http.MethodPost:
			handleCreateSkill(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	// Search (must be registered before /api/skills/:id to avoid ambiguity)
	mux.HandleFunc("/api/skills/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		handleSearchSkills(w, r)
	})

	// Single skill + export/share sub-resources
	mux.HandleFunc("/api/skills/", func(w http.ResponseWriter, r *http.Request) {
		// Strip prefix to get the remaining path segments
		rest := strings.TrimPrefix(r.URL.Path, "/api/skills/")

		// POST /api/skills/:id/export  (or GET for direct download via share link)
		if strings.HasSuffix(rest, "/export") && (r.Method == http.MethodPost || r.Method == http.MethodGet) {
			id := strings.TrimSuffix(rest, "/export")
			handleExportSkill(w, r, id)
			return
		}

		// GET /api/skills/:id/share
		if strings.HasSuffix(rest, "/share") && r.Method == http.MethodGet {
			id := strings.TrimSuffix(rest, "/share")
			handleShareSkill(w, r, id)
			return
		}

		// /api/skills/:id  (GET, PUT, DELETE)
		id := rest
		switch r.Method {
		case http.MethodGet:
			handleGetSkill(w, r, id)
		case http.MethodPut:
			handleUpdateSkill(w, r, id)
		case http.MethodDelete:
			handleDeleteSkill(w, r, id)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	// Full-repository export
	mux.HandleFunc("/api/export", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		handleExportAll(w, r)
	})

	// Import skills from file upload
	mux.HandleFunc("/api/import", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		handleImport(w, r)
	})

	return corsMiddleware(mux)
}

// corsMiddleware adds Access-Control-Allow-Origin: * to all /api/* responses.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// writeJSON serialises v as JSON and writes it with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError writes a JSON error response: {"error": "<msg>"}.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// NewServerHandler returns an http.Handler that serves both the API and the
// compiled frontend static files. API requests (/api/*) are handled by the
// API router; all other requests serve the SPA (index.html fallback).
func NewServerHandler(staticFS fs.FS) http.Handler {
	apiHandler := NewRouter()
	staticHandler := http.FileServer(http.FS(staticFS))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			apiHandler.ServeHTTP(w, r)
			return
		}

		// SPA fallback: serve index.html for any path not found in staticFS.
		// This allows client-side routing to work correctly.
		if _, err := fs.Stat(staticFS, strings.TrimPrefix(r.URL.Path, "/")); err != nil {
			// Serve index.html for unknown paths (SPA client-side routing).
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			staticHandler.ServeHTTP(w, r2)
			return
		}

		staticHandler.ServeHTTP(w, r)
	})
}
