package detect

import (
	"os"

	"apichg/internal/agent"
)

// DetectResult records the detection status for a single agent.
type DetectResult struct {
	AgentID      string
	Initialized  bool
	ConfigPath   string
}

// InstalledAgents scans the agent registry and returns which agents are initialized.
func InstalledAgents(registry *agent.Registry) []DetectResult {
	var results []DetectResult
	for _, a := range registry.ListAdapters() {
		_, err := os.Stat(a.ConfigPath())
		results = append(results, DetectResult{
			AgentID:     a.ID(),
			Initialized: err == nil,
			ConfigPath:  a.ConfigPath(),
		})
	}
	return results
}
