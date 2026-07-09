package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"apichg/internal/store"
)

// OpenCode adapter for ~/.config/opencode/opencode.json
type OpenCode struct {
	home string
}

func NewOpenCode() *OpenCode {
	home, _ := os.UserHomeDir()
	return &OpenCode{home: home}
}

func (o *OpenCode) ID() string     { return "opencode" }
func (o *OpenCode) Name() string   { return "OpenCode" }
func (o *OpenCode) Icon() string   { return "🔥" }
func (o *OpenCode) ConfigPath() string {
	return filepath.Join(o.home, ".config", "opencode", "opencode.json")
}
func (o *OpenCode) IsInitialized() bool {
	_, err := os.Stat(o.ConfigPath())
	return err == nil
}
// opencodeProviderName extracts the provider name from a model ID like "mify/mimo-v2.5-pro".
func opencodeProviderName(model string) string {
	if parts := strings.SplitN(model, "/", 2); len(parts) == 2 {
		return parts[0]
	}
	return ""
}

func (o *OpenCode) Apply(cfg store.AgentConfig) error {
	full := make(map[string]any)
	if o.IsInitialized() {
		data, _ := os.ReadFile(o.ConfigPath())
		json.Unmarshal(data, &full)
	}

	// Update model
	for _, m := range cfg.Models {
		if m.IsDefault && m.Enabled {
			full["model"] = m.ModelID
			break
		}
	}

	// Determine provider name from model ID
	providerName := ""
	if model, ok := full["model"].(string); ok {
		providerName = opencodeProviderName(model)
	}

	// Update provider options
	if providerName != "" {
		providers, _ := full["provider"].(map[string]any)
		if providers == nil {
			providers = make(map[string]any)
		}
		provider, _ := providers[providerName].(map[string]any)
		if provider == nil {
			provider = make(map[string]any)
		}
		options, _ := provider["options"].(map[string]any)
		if options == nil {
			options = make(map[string]any)
		}
		if cfg.APIKey != "" {
			options["apiKey"] = cfg.APIKey
		}
		if cfg.BaseURL != "" {
			options["baseURL"] = cfg.BaseURL
		}
		provider["options"] = options
		providers[providerName] = provider
		full["provider"] = providers
	}

	dir := filepath.Dir(o.ConfigPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return atomicWriteJSON(o.ConfigPath(), full)
}

func (o *OpenCode) ReadConfig() (store.AgentConfig, error) {
	cfg := store.AgentConfig{AgentID: "opencode", Enabled: true}
	if !o.IsInitialized() {
		return cfg, nil
	}
	data, _ := os.ReadFile(o.ConfigPath())
	var full map[string]any
	json.Unmarshal(data, &full)

	// Read model from top level
	if model, ok := full["model"].(string); ok && model != "" {
		cfg.Models = append(cfg.Models, store.ModelConfig{
			ModelID: model, EnvKey: "model", Enabled: true, IsDefault: true,
		})
		// Extract provider name and read its options
		if providerName := opencodeProviderName(model); providerName != "" {
			if providers, ok := full["provider"].(map[string]any); ok {
				if provider, ok := providers[providerName].(map[string]any); ok {
					if options, ok := provider["options"].(map[string]any); ok {
						if apiKey, ok := options["apiKey"].(string); ok {
							cfg.APIKey = apiKey
						}
						if baseURL, ok := options["baseURL"].(string); ok {
							cfg.BaseURL = baseURL
						}
					}
				}
			}
		}
	}

	return cfg, nil
}

func (o *OpenCode) DefaultModels() []string {
	return []string{"gpt-5", "gpt-5-mini", "claude-sonnet-4", "gemini-2.5-pro"}
}
