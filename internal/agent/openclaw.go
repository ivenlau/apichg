package agent

import (
	"encoding/json"
	"os"
	"path/filepath"

	"apichg/internal/store"
)

// OpenClaw adapter for ~/.openclaw/openclaw.json
type OpenClaw struct {
	home string
}

type openclawConfig struct {
	APIKey  string `json:"api_key,omitempty"`
	BaseURL string `json:"base_url,omitempty"`
	Model   string `json:"model,omitempty"`
}

func NewOpenClaw() *OpenClaw {
	home, _ := os.UserHomeDir()
	return &OpenClaw{home: home}
}

func (o *OpenClaw) ID() string     { return "openclaw" }
func (o *OpenClaw) Name() string   { return "OpenClaw" }
func (o *OpenClaw) Icon() string   { return "🦾" }
func (o *OpenClaw) ConfigPath() string {
	return filepath.Join(o.home, ".openclaw", "openclaw.json")
}
func (o *OpenClaw) IsInitialized() bool {
	_, err := os.Stat(o.ConfigPath())
	return err == nil
}
func (o *OpenClaw) Apply(cfg store.AgentConfig) error {
	config := openclawConfig{}
	if o.IsInitialized() {
		data, _ := os.ReadFile(o.ConfigPath())
		json.Unmarshal(data, &config)
	}
	if cfg.APIKey != "" {
		config.APIKey = cfg.APIKey
	}
	if cfg.BaseURL != "" {
		config.BaseURL = cfg.BaseURL
	}
	for _, m := range cfg.Models {
		if m.IsDefault && m.Enabled {
			config.Model = m.ModelID
			break
		}
	}
	dir := filepath.Dir(o.ConfigPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return atomicWriteJSON(o.ConfigPath(), config)
}
func (o *OpenClaw) ReadConfig() (store.AgentConfig, error) {
	cfg := store.AgentConfig{AgentID: "openclaw", Enabled: true}
	if !o.IsInitialized() {
		return cfg, nil
	}
	data, _ := os.ReadFile(o.ConfigPath())
	var c openclawConfig
	json.Unmarshal(data, &c)
	cfg.APIKey = c.APIKey
	cfg.BaseURL = c.BaseURL
	if c.Model != "" {
		cfg.Models = append(cfg.Models, store.ModelConfig{
			ModelID: c.Model, EnvKey: "model", Enabled: true, IsDefault: true,
		})
	}
	return cfg, nil
}

func (o *OpenClaw) DefaultModels() []string {
	return []string{"claude-sonnet-4", "gpt-5", "gemini-2.5-pro"}
}
