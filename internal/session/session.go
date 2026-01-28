// Package session provides session management for MogDAW
package session

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/progyan/mogdaw/internal/agents"
	"github.com/progyan/mogdaw/internal/bus"
)

// State represents the current session state
type State string

const (
	StateIdle       State = "idle"
	StateProcessing State = "processing"
	StatePaused     State = "paused"
	StateError      State = "error"
)

// Session represents a MogDAW session
type Session struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	State     State     `json:"state"`

	// Project data
	ProjectName string `json:"project_name"`
	BPM         int    `json:"bpm"`
	Key         string `json:"key"`

	// Audio state
	CurrentAudioPath string            `json:"current_audio_path,omitempty"`
	Stems            map[string]string `json:"stems,omitempty"`

	// Current Sonic Pi code (for editing)
	CurrentCode string `json:"current_code,omitempty"`

	// Conversation history
	Messages []ChatMessage `json:"messages"`

	// Agent states
	AgentStates map[agents.AgentRole]bus.AgentStatus `json:"agent_states"`

	mu sync.RWMutex
}

// ChatMessage represents a message in the conversation
type ChatMessage struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Role      string    `json:"role"` // "user" or agent role
	Content   string    `json:"content"`
	IsUser    bool      `json:"is_user"`
}

// NewSession creates a new session
func NewSession() *Session {
	s := &Session{
		ID:          uuid.New().String(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		State:       StateIdle,
		ProjectName: "Untitled",
		BPM:         120,
		Key:         "C minor",
		Messages:    make([]ChatMessage, 0),
		AgentStates: make(map[agents.AgentRole]bus.AgentStatus),
		Stems:       make(map[string]string),
	}

	// Initialize agent states
	for _, role := range []agents.AgentRole{
		agents.RoleProductManager,
		agents.RoleComposer,
		agents.RoleEngineer,
		agents.RoleMixer,
		agents.RoleUX,
	} {
		s.AgentStates[role] = bus.AgentStatusIdle
	}

	// Emit session created event
	bus.Emit(bus.EventSessionCreated, "session", map[string]interface{}{
		"session_id": s.ID,
	})

	return s
}

// AddMessage adds a message to the conversation
func (s *Session) AddMessage(role, content string, isUser bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	msg := ChatMessage{
		ID:        uuid.New().String(),
		Timestamp: time.Now(),
		Role:      role,
		Content:   content,
		IsUser:    isUser,
	}

	s.Messages = append(s.Messages, msg)
	s.UpdatedAt = time.Now()

	bus.Emit(bus.EventChatMessage, "session", map[string]interface{}{
		"from":    role,
		"content": content,
		"is_user": isUser,
	})
}

// SetAgentStatus sets the status of an agent
func (s *Session) SetAgentStatus(role agents.AgentRole, status bus.AgentStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.AgentStates[role] = status
	s.UpdatedAt = time.Now()
}

// GetAgentStatus returns the status of an agent
func (s *Session) GetAgentStatus(role agents.AgentRole) bus.AgentStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if status, ok := s.AgentStates[role]; ok {
		return status
	}
	return bus.AgentStatusIdle
}

// SetState sets the session state
func (s *Session) SetState(state State) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.State = state
	s.UpdatedAt = time.Now()

	bus.Emit(bus.EventSessionUpdated, "session", map[string]interface{}{
		"session_id": s.ID,
		"state":      state,
	})
}

// GetState returns the session state
func (s *Session) GetState() State {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.State
}

// SetBPM sets the BPM
func (s *Session) SetBPM(bpm int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.BPM = bpm
	s.UpdatedAt = time.Now()
}

// SetKey sets the musical key
func (s *Session) SetKey(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Key = key
	s.UpdatedAt = time.Now()
}

// SetStems sets the stem paths
func (s *Session) SetStems(stems map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Stems = stems
	s.UpdatedAt = time.Now()
}

// SetCurrentCode sets the currently playing Sonic Pi code
func (s *Session) SetCurrentCode(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.CurrentCode = code
	s.UpdatedAt = time.Now()
}

// GetCurrentCode returns the currently playing Sonic Pi code
func (s *Session) GetCurrentCode() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.CurrentCode
}

// GetRecentMessages returns the most recent n messages
func (s *Session) GetRecentMessages(n int) []ChatMessage {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(s.Messages) <= n {
		return s.Messages
	}
	return s.Messages[len(s.Messages)-n:]
}

// Manager manages sessions
type Manager struct {
	current *Session
	mu      sync.RWMutex
}

// NewManager creates a new session manager
func NewManager() *Manager {
	return &Manager{}
}

// Current returns the current session, creating one if needed
func (m *Manager) Current(ctx context.Context) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.current == nil {
		m.current = NewSession()
	}

	return m.current
}

// New creates a new session, replacing the current one
func (m *Manager) New(ctx context.Context) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.current = NewSession()
	return m.current
}
