package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"apichg/internal/store"
)

// Codex adapter for ~/.codex/config.toml + ~/.codex/auth.json
type Codex struct {
	home string
}

func NewCodex() *Codex {
	home, _ := os.UserHomeDir()
	return &Codex{home: home}
}

func (c *Codex) ID() string     { return "codex" }
func (c *Codex) Name() string   { return "OpenAI Codex" }
func (c *Codex) Icon() string   { return "⚡" }

func (c *Codex) ConfigPath() string {
	return filepath.Join(c.home, ".codex", "config.toml")
}

func (c *Codex) AuthPath() string {
	return filepath.Join(c.home, ".codex", "auth.json")
}

func (c *Codex) IsInitialized() bool {
	_, err := os.Stat(c.ConfigPath())
	if err == nil {
		return true
	}
	_, err = os.Stat(c.AuthPath())
	return err == nil
}

// codexParseTOMLValue extracts the value from a TOML line like `key = "value"`.
func codexParseTOMLValue(line, key string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	after, ok := strings.CutPrefix(trimmed, key)
	if !ok {
		return "", false
	}
	// Ensure it's an exact key match (not key_something)
	if after != "" && !strings.HasPrefix(after, " ") && !strings.HasPrefix(after, "=") {
		return "", false
	}
	val := strings.Trim(strings.TrimPrefix(strings.TrimSpace(after), "="), " \"")
	return val, true
}

func (c *Codex) Apply(cfg store.AgentConfig) error {
	dir := filepath.Dir(c.ConfigPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	// ── Write API key to auth.json ───────────────────────────────────
	if cfg.APIKey != "" {
		auth := map[string]string{"OPENAI_API_KEY": cfg.APIKey}
		authData, _ := json.MarshalIndent(auth, "", "  ")
		authTmp := c.AuthPath() + ".tmp"
		if err := os.WriteFile(authTmp, authData, 0600); err != nil {
			return err
		}
		if err := os.Rename(authTmp, c.AuthPath()); err != nil {
			return err
		}
	}

	// ── Write model and base_url to config.toml ─────────────────────
	if !c.IsInitialized() {
		// No existing config — create a minimal one
		var lines []string
		for _, m := range cfg.Models {
			if m.IsDefault && m.Enabled {
				lines = append(lines, `model = "`+m.ModelID+`"`)
				break
			}
		}
		out := strings.Join(lines, "\n") + "\n"
		tmp := c.ConfigPath() + ".tmp"
		if err := os.WriteFile(tmp, []byte(out), 0600); err != nil {
			return err
		}
		return os.Rename(tmp, c.ConfigPath())
	}

	data, _ := os.ReadFile(c.ConfigPath())
	lines := strings.Split(string(data), "\n")

	// First pass: find model_provider
	modelProvider := ""
	for _, line := range lines {
		if val, ok := codexParseTOMLValue(line, "model_provider"); ok {
			modelProvider = val
			break
		}
	}
	targetSection := "model_providers." + modelProvider

	// Second pass: update lines in-place
	currentSection := ""
	updatedModel := false
	updatedBaseURL := false
	var newLines []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Track TOML sections
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			currentSection = strings.Trim(trimmed, "[]")
			newLines = append(newLines, line)
			continue
		}

		// Top-level: update model (but not model_provider, model_providers, etc.)
		if currentSection == "" {
			if _, ok := codexParseTOMLValue(line, "model"); ok && !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(trimmed, "model")), "_") {
				for _, m := range cfg.Models {
					if m.IsDefault && m.Enabled {
						newLines = append(newLines, `model = "`+m.ModelID+`"`)
						updatedModel = true
						break
					}
				}
				continue
			}
		}

		// Provider section: update base_url
		if currentSection == targetSection {
			if _, ok := codexParseTOMLValue(line, "base_url"); ok {
				if cfg.BaseURL != "" {
					newLines = append(newLines, `base_url = "`+cfg.BaseURL+`"`)
					updatedBaseURL = true
				}
				continue
			}
		}

		newLines = append(newLines, line)
	}

	// Append missing fields
	if !updatedModel {
		for _, m := range cfg.Models {
			if m.IsDefault && m.Enabled {
				newLines = append(newLines, `model = "`+m.ModelID+`"`)
				break
			}
		}
	}

	// If provider section exists but base_url was missing, add it
	if modelProvider != "" && !updatedBaseURL && cfg.BaseURL != "" {
		var result []string
		inTarget := false
		added := false
		for _, line := range newLines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
				if inTarget {
					result = append(result, `base_url = "`+cfg.BaseURL+`"`)
					added = true
				}
				inTarget = strings.Trim(trimmed, "[]") == targetSection
			}
			result = append(result, line)
		}
		if inTarget && !added {
			result = append(result, `base_url = "`+cfg.BaseURL+`"`)
		}
		newLines = result
	}

	out := strings.Join(newLines, "\n")
	tmp := c.ConfigPath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(out), 0600); err != nil {
		return err
	}
	return os.Rename(tmp, c.ConfigPath())
}

func (c *Codex) ReadConfig() (store.AgentConfig, error) {
	cfg := store.AgentConfig{AgentID: "codex", Enabled: true}
	if !c.IsInitialized() {
		return cfg, nil
	}

	// Read API key from auth.json
	if data, err := os.ReadFile(c.AuthPath()); err == nil {
		var auth map[string]string
		if json.Unmarshal(data, &auth) == nil {
			if key, ok := auth["OPENAI_API_KEY"]; ok && key != "" {
				cfg.APIKey = key
			}
		}
	}

	// Read model and base_url from config.toml
	data, _ := os.ReadFile(c.ConfigPath())

	currentSection := ""
	modelProvider := ""

	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)

		// Track TOML sections
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			currentSection = strings.Trim(trimmed, "[]")
			continue
		}

		// Top-level fields
		if currentSection == "" {
			if val, ok := codexParseTOMLValue(line, "model_provider"); ok {
				modelProvider = val
			}
			if val, ok := codexParseTOMLValue(line, "model"); ok && !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(trimmed, "model")), "=")), "_") {
				if val != "" {
					cfg.Models = append(cfg.Models, store.ModelConfig{
						ModelID: val, EnvKey: "model", Enabled: true, IsDefault: true,
					})
				}
			}
		}

		// Provider section: read base_url
		if modelProvider != "" && currentSection == "model_providers."+modelProvider {
			if val, ok := codexParseTOMLValue(line, "base_url"); ok && val != "" {
				cfg.BaseURL = val
			}
		}
	}

	return cfg, nil
}

func (c *Codex) DefaultModels() []string {
	return []string{"o3", "o4-mini", "gpt-5", "gpt-5-mini", "gpt-5-nano"}
}
