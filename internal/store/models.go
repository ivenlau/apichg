package store

import (
	"encoding/json"
	"time"
)

// Provider represents an API provider configuration (personal/company/backup)
type Provider struct {
	ID          string        `json:"id" db:"id"`
	AgentID     string        `json:"agent_id" db:"agent_id"`
	Name        string        `json:"name" db:"name"`
	Description string        `json:"description" db:"description"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" db:"updated_at"`
	Agents      []AgentConfig `json:"agents,omitempty" db:"-"`
}

// AgentConfig holds the API configuration for a specific AI Coding Agent
type AgentConfig struct {
	ID         int64          `json:"id" db:"id"`
	ProviderID string         `json:"provider_id" db:"provider_id"`
	AgentID    string         `json:"agent_id" db:"agent_id"`
	Enabled    bool           `json:"enabled" db:"enabled"`
	APIKey     string         `json:"api_key" db:"api_key"`
	APIToken   string         `json:"api_token" db:"api_token"`
	BaseURL    string         `json:"base_url" db:"base_url"`
	Models     []ModelConfig  `json:"models,omitempty" db:"-"`
	EnvVars    map[string]string `json:"env_vars,omitempty" db:"-"`
}

// envVarsJSON marshals EnvVars for db storage.
func (a *AgentConfig) EnvVarsJSON() string {
	if len(a.EnvVars) == 0 {
		return "{}"
	}
	b, _ := json.Marshal(a.EnvVars)
	return string(b)
}

// SetEnvVarsJSON unmarshals EnvVars from db storage.
func (a *AgentConfig) SetEnvVarsJSON(s string) {
	if s == "" || s == "{}" {
		a.EnvVars = nil
		return
	}
	json.Unmarshal([]byte(s), &a.EnvVars)
}

// ModelConfig represents a model configuration within an Agent.
// EnvKey is the environment variable name this model maps to (e.g. "ANTHROPIC_MODEL").
type ModelConfig struct {
	ID            int64   `json:"id" db:"id"`
	AgentConfigID int64   `json:"agent_config_id" db:"agent_config_id"`
	ModelID       string  `json:"model_id" db:"model_id"`
	EnvKey        string  `json:"env_key" db:"env_key"`
	Alias         string  `json:"alias" db:"alias"`
	Enabled       bool    `json:"enabled" db:"enabled"`
	IsDefault     bool    `json:"is_default" db:"is_default"`
	MaxTokens     int     `json:"max_tokens" db:"max_tokens"`
	Temperature   float64 `json:"temperature" db:"temperature"`
}

// ProviderStatus represents the current state of a provider
type ProviderStatus struct {
	Provider  Provider `json:"provider"`
	IsCurrent bool     `json:"is_current"`
}
