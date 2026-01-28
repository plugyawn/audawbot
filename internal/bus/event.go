// Package bus provides the event system for MogDAW
package bus

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// EventType represents the type of event
type EventType string

const (
	// Agent events
	EventAgentStarted   EventType = "agent.started"
	EventAgentCompleted EventType = "agent.completed"
	EventAgentError     EventType = "agent.error"
	EventAgentPaused    EventType = "agent.paused"

	// Session events
	EventSessionCreated EventType = "session.created"
	EventSessionUpdated EventType = "session.updated"
	EventSessionEnded   EventType = "session.ended"

	// Tool events
	EventToolExecuting EventType = "tool.executing"
	EventToolCompleted EventType = "tool.completed"
	EventToolError     EventType = "tool.error"

	// Audio events
	EventAudioPlaying  EventType = "audio.playing"
	EventAudioStopped  EventType = "audio.stopped"
	EventAudioAnalyzed EventType = "audio.analyzed"

	// UI events
	EventUIRefresh  EventType = "ui.refresh"
	EventUIMessage  EventType = "ui.message"
	EventUIProgress EventType = "ui.progress"

	// Chat events
	EventChatMessage EventType = "chat.message"
	EventChatInput   EventType = "chat.input"
)

// Event represents a bus event
type Event struct {
	ID        string                 `json:"id"`
	Type      EventType              `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Source    string                 `json:"source"`
	Data      map[string]interface{} `json:"data"`
}

// NewEvent creates a new event
func NewEvent(eventType EventType, source string, data map[string]interface{}) Event {
	return Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Timestamp: time.Now(),
		Source:    source,
		Data:      data,
	}
}

// JSON returns the event as JSON bytes
func (e Event) JSON() ([]byte, error) {
	return json.Marshal(e)
}

// AgentStatus represents the status of an agent
type AgentStatus string

const (
	AgentStatusIdle     AgentStatus = "idle"
	AgentStatusWorking  AgentStatus = "working"
	AgentStatusPaused   AgentStatus = "paused"
	AgentStatusError    AgentStatus = "error"
	AgentStatusComplete AgentStatus = "complete"
)

// AgentStatusData represents agent status event data
type AgentStatusData struct {
	AgentID   string      `json:"agent_id"`
	AgentName string      `json:"agent_name"`
	Status    AgentStatus `json:"status"`
	Message   string      `json:"message,omitempty"`
	Progress  float64     `json:"progress,omitempty"`
}

// ToolExecutionData represents tool execution event data
type ToolExecutionData struct {
	ToolName string                 `json:"tool_name"`
	Input    map[string]interface{} `json:"input"`
	Output   interface{}            `json:"output,omitempty"`
	Error    string                 `json:"error,omitempty"`
	Duration time.Duration          `json:"duration,omitempty"`
}

// ChatMessageData represents a chat message event data
type ChatMessageData struct {
	From    string `json:"from"`
	Content string `json:"content"`
	IsUser  bool   `json:"is_user"`
}
