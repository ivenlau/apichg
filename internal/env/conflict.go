package env

import (
	"os"
	"strings"
)

// Conflict represents an environment variable that may conflict with apichg.
type Conflict struct {
	Name    string
	Current string
	Source  string // e.g. "~/.zshrc", "~/.bashrc", "system"
}

// AgentEnvVars maps agent IDs to their relevant environment variables.
var AgentEnvVars = map[string][]string{
	"claude":   {"ANTHROPIC_API_KEY", "ANTHROPIC_BASE_URL", "CLAUDE_MODEL"},
	"codex":    {"OPENAI_API_KEY", "OPENAI_BASE_URL"},
	"gemini":   {"GEMINI_API_KEY"},
	"opencode": {"OPENAI_API_KEY", "ANTHROPIC_API_KEY"},
	"hermes":   {"ANTHROPIC_API_KEY", "OPENAI_API_KEY"},
	"openclaw": {"ANTHROPIC_API_KEY", "OPENAI_API_KEY"},
}

// CheckConflicts checks for environment variables that may override apichg's configuration.
func CheckConflicts(agentID string) []Conflict {
	var conflicts []Conflict
	vars, ok := AgentEnvVars[agentID]
	if !ok {
		// Check all known vars
		for _, v := range AgentEnvVars {
			vars = append(vars, v...)
		}
	}

	seen := make(map[string]bool)
	for _, name := range vars {
		if seen[name] {
			continue
		}
		seen[name] = true

		val, exists := os.LookupEnv(name)
		if !exists {
			continue
		}

		conflicts = append(conflicts, Conflict{
			Name:    name,
			Current: maskValue(val),
			Source:  "environment",
		})
	}
	return conflicts
}

func maskValue(v string) string {
	if len(v) <= 8 {
		return strings.Repeat("*", len(v))
	}
	return v[:4] + "..." + v[len(v)-4:]
}
