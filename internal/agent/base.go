package agent

import "apichg/internal/store"

// Adapter represents a single AI Coding Agent's configuration interface.
// Each supported agent (Claude Code, Codex, Gemini, etc.) implements this.
type Adapter interface {
	// ID returns the agent's unique identifier (e.g., "claude", "codex").
	ID() string
	// Name returns the human-readable display name (e.g., "Claude Code").
	Name() string
	// Icon returns the emoji/icon for the agent.
	Icon() string
	// ConfigPath returns the path to the agent's real config file on disk.
	ConfigPath() string
	// IsInitialized returns true if the agent has been set up (config file exists).
	IsInitialized() bool
	// Apply writes the given agent config to the agent's real config file.
	// Must use atomic write (tmp + rename).
	Apply(cfg store.AgentConfig) error
	// ReadConfig reads the current configuration from the agent's config file
	// and returns it as an AgentConfig. Returns an error if the file doesn't exist
	// or can't be parsed.
	ReadConfig() (store.AgentConfig, error)
	// DefaultModels returns the list of well-known model IDs for this agent.
	DefaultModels() []string
}
