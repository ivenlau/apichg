package agent

// Registry holds all available agent adapters.
type Registry struct {
	adapters map[string]Adapter
	order    []string // preserve insertion order
}

// NewRegistry creates a registry and registers all supported agents.
func NewRegistry() *Registry {
	r := &Registry{
		adapters: make(map[string]Adapter),
		order:    make([]string, 0, 6),
	}
	r.register(NewClaude())
	r.register(NewCodex())
	r.register(NewGemini())
	r.register(NewOpenCode())
	r.register(NewHermes())
	r.register(NewOpenClaw())
	return r
}

func (r *Registry) register(a Adapter) {
	r.adapters[a.ID()] = a
	r.order = append(r.order, a.ID())
}

// Get returns the adapter for a given agent ID, or nil if not found.
func (r *Registry) Get(id string) Adapter {
	return r.adapters[id]
}

// List returns all agent IDs in registration order.
func (r *Registry) List() []string {
	return append([]string{}, r.order...)
}

// ListAdapters returns all adapters in registration order.
func (r *Registry) ListAdapters() []Adapter {
	result := make([]Adapter, len(r.order))
	for i, id := range r.order {
		result[i] = r.adapters[id]
	}
	return result
}

// DefaultAgent returns the first registered agent ID.
func (r *Registry) DefaultAgent() string {
	if len(r.order) > 0 {
		return r.order[0]
	}
	return ""
}

// NextAgent returns the agent ID that comes after the given one (for Tab cycling).
func (r *Registry) NextAgent(current string) string {
	for i, id := range r.order {
		if id == current {
			return r.order[(i+1)%len(r.order)]
		}
	}
	return r.DefaultAgent()
}
