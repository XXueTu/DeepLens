package agent

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// LLMConfig describes the model provider and generation parameters for an agent.
type LLMConfig struct {
	Provider    string            `yaml:"provider"`
	Model       string            `yaml:"model"`
	Temperature float32           `yaml:"temperature"`
	MaxTokens   int               `yaml:"max_tokens"`
	Extra       map[string]string `yaml:"extra,omitempty"`
}

// AgentSpec is the in-memory representation of an agent.md configuration file.
type AgentSpec struct {
	Name         string    `yaml:"name"`
	Description  string    `yaml:"description"`
	LLM          LLMConfig `yaml:"llm"`
	Tools        []string  `yaml:"tools,omitempty"`
	Datasets     []string  `yaml:"datasets,omitempty"`
	SystemPrompt string
}

// ParseAgentMD parses an agent.md file that contains YAML frontmatter between
// `---` markers followed by a markdown body used as the system prompt.
func ParseAgentMD(raw []byte) (*AgentSpec, error) {
	parts := bytes.SplitN(raw, []byte("---"), 3)
	if len(parts) < 3 {
		return nil, fmt.Errorf("agent.md must contain frontmatter between --- markers")
	}

	var spec AgentSpec
	if err := yaml.Unmarshal(bytes.TrimSpace(parts[1]), &spec); err != nil {
		return nil, fmt.Errorf("parse agent.md frontmatter: %w", err)
	}
	spec.SystemPrompt = strings.TrimSpace(string(parts[2]))
	return &spec, nil
}
