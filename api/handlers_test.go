package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"skills-repository/types"
)

// genValidMeta generates a random SkillMeta with all required fields populated.
func genValidMeta(t *rapid.T) types.SkillMeta {
	nonEmpty := rapid.StringMatching(`[A-Za-z][A-Za-z0-9 _-]{0,19}`)
	tag := rapid.StringMatching(`[a-z][a-z0-9-]{0,9}`)
	category := rapid.StringMatching(`[a-z]+(/[a-z]+)?`)

	return types.SkillMeta{
		Title:         nonEmpty.Draw(t, "title"),
		Description:   nonEmpty.Draw(t, "description"),
		Category:      category.Draw(t, "category"),
		Tags:          rapid.SliceOfN(tag, 0, 5).Draw(t, "tags"),
		Compatibility: rapid.SliceOfN(rapid.StringMatching(`[a-z]+>=\d+\.\d+`), 0, 3).Draw(t, "compat"),
		Rating:        float64(rapid.IntRange(1, 5).Draw(t, "rating")),
	}
}

// postSkill is a helper that POSTs a SkillMeta to the router and returns the created skill.
func postSkill(t *testing.T, router http.Handler, meta types.SkillMeta) types.SkillMeta {
	t.Helper()
	body, _ := json.Marshal(meta)
	req := httptest.NewRequest(http.MethodPost, "/api/skills", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/skills returned %d: %s", rec.Code, rec.Body.String())
	}
	var created types.SkillMeta
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decoding POST response: %v", err)
	}
	return created
}

// getSkill is a helper that GETs a skill by ID from the router.
func getSkill(router http.Handler, id string) (types.SkillMeta, int) {
	req := httptest.NewRequest(http.MethodGet, "/api/skills/"+id, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		return types.SkillMeta{}, rec.Code
	}
	var skill types.SkillMeta
	_ = json.NewDecoder(rec.Body).Decode(&skill)
	return skill, rec.Code
}

// TestAPICRUDRoundTrip_GET is the property test for Property 1 (GET part).
// Feature: web-ui, Property 1: API CRUD round trip
// Validates: Requirements 1.1, 1.2
func TestAPICRUDRoundTrip_GET(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)
		router := NewRouter()

		input := genValidMeta(rt)
		created := postSkill(t, router, input)

		// GET /api/skills/:id should return the same skill
		got, code := getSkill(router, created.ID)
		if code != http.StatusOK {
			rt.Fatalf("GET /api/skills/%s returned %d", created.ID, code)
		}
		if got.ID != created.ID {
			rt.Fatalf("ID mismatch: got %q want %q", got.ID, created.ID)
		}
		if got.Title != input.Title {
			rt.Fatalf("Title mismatch: got %q want %q", got.Title, input.Title)
		}
		if got.Description != input.Description {
			rt.Fatalf("Description mismatch: got %q want %q", got.Description, input.Description)
		}
		if got.Category != input.Category {
			rt.Fatalf("Category mismatch: got %q want %q", got.Category, input.Category)
		}

		// GET /api/skills should include the created skill
		req := httptest.NewRequest(http.MethodGet, "/api/skills", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			rt.Fatalf("GET /api/skills returned %d", rec.Code)
		}
		var all []types.SkillMeta
		if err := json.NewDecoder(rec.Body).Decode(&all); err != nil {
			rt.Fatalf("decoding list response: %v", err)
		}
		found := false
		for _, s := range all {
			if s.ID == created.ID {
				found = true
				break
			}
		}
		if !found {
			rt.Fatalf("created skill %q not found in GET /api/skills", created.ID)
		}
	})
}

// TestAPICRUDRoundTrip_POST is the property test for Property 1 (POST part).
// Feature: web-ui, Property 1: API CRUD round trip
// Validates: Requirements 1.3
func TestAPICRUDRoundTrip_POST(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)
		router := NewRouter()

		input := genValidMeta(rt)
		body, _ := json.Marshal(input)
		req := httptest.NewRequest(http.MethodPost, "/api/skills", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			rt.Fatalf("POST /api/skills returned %d: %s", rec.Code, rec.Body.String())
		}

		var created types.SkillMeta
		if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
			rt.Fatalf("decoding response: %v", err)
		}
		if created.ID == "" {
			rt.Fatal("created skill has empty ID")
		}
		if created.Title != input.Title {
			rt.Fatalf("Title mismatch: got %q want %q", created.Title, input.Title)
		}
		if created.Description != input.Description {
			rt.Fatalf("Description mismatch: got %q want %q", created.Description, input.Description)
		}
		if created.Category != input.Category {
			rt.Fatalf("Category mismatch: got %q want %q", created.Category, input.Category)
		}
	})
}

// TestInvalidInputReturns400 is the property test for Property 5.
// Feature: web-ui, Property 5: Invalid input returns 400
// Validates: Requirements 1.9
func TestInvalidInputReturns400(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)
		router := NewRouter()

		// Pick which required field to blank out
		field := rapid.IntRange(0, 2).Draw(rt, "missingField")
		meta := types.SkillMeta{
			Title:       "Valid Title",
			Category:    "backend",
			Description: "Valid description",
		}
		switch field {
		case 0:
			meta.Title = rapid.StringMatching(`\s*`).Draw(rt, "blankTitle")
		case 1:
			meta.Category = rapid.StringMatching(`\s*`).Draw(rt, "blankCategory")
		case 2:
			meta.Description = rapid.StringMatching(`\s*`).Draw(rt, "blankDescription")
		}

		body, _ := json.Marshal(meta)
		req := httptest.NewRequest(http.MethodPost, "/api/skills", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			rt.Fatalf("expected 400 for missing required field (case %d), got %d: %s", field, rec.Code, rec.Body.String())
		}

		var errResp map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
			rt.Fatalf("decoding error response: %v", err)
		}
		if errResp["error"] == "" {
			rt.Fatal("error response missing 'error' field")
		}
	})
}

// TestAPIUpdateReflectsChanges is the property test for Property 2.
// Feature: web-ui, Property 2: API update reflects changes
// Validates: Requirements 1.4
func TestAPIUpdateReflectsChanges(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)
		router := NewRouter()

		// Create a skill first
		input := genValidMeta(rt)
		created := postSkill(t, router, input)

		// Generate a different title for the update
		newTitle := rapid.StringMatching(`[A-Za-z][A-Za-z0-9 _-]{1,19}`).Draw(rt, "newTitle")

		update := types.SkillMeta{Title: newTitle}
		body, _ := json.Marshal(update)
		req := httptest.NewRequest(http.MethodPut, "/api/skills/"+created.ID, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			rt.Fatalf("PUT /api/skills/%s returned %d: %s", created.ID, rec.Code, rec.Body.String())
		}

		// GET should now reflect the updated title
		got, code := getSkill(router, created.ID)
		if code != http.StatusOK {
			rt.Fatalf("GET after PUT returned %d", code)
		}
		if got.Title != newTitle {
			rt.Fatalf("Title not updated: got %q want %q", got.Title, newTitle)
		}
	})
}

// TestAPIDeleteRemovesSkill is the property test for Property 3.
// Feature: web-ui, Property 3: API delete removes skill
// Validates: Requirements 1.5
func TestAPIDeleteRemovesSkill(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)
		router := NewRouter()

		// Create a skill
		input := genValidMeta(rt)
		created := postSkill(t, router, input)

		// DELETE it
		req := httptest.NewRequest(http.MethodDelete, "/api/skills/"+created.ID, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			rt.Fatalf("DELETE /api/skills/%s returned %d: %s", created.ID, rec.Code, rec.Body.String())
		}

		// Subsequent GET should return 404
		_, code := getSkill(router, created.ID)
		if code != http.StatusNotFound {
			rt.Fatalf("expected 404 after DELETE, got %d", code)
		}
	})
}

// TestAPISearchResultsSatisfyFilters is the property test for Property 4.
// Feature: web-ui, Property 4: API search results satisfy all filters
// Validates: Requirements 1.6
func TestAPISearchResultsSatisfyFilters(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)
		router := NewRouter()

		// Create a pool of skills with varied categories and tags
		tag := rapid.StringMatching(`[a-z][a-z0-9]{0,7}`)
		category := rapid.StringMatching(`[a-z]+(/[a-z]+)?`)
		n := rapid.IntRange(1, 8).Draw(rt, "n")
		for i := 0; i < n; i++ {
			meta := genValidMeta(rt)
			meta.Category = category.Draw(rt, fmt.Sprintf("cat%d", i))
			meta.Tags = rapid.SliceOfN(tag, 1, 4).Draw(rt, fmt.Sprintf("tags%d", i))
			postSkill(t, router, meta)
		}

		// Pick a random filter combination
		useKeyword := rapid.Bool().Draw(rt, "useKeyword")
		useCategory := rapid.Bool().Draw(rt, "useCategory")
		useTag := rapid.Bool().Draw(rt, "useTag")

		keyword := ""
		if useKeyword {
			keyword = rapid.StringMatching(`[a-z]{1,5}`).Draw(rt, "keyword")
		}
		filterCategory := ""
		if useCategory {
			filterCategory = rapid.StringMatching(`[a-z]{1,5}`).Draw(rt, "filterCategory")
		}
		filterTag := ""
		if useTag {
			filterTag = rapid.StringMatching(`[a-z]{1,5}`).Draw(rt, "filterTag")
		}

		// Build query string
		queryStr := "/api/skills/search?"
		if keyword != "" {
			queryStr += "keyword=" + keyword + "&"
		}
		if filterCategory != "" {
			queryStr += "category=" + filterCategory + "&"
		}
		if filterTag != "" {
			queryStr += "tags=" + filterTag
		}

		req := httptest.NewRequest(http.MethodGet, queryStr, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			rt.Fatalf("GET %s returned %d: %s", queryStr, rec.Code, rec.Body.String())
		}

		var results []types.SkillMeta
		if err := json.NewDecoder(rec.Body).Decode(&results); err != nil {
			rt.Fatalf("decoding search response: %v", err)
		}

		// Verify every returned skill satisfies all active filters
		for _, s := range results {
			if keyword != "" {
				kw := strings.ToLower(keyword)
				inTitle := strings.Contains(strings.ToLower(s.Title), kw)
				inDesc := strings.Contains(strings.ToLower(s.Description), kw)
				inTags := false
				for _, tg := range s.Tags {
					if strings.Contains(strings.ToLower(tg), kw) {
						inTags = true
						break
					}
				}
				if !inTitle && !inDesc && !inTags {
					rt.Fatalf("result %q does not match keyword %q", s.Title, keyword)
				}
			}
			if filterCategory != "" {
				sc := strings.ToLower(s.Category)
				fc := strings.ToLower(filterCategory)
				if sc != fc && !strings.HasPrefix(sc, fc+"/") {
					rt.Fatalf("result %q category %q does not match filter %q", s.Title, s.Category, filterCategory)
				}
			}
			if filterTag != "" {
				found := false
				for _, tg := range s.Tags {
					if strings.Contains(strings.ToLower(tg), strings.ToLower(filterTag)) {
						found = true
						break
					}
				}
				if !found {
					rt.Fatalf("result %q tags %v do not contain tag filter %q", s.Title, s.Tags, filterTag)
				}
			}
		}
	})
}

// TestNonExistentSkillReturns404 is the property test for Property 6.
// Feature: web-ui, Property 6: Non-existent skill returns 404
// Validates: Requirements 1.10
func TestNonExistentSkillReturns404(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		dir := t.TempDir()
		t.Setenv("SKILLS_HOME", dir)
		router := NewRouter()

		// Generate a random UUID-like ID that won't exist
		fakeID := fmt.Sprintf("%s-%s-%s-%s-%s",
			rapid.StringMatching(`[a-f0-9]{8}`).Draw(rt, "p1"),
			rapid.StringMatching(`[a-f0-9]{4}`).Draw(rt, "p2"),
			rapid.StringMatching(`[a-f0-9]{4}`).Draw(rt, "p3"),
			rapid.StringMatching(`[a-f0-9]{4}`).Draw(rt, "p4"),
			rapid.StringMatching(`[a-f0-9]{12}`).Draw(rt, "p5"),
		)

		methods := []string{http.MethodGet, http.MethodPut, http.MethodDelete}
		method := methods[rapid.IntRange(0, 2).Draw(rt, "method")]

		var req *http.Request
		if method == http.MethodPut {
			body, _ := json.Marshal(types.SkillMeta{Title: "x", Category: "y", Description: "z"})
			req = httptest.NewRequest(method, "/api/skills/"+fakeID, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
		} else {
			req = httptest.NewRequest(method, "/api/skills/"+fakeID, nil)
		}

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			rt.Fatalf("%s /api/skills/%s expected 404, got %d: %s", method, fakeID, rec.Code, rec.Body.String())
		}
	})
}
