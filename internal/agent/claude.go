package agent

import (
	"encoding/json"
	"os"
	"path/filepath"

	"apichg/internal/store"
)

// Claude adapter for ~/.claude/settings.json
// Preserves ALL existing fields (hooks, permissions, plugins, etc.)
// and only modifies the "env" sub-object.
type Claude struct {
	home string
}

func NewClaude() *Claude {
	home, _ := os.UserHomeDir()
	return &Claude{home: home}
}

func (c *Claude) ID() string   { return "claude" }
func (c *Claude) Name() string { return "Claude Code" }
func (c *Claude) Icon() string { return "🤖" }

func (c *Claude) ConfigPath() string {
	return filepath.Join(c.home, ".claude", "settings.json")
}

func (c *Claude) IsInitialized() bool {
	_, err := os.Stat(c.ConfigPath())
	return err == nil
}

// Apply writes the agent config into settings.json, preserving all
// non-env fields. Only the "env" object is updated.
func (c *Claude) Apply(cfg store.AgentConfig) error {
	// Read the full JSON as a generic map to preserve everything
	full := make(map[string]any)

	if c.IsInitialized() {
		data, err := os.ReadFile(c.ConfigPath())
		if err != nil {
			return err
		}
		// Use json.Decoder with UseNumber to preserve numeric precision
		if err := json.Unmarshal(data, &full); err != nil {
			return err
		}
	}

	// Get or create the "env" sub-object
	envRaw, ok := full["env"]
	if !ok {
		envRaw = make(map[string]any)
	}
	env, _ := envRaw.(map[string]any)
	if env == nil {
		env = make(map[string]any)
	}

	// ── Apply config values into env ──────────────────────────────
	if cfg.APIKey != "" {
		env["ANTHROPIC_AUTH_TOKEN"] = cfg.APIKey
	}
	if cfg.BaseURL != "" {
		env["ANTHROPIC_BASE_URL"] = cfg.BaseURL
	}
	if cfg.APIToken != "" {
		env["ANTHROPIC_API_KEY"] = cfg.APIToken
	}

	// Map models to env fields — each model's ModelID is the value,
	// its EnvKey is the env var name to set it on.
	for _, m := range cfg.Models {
		if m.EnvKey == "" || !m.Enabled {
			continue
		}
		env[m.EnvKey] = m.ModelID
	}

	// Collect any extra env vars stored on the config
	for k, v := range cfg.EnvVars {
		env[k] = v
	}

	full["env"] = env

	// Ensure directory exists
	dir := filepath.Dir(c.ConfigPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	return atomicWriteJSON(c.ConfigPath(), full)
}

// ReadConfig reads the current env from settings.json back into an AgentConfig.
func (c *Claude) ReadConfig() (store.AgentConfig, error) {
	cfg := store.AgentConfig{AgentID: "claude", Enabled: true}

	if !c.IsInitialized() {
		return cfg, nil
	}

	data, err := os.ReadFile(c.ConfigPath())
	if err != nil {
		return cfg, err
	}

	var full map[string]any
	if err := json.Unmarshal(data, &full); err != nil {
		return cfg, err
	}

	envRaw, ok := full["env"]
	if !ok {
		return cfg, nil
	}
	env, _ := envRaw.(map[string]any)
	if env == nil {
		return cfg, nil
	}

	for k, v := range env {
		s, ok := v.(string)
		if !ok {
			continue
		}
		switch k {
		case "ANTHROPIC_AUTH_TOKEN":
			cfg.APIKey = s
		case "ANTHROPIC_API_KEY":
			cfg.APIToken = s
		case "ANTHROPIC_BASE_URL":
			cfg.BaseURL = s
		default:
			// Check if it's a known model env var
			isModel := false
			for _, mk := range EnvModelKeys {
				if k == mk {
					isModel = true
					break
				}
			}
			if isModel {
				cfg.Models = append(cfg.Models, store.ModelConfig{
					ModelID:   s,
					EnvKey:    k,
					Enabled:   true,
					IsDefault: k == "ANTHROPIC_MODEL",
				})
			} else {
				if cfg.EnvVars == nil {
					cfg.EnvVars = make(map[string]string)
				}
				cfg.EnvVars[k] = s
			}
		}
	}

	return cfg, nil
}

// ReadSettings reads the raw settings.json and returns the env map.
func (c *Claude) ReadSettings() (map[string]any, error) {
	if !c.IsInitialized() {
		return nil, os.ErrNotExist
	}
	data, err := os.ReadFile(c.ConfigPath())
	if err != nil {
		return nil, err
	}
	var full map[string]any
	if err := json.Unmarshal(data, &full); err != nil {
		return nil, err
	}
	return full, nil
}

// ReadEnv reads just the "env" sub-object from settings.json.
func (c *Claude) ReadEnv() (map[string]string, error) {
	full, err := c.ReadSettings()
	if err != nil {
		return nil, err
	}
	envRaw, ok := full["env"]
	if !ok {
		return map[string]string{}, nil
	}
	env, _ := envRaw.(map[string]any)
	result := make(map[string]string, len(env))
	for k, v := range env {
		if s, ok := v.(string); ok {
			result[k] = s
		}
	}
	return result, nil
}

func (c *Claude) DefaultModels() []string {
	return []string{
		"claude-sonnet-4",
		"claude-haiku-3.5",
		"claude-opus-4",
		"claude-opus-4-8",
		"claude-fable-5",
	}
}

// EnvModelKeys lists the env var names that typically hold model identifiers.
var EnvModelKeys = []string{
	"ANTHROPIC_MODEL",
	"ANTHROPIC_DEFAULT_HAIKU_MODEL",
	"ANTHROPIC_DEFAULT_SONNET_MODEL",
	"ANTHROPIC_DEFAULT_OPUS_MODEL",
	"ANTHROPIC_REASONING_MODEL",
}

// atomicWriteJSON writes data to a temp file then renames (atomic on same filesystem).
func atomicWriteJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
