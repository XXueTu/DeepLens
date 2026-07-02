package model

// Provider identifies a supported LLM provider.
type Provider string

const (
	ProviderOpenAI   Provider = "openai"
	ProviderArk      Provider = "ark"
	ProviderAnthropic Provider = "anthropic"
)

// Key represents a stored API key for a provider.
type Key struct {
	ID          string `json:"id"`
	Provider    string `json:"provider"`
	Alias       string `json:"alias"`
	EncryptedKey string `json:"-"`
	IsDefault   bool   `json:"is_default"`
	RateLimit   int    `json:"rate_limit"`
}
