package agent

import (
	"encoding/json"
	"os"
	"path/filepath"

	"apichg/internal/store"
)

// Gemini adapter for ~/.gemini/settings.json
type Gemini struct {
	home string
}

type geminiSettings struct {
	APIKey  string      `json:"apiKey,omitempty"`
	Model   geminiModel `json:"model,omitempty"`
	BaseURL string      `json:"base_url,omitempty"`
}

type geminiModel struct {
	Name string `json:"name,omitempty"`
}

func NewGemini() *Gemini {
	home, _ := os.UserHomeDir()
	return &Gemini{home: home}
}

func (g *Gemini) ID() string     { return "gemini" }
func (g *Gemini) Name() string   { return "Gemini CLI" }
func (g *Gemini) Icon() string   { return "✨" }
func (g *Gemini) ConfigPath() string {
	return filepath.Join(g.home, ".gemini", "settings.json")
}
func (g *Gemini) IsInitialized() bool {
	_, err := os.Stat(g.ConfigPath())
	return err == nil
}
func (g *Gemini) Apply(cfg store.AgentConfig) error {
	settings := geminiSettings{}
	if g.IsInitialized() {
		data, _ := os.ReadFile(g.ConfigPath())
		json.Unmarshal(data, &settings)
	}
	if cfg.APIKey != "" {
		settings.APIKey = cfg.APIKey
	}
	if cfg.BaseURL != "" {
		settings.BaseURL = cfg.BaseURL
	}
	for _, m := range cfg.Models {
		if m.IsDefault && m.Enabled {
			settings.Model = geminiModel{Name: m.ModelID}
			break
		}
	}
	dir := filepath.Dir(g.ConfigPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return atomicWriteJSON(g.ConfigPath(), settings)
}
func (g *Gemini) ReadConfig() (store.AgentConfig, error) {
	cfg := store.AgentConfig{AgentID: "gemini", Enabled: true}
	if !g.IsInitialized() {
		return cfg, nil
	}
	data, _ := os.ReadFile(g.ConfigPath())
	var s geminiSettings
	json.Unmarshal(data, &s)
	cfg.APIKey = s.APIKey
	cfg.BaseURL = s.BaseURL
	if s.Model.Name != "" {
		cfg.Models = append(cfg.Models, store.ModelConfig{
			ModelID: s.Model.Name, EnvKey: "model", Enabled: true, IsDefault: true,
		})
	}
	return cfg, nil
}

func (g *Gemini) DefaultModels() []string {
	return []string{"gemini-2.5-pro", "gemini-2.5-flash", "gemini-2.5-flash-lite"}
}
