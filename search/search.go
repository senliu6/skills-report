package search

import (
	"strings"

	"skills-repository/types"
)

// Search filters the skills in the provided index according to the query.
// All non-empty filter fields are applied as an intersection (AND logic).
func Search(index *types.SkillIndex, query types.SearchQuery) []types.SkillMeta {
	var results []types.SkillMeta
	for _, skill := range index.Skills {
		if matchesQuery(skill, query) {
			results = append(results, skill)
		}
	}
	if results == nil {
		return []types.SkillMeta{}
	}
	return results
}

// matchesQuery returns true when the skill satisfies every active filter in the query.
func matchesQuery(skill types.SkillMeta, query types.SearchQuery) bool {
	// 5.1 – keyword: case-insensitive substring match in title, description, or any tag
	if query.Keyword != "" {
		if !matchesKeyword(skill, query.Keyword) {
			return false
		}
	}

	// 5.3 – category: prefix match (e.g. "frontend" matches "frontend/react")
	if query.Category != "" {
		if !matchesCategory(skill.Category, query.Category) {
			return false
		}
	}

	// 5.5 – tags: AND logic – all specified tags must be present
	if len(query.Tags) > 0 {
		if !matchesTags(skill.Tags, query.Tags) {
			return false
		}
	}

	return true
}

// matchesKeyword checks whether the keyword appears (case-insensitive) in the
// skill's title, description, or any of its tags.
func matchesKeyword(skill types.SkillMeta, keyword string) bool {
	kw := strings.ToLower(keyword)
	if strings.Contains(strings.ToLower(skill.Title), kw) {
		return true
	}
	if strings.Contains(strings.ToLower(skill.Description), kw) {
		return true
	}
	for _, tag := range skill.Tags {
		if strings.Contains(strings.ToLower(tag), kw) {
			return true
		}
	}
	return false
}

// matchesCategory returns true when skillCategory starts with the queried prefix.
// Both sides are lowercased for case-insensitive comparison.
// A prefix of "frontend" matches "frontend" and "frontend/react" but not "frontend2".
func matchesCategory(skillCategory, prefix string) bool {
	sc := strings.ToLower(skillCategory)
	p := strings.ToLower(prefix)
	if sc == p {
		return true
	}
	return strings.HasPrefix(sc, p+"/")
}

// matchesTags returns true when skillTags contains every tag in required (AND logic).
// Comparison is case-insensitive.
func matchesTags(skillTags, required []string) bool {
	tagSet := make(map[string]struct{}, len(skillTags))
	for _, t := range skillTags {
		tagSet[strings.ToLower(t)] = struct{}{}
	}
	for _, req := range required {
		if _, ok := tagSet[strings.ToLower(req)]; !ok {
			return false
		}
	}
	return true
}
