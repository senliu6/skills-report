package search

import (
	"strings"
	"testing"

	"pgregory.net/rapid"

	"skills-repository/types"
)

// genSkillMeta generates a random SkillMeta for search tests.
func genSkillMeta(t *rapid.T, prefix string) types.SkillMeta {
	nonEmpty := rapid.StringMatching(`[A-Za-z][A-Za-z0-9 _-]{0,19}`)
	tag := rapid.StringMatching(`[a-z][a-z0-9-]{0,9}`)
	category := rapid.StringMatching(`[a-z]+(/[a-z]+)?`)

	return types.SkillMeta{
		ID:          rapid.StringMatching(`[a-f0-9]{8}`).Draw(t, prefix+"id"),
		Title:       nonEmpty.Draw(t, prefix+"title"),
		Description: nonEmpty.Draw(t, prefix+"desc"),
		Category:    category.Draw(t, prefix+"cat"),
		Tags:        rapid.SliceOfN(tag, 0, 5).Draw(t, prefix+"tags"),
		Version:     "1.0.0",
	}
}

// genIndex generates a random SkillIndex with 0-20 skills.
func genIndex(t *rapid.T) *types.SkillIndex {
	n := rapid.IntRange(0, 20).Draw(t, "numSkills")
	skills := make([]types.SkillMeta, n)
	for i := range skills {
		skills[i] = genSkillMeta(t, "s")
	}
	return &types.SkillIndex{Version: "1", Skills: skills}
}

// containsKeyword checks whether a skill matches the keyword (mirrors production logic).
func containsKeyword(skill types.SkillMeta, kw string) bool {
	kw = strings.ToLower(kw)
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

// TestSearchKeywordContainment is the property test for Property 2.
// Feature: skills-repository, Property 2: Search keyword containment
// Validates: Requirements 2.1
func TestSearchKeywordContainment(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		index := genIndex(rt)
		keyword := rapid.StringMatching(`[a-z]{1,5}`).Draw(rt, "keyword")

		results := Search(index, types.SearchQuery{Keyword: keyword})

		for _, skill := range results {
			if !containsKeyword(skill, keyword) {
				rt.Fatalf("result %q does not contain keyword %q in title/description/tags", skill.ID, keyword)
			}
		}
	})
}

// TestCategoryFilterPrefixMatch is the property test for Property 3.
// Feature: skills-repository, Property 3: Category filter prefix match
// Validates: Requirements 2.2
func TestCategoryFilterPrefixMatch(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		index := genIndex(rt)
		prefix := rapid.StringMatching(`[a-z]+`).Draw(rt, "categoryPrefix")

		results := Search(index, types.SearchQuery{Category: prefix})

		for _, skill := range results {
			if !matchesCategory(skill.Category, prefix) {
				rt.Fatalf("result category %q does not start with prefix %q", skill.Category, prefix)
			}
		}
	})
}

// TestTagFilterSubset is the property test for Property 4.
// Feature: skills-repository, Property 4: Tag filter subset
// Validates: Requirements 2.3
func TestTagFilterSubset(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		index := genIndex(rt)
		filterTags := rapid.SliceOfN(rapid.StringMatching(`[a-z][a-z0-9-]{0,9}`), 1, 3).Draw(rt, "filterTags")

		results := Search(index, types.SearchQuery{Tags: filterTags})

		for _, skill := range results {
			if !matchesTags(skill.Tags, filterTags) {
				rt.Fatalf("result %q tags %v do not contain all required tags %v", skill.ID, skill.Tags, filterTags)
			}
		}
	})
}

// TestCombinedFilterIntersection is the property test for Property 9.
// Feature: skills-repository, Property 9: Combined filter intersection
// Validates: Requirements 2.5
func TestCombinedFilterIntersection(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		index := genIndex(rt)

		// Randomly decide which filters to activate
		useKeyword := rapid.Bool().Draw(rt, "useKeyword")
		useCategory := rapid.Bool().Draw(rt, "useCategory")
		useTags := rapid.Bool().Draw(rt, "useTags")

		query := types.SearchQuery{}
		if useKeyword {
			query.Keyword = rapid.StringMatching(`[a-z]{1,5}`).Draw(rt, "keyword")
		}
		if useCategory {
			query.Category = rapid.StringMatching(`[a-z]+`).Draw(rt, "category")
		}
		if useTags {
			query.Tags = rapid.SliceOfN(rapid.StringMatching(`[a-z][a-z0-9-]{0,9}`), 1, 3).Draw(rt, "tags")
		}

		results := Search(index, query)

		for _, skill := range results {
			if query.Keyword != "" && !containsKeyword(skill, query.Keyword) {
				rt.Fatalf("result %q fails keyword filter %q", skill.ID, query.Keyword)
			}
			if query.Category != "" && !matchesCategory(skill.Category, query.Category) {
				rt.Fatalf("result %q category %q fails prefix filter %q", skill.ID, skill.Category, query.Category)
			}
			if len(query.Tags) > 0 && !matchesTags(skill.Tags, query.Tags) {
				rt.Fatalf("result %q tags %v fail tag filter %v", skill.ID, skill.Tags, query.Tags)
			}
		}
	})
}
