// Package agents provides the multi-agent system for MogDAW
package agents

import (
	"context"
	"fmt"

	"github.com/progyan/mogdaw/internal/bus"
)

// AgentRole represents the role of an agent
type AgentRole string

const (
	RoleProductManager AgentRole = "pm"
	RoleComposer       AgentRole = "composer"
	RoleEngineer       AgentRole = "engineer"
	RoleMixer          AgentRole = "mixer"
	RoleUX             AgentRole = "ux"
)

// AgentIcon returns the display icon for an agent role
func (r AgentRole) Icon() string {
	switch r {
	case RoleProductManager:
		return "PM"
	case RoleComposer:
		return "CO"
	case RoleEngineer:
		return "EN"
	case RoleMixer:
		return "MX"
	case RoleUX:
		return "UX"
	default:
		return "??"
	}
}

// AgentColor returns the color code for an agent role
func (r AgentRole) Color() string {
	switch r {
	case RoleProductManager:
		return "#ff6b6b" // red
	case RoleComposer:
		return "#4ecdc4" // teal
	case RoleEngineer:
		return "#ffe66d" // yellow
	case RoleMixer:
		return "#95e1d3" // mint
	case RoleUX:
		return "#dda0dd" // plum
	default:
		return "#666666" // gray
	}
}

// Task represents a task for an agent
type Task struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	Input       map[string]interface{} `json:"input"`
	Context     *TaskContext           `json:"context,omitempty"`
}

// TaskContext provides additional context for a task
type TaskContext struct {
	SessionID      string                 `json:"session_id"`
	PreviousOutput map[string]interface{} `json:"previous_output,omitempty"`
	AudioAnalysis  map[string]interface{} `json:"audio_analysis,omitempty"`
	UserPrefs      map[string]interface{} `json:"user_prefs,omitempty"`
}

// TaskResult represents the result of a task
type TaskResult struct {
	TaskID  string                 `json:"task_id"`
	Success bool                   `json:"success"`
	Output  map[string]interface{} `json:"output"`
	Error   string                 `json:"error,omitempty"`
	NextTask *Task                  `json:"next_task,omitempty"`
}

// Agent is the interface that all agents must implement
type Agent interface {
	// Role returns the agent's role
	Role() AgentRole

	// Name returns the agent's display name
	Name() string

	// Description returns a description of the agent's capabilities
	Description() string

	// SystemPrompt returns the agent's system prompt for LLM calls
	SystemPrompt() string

	// Tools returns the list of tool names this agent can use
	Tools() []string

	// Execute processes a task and returns the result
	Execute(ctx context.Context, task Task) (*TaskResult, error)

	// CanHandle returns true if this agent can handle the given task type
	CanHandle(taskType string) bool
}

// BaseAgent provides common functionality for all agents
type BaseAgent struct {
	role        AgentRole
	name        string
	description string
	tools       []string
	taskTypes   []string
}

// NewBaseAgent creates a new base agent
func NewBaseAgent(role AgentRole, name, description string, tools, taskTypes []string) *BaseAgent {
	return &BaseAgent{
		role:        role,
		name:        name,
		description: description,
		tools:       tools,
		taskTypes:   taskTypes,
	}
}

// Role returns the agent's role
func (a *BaseAgent) Role() AgentRole {
	return a.role
}

// Name returns the agent's display name
func (a *BaseAgent) Name() string {
	return a.name
}

// Description returns a description of the agent's capabilities
func (a *BaseAgent) Description() string {
	return a.description
}

// Tools returns the list of tool names this agent can use
func (a *BaseAgent) Tools() []string {
	return a.tools
}

// CanHandle returns true if this agent can handle the given task type
func (a *BaseAgent) CanHandle(taskType string) bool {
	for _, t := range a.taskTypes {
		if t == taskType || t == "*" {
			return true
		}
	}
	return false
}

// EmitStatus emits an agent status event
func (a *BaseAgent) EmitStatus(status bus.AgentStatus, message string) {
	bus.Emit(bus.EventAgentStarted, string(a.role), map[string]interface{}{
		"agent_id":   string(a.role),
		"agent_name": a.name,
		"status":     status,
		"message":    message,
	})
}

// EmitMessage emits a chat message from this agent
func (a *BaseAgent) EmitMessage(content string) {
	bus.Emit(bus.EventChatMessage, string(a.role), map[string]interface{}{
		"from":    fmt.Sprintf("[%s]", a.role.Icon()),
		"content": content,
		"is_user": false,
	})
}
