package config

import (
	"fmt"

	"apichg/internal/agent"
	"apichg/internal/store"
)

// SyncResult holds the outcome of syncing one agent.
type SyncResult struct {
	AgentID string
	Skipped bool   // true if agent not initialized
	Error   string // empty on success
}

// ApplyToAll syncs a provider's configuration to all registered agents.
func ApplyToAll(store *store.Store, providerID string, registry *agent.Registry) []SyncResult {
	var results []SyncResult

	for _, adapter := range registry.ListAdapters() {
		result := SyncResult{AgentID: adapter.ID()}

		if !adapter.IsInitialized() {
			result.Skipped = true
			results = append(results, result)
			continue
		}

		cfg, err := store.GetAgentConfig(providerID, adapter.ID())
		if err != nil {
			// No config for this agent in this provider — skip
			result.Skipped = true
			results = append(results, result)
			continue
		}

		// Backup existing config
		if err := Backup(adapter.ConfigPath()); err != nil {
			result.Error = fmt.Sprintf("backup failed: %v", err)
			results = append(results, result)
			continue
		}

		// Apply new config
		if err := adapter.Apply(*cfg); err != nil {
			result.Error = fmt.Sprintf("apply failed: %v", err)
			results = append(results, result)
			continue
		}

		results = append(results, result)
	}

	return results
}
