package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"
)

// Store wraps SQLite operations for providers, agent configs, and models.
type Store struct {
	db *sql.DB
}

// NewStore creates a Store backed by the given database connection.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func genID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ─── Provider CRUD ────────────────────────────────────────────────────────

// CreateProvider inserts a new provider and its agent configs/models.
func (s *Store) CreateProvider(p *Provider) error {
	if p.ID == "" {
		p.ID = genID()
	}
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		"INSERT INTO providers (id, agent_id, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		p.ID, p.AgentID, p.Name, p.Description, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return err
	}

	for i := range p.Agents {
		p.Agents[i].ProviderID = p.ID
		if err := s.insertAgentConfig(tx, &p.Agents[i]); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetProvider retrieves a provider by ID, including its agent configs and models.
func (s *Store) GetProvider(id string) (*Provider, error) {
	p := &Provider{}
	err := s.db.QueryRow(
		"SELECT id, agent_id, name, description, created_at, updated_at FROM providers WHERE id = ?", id,
	).Scan(&p.ID, &p.AgentID, &p.Name, &p.Description, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}

	agents, err := s.listAgentConfigs(id)
	if err != nil {
		return nil, err
	}
	p.Agents = agents
	return p, nil
}

// ListProviders returns providers for a specific agent (lighter query).
func (s *Store) ListProviders(agentID string) ([]Provider, error) {
	rows, err := s.db.Query(
		"SELECT id, agent_id, name, description, created_at, updated_at FROM providers WHERE agent_id = ? ORDER BY name",
		agentID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var providers []Provider
	for rows.Next() {
		var p Provider
		if err := rows.Scan(&p.ID, &p.AgentID, &p.Name, &p.Description, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		providers = append(providers, p)
	}
	return providers, rows.Err()
}

// UpdateProvider updates provider metadata and replaces agent configs.
func (s *Store) UpdateProvider(p *Provider) error {
	p.UpdatedAt = time.Now()

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		"UPDATE providers SET name = ?, description = ?, updated_at = ? WHERE id = ?",
		p.Name, p.Description, p.UpdatedAt, p.ID,
	)
	if err != nil {
		return err
	}

	// Replace agent configs: delete old, insert new
	if _, err := tx.Exec("DELETE FROM agent_configs WHERE provider_id = ?", p.ID); err != nil {
		return err
	}
	for i := range p.Agents {
		p.Agents[i].ProviderID = p.ID
		if err := s.insertAgentConfig(tx, &p.Agents[i]); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// DeleteProvider removes a provider and all its related configs.
func (s *Store) DeleteProvider(id string) error {
	_, err := s.db.Exec("DELETE FROM providers WHERE id = ?", id)
	return err
}

// ─── Agent Config ─────────────────────────────────────────────────────────

func (s *Store) insertAgentConfig(tx *sql.Tx, a *AgentConfig) error {
	res, err := tx.Exec(
		`INSERT INTO agent_configs (provider_id, agent_id, enabled, api_key, api_token, base_url, env_vars)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		a.ProviderID, a.AgentID, boolToInt(a.Enabled),
		a.APIKey, a.APIToken, a.BaseURL, a.EnvVarsJSON(),
	)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	a.ID = id

	// Insert models
	for j := range a.Models {
		m := &a.Models[j]
		m.AgentConfigID = id
		if _, err := tx.Exec(
			`INSERT INTO model_configs (agent_config_id, model_id, env_key, alias, enabled, is_default, max_tokens, temperature)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			m.AgentConfigID, m.ModelID, m.EnvKey, m.Alias,
			boolToInt(m.Enabled), boolToInt(m.IsDefault), m.MaxTokens, m.Temperature,
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) listAgentConfigs(providerID string) ([]AgentConfig, error) {
	rows, err := s.db.Query(
		`SELECT id, provider_id, agent_id, enabled, api_key, api_token, base_url, env_vars
		 FROM agent_configs WHERE provider_id = ?`,
		providerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Collect all agent configs first (can't query inside a rows loop with single connection)
	var configs []AgentConfig
	for rows.Next() {
		var a AgentConfig
		var envVarsStr string
		if err := rows.Scan(
			&a.ID, &a.ProviderID, &a.AgentID, &a.Enabled,
			&a.APIKey, &a.APIToken, &a.BaseURL, &envVarsStr,
		); err != nil {
			return nil, err
		}
		a.SetEnvVarsJSON(envVarsStr)
		configs = append(configs, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Now fetch models for each config (rows are already closed)
	for i := range configs {
		models, err := s.listModelConfigs(configs[i].ID)
		if err != nil {
			return nil, err
		}
		configs[i].Models = models
	}
	return configs, nil
}

// GetAgentConfig returns the agent config for a specific provider+agent combination.
func (s *Store) GetAgentConfig(providerID, agentID string) (*AgentConfig, error) {
	a := &AgentConfig{}
	var envVarsStr string
	err := s.db.QueryRow(
		`SELECT id, provider_id, agent_id, enabled, api_key, api_token, base_url, env_vars
		 FROM agent_configs WHERE provider_id = ? AND agent_id = ?`,
		providerID, agentID,
	).Scan(&a.ID, &a.ProviderID, &a.AgentID, &a.Enabled, &a.APIKey, &a.APIToken, &a.BaseURL, &envVarsStr)
	if err != nil {
		return nil, err
	}
	a.SetEnvVarsJSON(envVarsStr)
	models, err := s.listModelConfigs(a.ID)
	if err != nil {
		return nil, err
	}
	a.Models = models
	return a, nil
}

func (s *Store) listModelConfigs(agentConfigID int64) ([]ModelConfig, error) {
	rows, err := s.db.Query(
		`SELECT id, agent_config_id, model_id, env_key, alias, enabled, is_default, max_tokens, temperature
		 FROM model_configs WHERE agent_config_id = ?`,
		agentConfigID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var models []ModelConfig
	for rows.Next() {
		var m ModelConfig
		if err := rows.Scan(
			&m.ID, &m.AgentConfigID, &m.ModelID, &m.EnvKey,
			&m.Alias, &m.Enabled, &m.IsDefault, &m.MaxTokens, &m.Temperature,
		); err != nil {
			return nil, err
		}
		models = append(models, m)
	}
	return models, rows.Err()
}

// ─── Current Provider ─────────────────────────────────────────────────────

// SetCurrentProvider sets the currently active provider for an agent.
func (s *Store) SetCurrentProvider(agentID, providerID string) error {
	_, err := s.db.Exec(
		"INSERT INTO current_provider (agent_id, provider_id) VALUES (?, ?) ON CONFLICT(agent_id) DO UPDATE SET provider_id = ?",
		agentID, providerID, providerID,
	)
	return err
}

// GetCurrentProviderID returns the ID of the currently active provider for an agent.
func (s *Store) GetCurrentProviderID(agentID string) (string, error) {
	var id string
	err := s.db.QueryRow("SELECT provider_id FROM current_provider WHERE agent_id = ?", agentID).Scan(&id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return id, err
}

// ─── Helpers ──────────────────────────────────────────────────────────────

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
