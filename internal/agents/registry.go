package agents

import (
	"context"
	"fmt"
	"sync"
)

// Registry manages all registered agents
type Registry struct {
	mu     sync.RWMutex
	agents map[AgentRole]Agent
}

// NewRegistry creates a new agent registry
func NewRegistry() *Registry {
	return &Registry{
		agents: make(map[AgentRole]Agent),
	}
}

// Register registers an agent with the registry
func (r *Registry) Register(agent Agent) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	role := agent.Role()
	if _, exists := r.agents[role]; exists {
		return fmt.Errorf("agent with role %s already registered", role)
	}

	r.agents[role] = agent
	return nil
}

// Get returns an agent by role
func (r *Registry) Get(role AgentRole) (Agent, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	agent, ok := r.agents[role]
	return agent, ok
}

// GetByTaskType returns the first agent that can handle the given task type
func (r *Registry) GetByTaskType(taskType string) (Agent, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, agent := range r.agents {
		if agent.CanHandle(taskType) {
			return agent, true
		}
	}
	return nil, false
}

// All returns all registered agents
func (r *Registry) All() []Agent {
	r.mu.RLock()
	defer r.mu.RUnlock()

	agents := make([]Agent, 0, len(r.agents))
	for _, agent := range r.agents {
		agents = append(agents, agent)
	}
	return agents
}

// Roles returns all registered agent roles in display order
func (r *Registry) Roles() []AgentRole {
	return []AgentRole{
		RoleProductManager,
		RoleComposer,
		RoleEngineer,
		RoleMixer,
		RoleUX,
	}
}

// ExecuteWithAgent executes a task with a specific agent
func (r *Registry) ExecuteWithAgent(ctx context.Context, role AgentRole, task Task) (*TaskResult, error) {
	agent, ok := r.Get(role)
	if !ok {
		return nil, fmt.Errorf("agent with role %s not found", role)
	}
	return agent.Execute(ctx, task)
}

// DefaultRegistry is the default global agent registry
var DefaultRegistry = NewRegistry()

// Register registers an agent with the default registry
func Register(agent Agent) error {
	return DefaultRegistry.Register(agent)
}

// Get returns an agent from the default registry
func Get(role AgentRole) (Agent, bool) {
	return DefaultRegistry.Get(role)
}

// All returns all agents from the default registry
func All() []Agent {
	return DefaultRegistry.All()
}
