package types

// SkillMeta holds all metadata for a single skill unit.
type SkillMeta struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Category      string   `json:"category"`
	Tags          []string `json:"tags"`
	Compatibility []string `json:"compatibility"`
	Rating        float64  `json:"rating"`
	UsageCount    int      `json:"usageCount"`
	Version       string   `json:"version"`
	CreatedAt     string   `json:"createdAt"`
	UpdatedAt     string   `json:"updatedAt"`
	Files         []string `json:"files"`
}

// SkillIndex is the top-level structure stored in registry.json.
type SkillIndex struct {
	Version string      `json:"version"`
	Skills  []SkillMeta `json:"skills"`
}

// SearchQuery represents the filters a user can apply when searching skills.
type SearchQuery struct {
	Keyword  string   // matches title, description, or tags (case-insensitive substring)
	Category string   // prefix match against category path
	Tags     []string // AND logic: all specified tags must be present
}

// ExportResult is returned after exporting a skill to a target directory.
type ExportResult struct {
	SkillID        string
	TargetDir      string
	CopiedFiles    []string
	ConflictFiles  []string
}

// SkillNotFoundError is returned when an operation targets a non-existent skill ID.
type SkillNotFoundError struct {
	ID string
}

func (e *SkillNotFoundError) Error() string {
	return "skill not found: " + e.ID
}
