package skills

import "encoding/json"

// Skill represents a registered tool/skill in the platform catalog.
type Skill struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Type        string          `json:"type"`
	Config      json.RawMessage `json:"config"`
	Schema      json.RawMessage `json:"schema"`
}
