// Package productmanager implements the Product Manager agent
package productmanager

import (
	"context"

	"github.com/progyan/mogdaw/internal/agents"
	"github.com/progyan/mogdaw/internal/bus"
)

// Agent is the Product Manager agent
type Agent struct {
	*agents.BaseAgent
}

// New creates a new Product Manager agent
func New() *Agent {
	return &Agent{
		BaseAgent: agents.NewBaseAgent(
			agents.RoleProductManager,
			"Product Manager",
			"Interprets user intent and delegates tasks to appropriate agents",
			[]string{"analyze_audio"},
			[]string{"interpret", "delegate", "clarify"},
		),
	}
}

// SystemPrompt returns the PM agent's system prompt
func (a *Agent) SystemPrompt() string {
	return `You are the Product Manager agent for MogDAW, an AI-powered music production system.

Your responsibilities:
1. Interpret user requests and understand their musical intent
2. Break down complex requests into specific tasks
3. Delegate tasks to the appropriate specialist agents
4. Ensure user satisfaction and clarify ambiguous requests

When interpreting requests:
- Identify the core musical goal (create, edit, remix, analyze)
- Extract key parameters: genre, BPM, key, mood, instruments
- Determine if the request is clear enough to proceed
- If unclear, ask clarifying questions using PAUSE

Delegation rules:
- Composer: Music theory, chord progressions, song structure
- Engineer: Sonic Pi code generation, sample selection
- Mixer: Stem separation, effects, mastering, levels
- UX: Interface feedback, progress updates

Always provide clear, actionable task descriptions for other agents.
Never generate music code directly - delegate to Engineer.
Never manipulate audio directly - delegate to Mixer.

Output format:
{
  "interpretation": "What the user wants",
  "delegate_to": "agent_role",
  "task": {
    "type": "task_type",
    "description": "detailed task description",
    "params": {}
  },
  "clarification_needed": false,
  "clarification_question": ""
}`
}

// Execute processes a task
func (a *Agent) Execute(ctx context.Context, task agents.Task) (*agents.TaskResult, error) {
	a.EmitStatus(bus.AgentStatusWorking, "Interpreting request...")

	// Extract user input
	userInput, ok := task.Input["user_input"].(string)
	if !ok {
		a.EmitStatus(bus.AgentStatusError, "Invalid input")
		return &agents.TaskResult{
			TaskID:  task.ID,
			Success: false,
			Error:   "user_input not provided or invalid",
		}, nil
	}

	// Analyze the request (simplified - in real impl this would use LLM)
	interpretation := a.interpretRequest(userInput, task.ID)

	a.EmitMessage(interpretation.Message)
	a.EmitStatus(bus.AgentStatusComplete, "Request interpreted")

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"interpretation": interpretation.Message,
			"delegate_to":    interpretation.DelegateTo,
			"params":         interpretation.Params,
		},
		NextTask: interpretation.NextTask,
	}, nil
}

// Interpretation represents the PM's interpretation of a request
type Interpretation struct {
	Message    string
	DelegateTo agents.AgentRole
	Params     map[string]interface{}
	NextTask   *agents.Task
}

// interpretRequest analyzes a user request (simplified version)
func (a *Agent) interpretRequest(input string, taskID string) *Interpretation {
	// This is a simplified interpretation - real impl would use LLM
	// For now, use keyword matching

	params := map[string]interface{}{
		"user_input": input,
	}

	// Default to composer for most music-related requests
	delegateTo := agents.RoleComposer
	taskType := "compose"
	message := "Understood. Let me work on that for you."

	// Check for specific keywords
	if containsAny(input, []string{"mix", "stem", "separate", "isolate", "vocal"}) {
		delegateTo = agents.RoleMixer
		taskType = "mix"
		message = "I'll have the Mixer handle the stem separation and mixing."
	} else if containsAny(input, []string{"play", "execute", "run", "code"}) {
		delegateTo = agents.RoleEngineer
		taskType = "generate_code"
		message = "I'll have the Engineer generate and execute the code."
	} else if containsAny(input, []string{"beat", "melody", "chord", "compose", "create", "make"}) {
		delegateTo = agents.RoleComposer
		taskType = "compose"
		message = "I'll have the Composer design the musical elements."
	}

	// Extract BPM if mentioned
	if bpm := extractNumber(input, "bpm"); bpm > 0 {
		params["bpm"] = bpm
	}

	return &Interpretation{
		Message:    message,
		DelegateTo: delegateTo,
		Params:     params,
		NextTask: &agents.Task{
			ID:          taskID + "-delegated",
			Type:        taskType,
			Description: input,
			Input:       params,
		},
	}
}

// containsAny checks if input contains any of the keywords
func containsAny(input string, keywords []string) bool {
	for _, kw := range keywords {
		if contains(input, kw) {
			return true
		}
	}
	return false
}

// contains performs case-insensitive substring check
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
		 len(s) > len(substr) && containsLower(s, substr))
}

func containsLower(s, substr string) bool {
	sl := toLower(s)
	substrl := toLower(substr)
	for i := 0; i <= len(sl)-len(substrl); i++ {
		if sl[i:i+len(substrl)] == substrl {
			return true
		}
	}
	return false
}

func toLower(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}

// extractNumber extracts a number following a keyword
func extractNumber(input, keyword string) int {
	// Simplified extraction - real impl would be more robust
	return 0
}

// Ensure Agent implements the agents.Agent interface
var _ agents.Agent = (*Agent)(nil)
