// Package ux implements the UX agent
package ux

import (
	"context"
	"fmt"

	"github.com/progyan/mogdaw/internal/agents"
	"github.com/progyan/mogdaw/internal/bus"
)

// Agent is the UX agent
type Agent struct {
	*agents.BaseAgent
}

// New creates a new UX agent
func New() *Agent {
	return &Agent{
		BaseAgent: agents.NewBaseAgent(
			agents.RoleUX,
			"UX",
			"Handles interface decisions and user feedback",
			[]string{}, // No tools - only communicates
			[]string{"feedback", "clarify", "confirm", "explain"},
		),
	}
}

// SystemPrompt returns the UX agent's system prompt
func (a *Agent) SystemPrompt() string {
	return `You are the UX agent for MogDAW, an AI-powered music production system.

Your responsibilities:
1. Provide clear, helpful feedback to users
2. Ask clarifying questions when needed
3. Explain what other agents are doing
4. Confirm destructive or important actions

Communication Guidelines:
- Be concise but informative
- Use musical terminology appropriately
- Provide progress updates for long operations
- Celebrate successes without being overly enthusiastic

Question Templates:
- "I need more details about [X]. Could you specify [options]?"
- "This will [action]. Are you sure you want to proceed?"
- "I found [X] possibilities. Which would you prefer: [options]?"

Progress Templates:
- "[Agent] is working on [task]..."
- "Step [X] of [Y] complete: [description]"
- "Almost done! Finalizing [task]..."

You have no tools - you only communicate with the user and coordinate
between agents. Never claim to perform technical actions.`
}

// Execute processes a UX task
func (a *Agent) Execute(ctx context.Context, task agents.Task) (*agents.TaskResult, error) {
	taskType := task.Type

	switch taskType {
	case "clarify":
		return a.handleClarification(ctx, task), nil
	case "confirm":
		return a.handleConfirmation(ctx, task), nil
	case "feedback":
		return a.handleFeedback(ctx, task), nil
	case "explain":
		return a.handleExplanation(ctx, task), nil
	default:
		return a.handleFeedback(ctx, task), nil
	}
}

// handleClarification handles clarification requests
func (a *Agent) handleClarification(ctx context.Context, task agents.Task) *agents.TaskResult {
	question, _ := task.Input["question"].(string)
	options, _ := task.Input["options"].([]string)

	message := question
	if len(options) > 0 {
		message += " Options: "
		for i, opt := range options {
			if i > 0 {
				message += ", "
			}
			message += opt
		}
	}

	a.EmitMessage(message)
	bus.Emit(bus.EventAgentPaused, string(a.Role()), map[string]interface{}{
		"reason":  "clarification",
		"message": message,
	})

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"status":   "waiting",
			"question": message,
		},
	}
}

// handleConfirmation handles confirmation requests
func (a *Agent) handleConfirmation(ctx context.Context, task agents.Task) *agents.TaskResult {
	action, _ := task.Input["action"].(string)
	warning, _ := task.Input["warning"].(string)

	message := fmt.Sprintf("This will %s.", action)
	if warning != "" {
		message += fmt.Sprintf(" Warning: %s.", warning)
	}
	message += " Proceed? (yes/no)"

	a.EmitMessage(message)
	bus.Emit(bus.EventAgentPaused, string(a.Role()), map[string]interface{}{
		"reason":  "confirmation",
		"message": message,
	})

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"status":  "waiting",
			"confirm": message,
		},
	}
}

// handleFeedback handles feedback tasks
func (a *Agent) handleFeedback(ctx context.Context, task agents.Task) *agents.TaskResult {
	message, _ := task.Input["message"].(string)
	feedbackType, _ := task.Input["type"].(string)

	if message == "" {
		message = task.Description
	}

	// Format message based on type
	switch feedbackType {
	case "success":
		message = fmt.Sprintf("Done! %s", message)
	case "error":
		message = fmt.Sprintf("Error: %s", message)
	case "progress":
		message = fmt.Sprintf("Working: %s", message)
	}

	a.EmitMessage(message)

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"delivered": true,
			"message":   message,
		},
	}
}

// handleExplanation handles explanation requests
func (a *Agent) handleExplanation(ctx context.Context, task agents.Task) *agents.TaskResult {
	topic, _ := task.Input["topic"].(string)
	context, _ := task.Input["context"].(string)

	explanation := a.getExplanation(topic, context)
	a.EmitMessage(explanation)

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"explanation": explanation,
		},
	}
}

// getExplanation returns an explanation for a topic
func (a *Agent) getExplanation(topic, context string) string {
	explanations := map[string]string{
		"stems": "Stems are individual tracks separated from a mixed song. MogDAW uses Demucs to extract drums, bass, vocals, and other elements.",
		"bpm":   "BPM (beats per minute) controls the tempo. Lo-fi typically uses 70-90 BPM, trap uses 130-150 BPM, and house uses 120-130 BPM.",
		"midi":  "MIDI is a digital representation of musical notes, including pitch, duration, and velocity. It's how MogDAW understands music structure.",
		"sonic_pi": "Sonic Pi is a live coding music synthesizer. MogDAW generates Sonic Pi code to create and play music.",
		"effects": "Effects modify sound characteristics. Common effects include reverb (space), delay (echo), compression (dynamics), and filters (frequency).",
	}

	if exp, ok := explanations[topic]; ok {
		return exp
	}

	return fmt.Sprintf("I can help explain %s. What specifically would you like to know?", topic)
}

// Ensure Agent implements the agents.Agent interface
var _ agents.Agent = (*Agent)(nil)
