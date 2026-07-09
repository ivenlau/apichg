package agent

import (
	"os"
	"path/filepath"
	"strings"

	"apichg/internal/store"
)

// Hermes adapter for ~/.hermes/config.yaml
type Hermes struct {
	home string
}

func NewHermes() *Hermes {
	home, _ := os.UserHomeDir()
	return &Hermes{home: home}
}

func (h *Hermes) ID() string     { return "hermes" }
func (h *Hermes) Name() string   { return "Hermes" }
func (h *Hermes) Icon() string   { return "🦋" }
func (h *Hermes) ConfigPath() string {
	return filepath.Join(h.home, ".hermes", "config.yaml")
}
func (h *Hermes) IsInitialized() bool {
	_, err := os.Stat(h.ConfigPath())
	return err == nil
}
func (h *Hermes) Apply(cfg store.AgentConfig) error {
	var lines []string
	if h.IsInitialized() {
		data, _ := os.ReadFile(h.ConfigPath())
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(line)
			if !strings.HasPrefix(trimmed, "api_key:") &&
				!strings.HasPrefix(trimmed, "base_url:") &&
				!strings.HasPrefix(trimmed, "model:") {
				lines = append(lines, line)
			}
		}
	}
	if cfg.APIKey != "" {
		lines = append(lines, "api_key: \""+cfg.APIKey+"\"")
	}
	if cfg.BaseURL != "" {
		lines = append(lines, "base_url: \""+cfg.BaseURL+"\"")
	}
	for _, m := range cfg.Models {
		if m.IsDefault && m.Enabled {
			lines = append(lines, "model: \""+m.ModelID+"\"")
			break
		}
	}
	dir := filepath.Dir(h.ConfigPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	out := strings.Join(lines, "\n") + "\n"
	tmp := h.ConfigPath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(out), 0600); err != nil {
		return err
	}
	return os.Rename(tmp, h.ConfigPath())
}
func (h *Hermes) ReadConfig() (store.AgentConfig, error) {
	cfg := store.AgentConfig{AgentID: "hermes", Enabled: true}
	if !h.IsInitialized() {
		return cfg, nil
	}
	data, _ := os.ReadFile(h.ConfigPath())
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if after, ok := strings.CutPrefix(trimmed, "api_key:"); ok {
			cfg.APIKey = strings.Trim(after, " \"")
		}
		if after, ok := strings.CutPrefix(trimmed, "base_url:"); ok {
			cfg.BaseURL = strings.Trim(after, " \"")
		}
		if after, ok := strings.CutPrefix(trimmed, "model:"); ok && !strings.HasPrefix(after, "_") {
			modelID := strings.Trim(after, " \"")
			if modelID != "" {
				cfg.Models = append(cfg.Models, store.ModelConfig{
					ModelID: modelID, EnvKey: "model", Enabled: true, IsDefault: true,
				})
			}
		}
	}
	return cfg, nil
}

func (h *Hermes) DefaultModels() []string {
	return []string{"claude-sonnet-4", "gpt-5", "gemini-2.5-pro"}
}
