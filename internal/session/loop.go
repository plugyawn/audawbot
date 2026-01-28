// Package session provides the core agentic loop for MogDAW
package session

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/progyan/mogdaw/internal/agents"
	"github.com/progyan/mogdaw/internal/agents/composer"
	"github.com/progyan/mogdaw/internal/agents/engineer"
	"github.com/progyan/mogdaw/internal/agents/mixer"
	"github.com/progyan/mogdaw/internal/agents/productmanager"
	"github.com/progyan/mogdaw/internal/agents/ux"
	"github.com/progyan/mogdaw/internal/bus"
)

// Orchestrator coordinates the multi-agent system
type Orchestrator struct {
	session  *Session
	registry *agents.Registry
	maxTurns int
}

// NewOrchestrator creates a new orchestrator
func NewOrchestrator(session *Session) *Orchestrator {
	// Create and register all agents
	registry := agents.NewRegistry()
	registry.Register(productmanager.New())
	registry.Register(composer.New())
	registry.Register(engineer.New())
	registry.Register(mixer.New())
	registry.Register(ux.New())

	return &Orchestrator{
		session:  session,
		registry: registry,
		maxTurns: 10, // Maximum agentic turns per request
	}
}

// ProcessInput processes user input through the multi-agent system
func (o *Orchestrator) ProcessInput(ctx context.Context, userInput string) error {
	o.session.SetState(StateProcessing)
	o.session.AddMessage("user", userInput, true)

	// Create initial task for PM
	task := agents.Task{
		ID:          uuid.New().String(),
		Type:        "interpret",
		Description: userInput,
		Input: map[string]interface{}{
			"user_input": userInput,
		},
		Context: &agents.TaskContext{
			SessionID: o.session.ID,
		},
	}

	// Start with the Product Manager
	currentRole := agents.RoleProductManager
	turn := 0

	for turn < o.maxTurns {
		turn++

		// Get the agent
		agent, ok := o.registry.Get(currentRole)
		if !ok {
			return fmt.Errorf("agent %s not found", currentRole)
		}

		// Update agent status
		o.session.SetAgentStatus(currentRole, bus.AgentStatusWorking)

		// Execute the task
		result, err := agent.Execute(ctx, task)

		// Update agent status
		if err != nil {
			o.session.SetAgentStatus(currentRole, bus.AgentStatusError)
			return fmt.Errorf("agent %s error: %w", currentRole, err)
		}

		if !result.Success {
			o.session.SetAgentStatus(currentRole, bus.AgentStatusError)
			return fmt.Errorf("agent %s failed: %s", currentRole, result.Error)
		}

		o.session.SetAgentStatus(currentRole, bus.AgentStatusComplete)

		// Check if we have a next task
		if result.NextTask == nil {
			// No more tasks - we're done
			break
		}

		// Determine next agent
		nextRole := o.determineNextAgent(result)
		if nextRole == "" {
			break
		}

		// Prepare next task
		task = *result.NextTask
		if task.Context == nil {
			task.Context = &agents.TaskContext{
				SessionID: o.session.ID,
			}
		}
		task.Context.PreviousOutput = result.Output
		currentRole = nextRole

		// Small delay to avoid overwhelming
		time.Sleep(100 * time.Millisecond)
	}

	// Reset agent statuses to idle
	for _, role := range o.registry.Roles() {
		if o.session.GetAgentStatus(role) != bus.AgentStatusError {
			o.session.SetAgentStatus(role, bus.AgentStatusIdle)
		}
	}

	o.session.SetState(StateIdle)
	return nil
}

// determineNextAgent determines which agent should handle the next task
func (o *Orchestrator) determineNextAgent(result *agents.TaskResult) agents.AgentRole {
	// Check if result specifies next agent
	if delegateTo, ok := result.Output["delegate_to"].(string); ok {
		return agents.AgentRole(delegateTo)
	}

	// Check next task type
	if result.NextTask != nil {
		switch result.NextTask.Type {
		case "interpret", "delegate":
			return agents.RoleProductManager
		case "compose", "analyze", "structure", "theory":
			return agents.RoleComposer
		case "generate_code", "execute", "samples":
			return agents.RoleEngineer
		case "mix", "stems", "effects", "master":
			return agents.RoleMixer
		case "feedback", "clarify", "confirm", "explain":
			return agents.RoleUX
		}
	}

	return ""
}

// GetAgentStatuses returns the current status of all agents
func (o *Orchestrator) GetAgentStatuses() map[agents.AgentRole]bus.AgentStatus {
	statuses := make(map[agents.AgentRole]bus.AgentStatus)
	for _, role := range o.registry.Roles() {
		statuses[role] = o.session.GetAgentStatus(role)
	}
	return statuses
}

// GetSession returns the current session
func (o *Orchestrator) GetSession() *Session {
	return o.session
}

// Pause pauses the orchestration
func (o *Orchestrator) Pause() {
	o.session.SetState(StatePaused)
}

// Resume resumes the orchestration
func (o *Orchestrator) Resume() {
	o.session.SetState(StateIdle)
}
