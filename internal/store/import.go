package store

import "fmt"

// ImportResult holds the outcome of a first-launch import.
type ImportResult struct {
	ProviderName string
	AgentID      string
}

// ImportAgentConfig creates a default provider for a specific agent from its config.
// Each agent gets its own independent provider.
func ImportAgentConfig(s *Store, agentID string, cfg AgentConfig) (*ImportResult, error) {
	p := &Provider{
		AgentID:     agentID,
		Name:        "default",
		Description: "Auto-imported from " + agentID + " config",
		Agents:      []AgentConfig{cfg},
	}

	if err := s.CreateProvider(p); err != nil {
		return nil, fmt.Errorf("failed to create default provider for %s: %w", agentID, err)
	}

	s.SetCurrentProvider(agentID, p.ID)

	return &ImportResult{
		ProviderName: p.Name,
		AgentID:      agentID,
	}, nil
}
