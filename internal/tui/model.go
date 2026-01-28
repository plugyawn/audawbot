// Package tui provides the terminal user interface for MogDAW
package tui

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/progyan/mogdaw/internal/agents"
	"github.com/progyan/mogdaw/internal/bus"
	"github.com/progyan/mogdaw/internal/session"
	"github.com/progyan/mogdaw/internal/tools/builtin"
	"github.com/progyan/mogdaw/internal/tui/components"
	"github.com/progyan/mogdaw/internal/tui/styles"
)

// Model is the main Bubble Tea model for MogDAW
type Model struct {
	// Session and orchestrator
	session      *session.Session
	orchestrator *session.Orchestrator

	// UI state
	width        int
	height       int
	ready        bool
	quitting     bool

	// Components
	input       textinput.Model
	chatView    viewport.Model
	agentPanel  *components.AgentPanel
	timeline    *components.Timeline
	midiView    *components.MIDIView
	stemView    *components.StemView

	// Chat history for display
	chatMu       sync.RWMutex
	chatMessages []chatMessage

	// Current BPM for display
	bpm int

	// Processing state
	processing bool
	err        error
}

// chatMessage represents a message in the chat view
type chatMessage struct {
	from    string
	content string
	isUser  bool
}

// New creates a new TUI model
func New() *Model {
	// Create text input
	ti := textinput.New()
	ti.Placeholder = "Type a command or describe what you want to create..."
	ti.Focus()
	ti.CharLimit = 500
	ti.Width = 80

	// Create session and orchestrator
	sess := session.NewSession()
	orch := session.NewOrchestrator(sess)

	m := &Model{
		session:      sess,
		orchestrator: orch,
		input:        ti,
		agentPanel:   components.NewAgentPanel(),
		timeline:     components.NewTimeline(),
		midiView:     components.NewMIDIView(),
		stemView:     components.NewStemView(),
		chatMessages: []chatMessage{},
		bpm:          120,
	}

	// Set up sample data for demo
	m.midiView.SetNotes(components.GenerateSampleNotes())

	// Show Sonic Pi connection info
	host, port, token := builtin.GetSonicPiConfig()
	tokenDisplay := token
	if len(token) > 10 {
		tokenDisplay = token[:10] + "..."
	}
	m.chatMessages = append(m.chatMessages, chatMessage{
		from:    "[SYS]",
		content: fmt.Sprintf("Sonic Pi: %s:%d (token: %s)", host, port, tokenDisplay),
		isUser:  false,
	})

	return m
}

// Init implements tea.Model
func (m *Model) Init() tea.Cmd {
	// Subscribe to events
	m.subscribeToEvents()

	return tea.Batch(
		textinput.Blink,
		tea.EnterAltScreen,
	)
}

// subscribeToEvents subscribes to bus events
func (m *Model) subscribeToEvents() {
	// Subscribe to chat messages
	bus.On(bus.EventChatMessage, func(e bus.Event) {
		if from, ok := e.Data["from"].(string); ok {
			if content, ok := e.Data["content"].(string); ok {
				isUser, _ := e.Data["is_user"].(bool)
				m.addChatMessage(from, content, isUser)
			}
		}
	})

	// Subscribe to agent status updates
	bus.On(bus.EventAgentStarted, func(e bus.Event) {
		if agentID, ok := e.Data["agent_id"].(string); ok {
			if status, ok := e.Data["status"].(bus.AgentStatus); ok {
				m.agentPanel.SetStatus(agents.AgentRole(agentID), status)
			}
		}
	})
}

// addChatMessage adds a message to the chat
func (m *Model) addChatMessage(from, content string, isUser bool) {
	m.chatMu.Lock()
	defer m.chatMu.Unlock()
	m.chatMessages = append(m.chatMessages, chatMessage{
		from:    from,
		content: content,
		isUser:  isUser,
	})
}

// Update implements tea.Model
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.quitting = true
			return m, tea.Quit

		case tea.KeyEnter:
			if !m.processing && m.input.Value() != "" {
				input := m.input.Value()
				m.input.SetValue("")

				// Handle special commands
				if input == "stop" || input == "/stop" {
					m.addChatMessage("user", input, true)
					cmds = append(cmds, m.stopPlayback())
				} else if input == "/fast" {
					m.addChatMessage("user", input, true)
					currentFast := builtin.IsFastMode()
					builtin.SetFastMode(!currentFast)
					if !currentFast {
						m.addChatMessage("[SYS]", "Fast mode ON (using Haiku)", false)
					} else {
						m.addChatMessage("[SYS]", "Fast mode OFF (using Sonnet)", false)
					}
				} else {
					m.processing = true
					// Add user message to chat
					m.addChatMessage("user", input, true)
					// Process input
					cmds = append(cmds, m.processInput(input))
				}
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Update component sizes
		m.input.Width = m.width - 4
		m.timeline.SetSize(m.width-6, 3)
		m.midiView.SetSize((m.width-4)/2, 8)
		m.stemView.SetWidth((m.width - 4) / 2)

		if !m.ready {
			m.chatView = viewport.New(m.width-4, 8)
			m.ready = true
		} else {
			m.chatView.Width = m.width - 4
			m.chatView.Height = 8
		}

	case processCompleteMsg:
		m.processing = false
		if msg.err != nil {
			m.err = msg.err
			m.addChatMessage("system", fmt.Sprintf("Error: %v", msg.err), false)
		}

	case errMsg:
		m.err = msg.err
		m.processing = false
	}

	// Update text input
	var inputCmd tea.Cmd
	m.input, inputCmd = m.input.Update(msg)
	cmds = append(cmds, inputCmd)

	// Update chat viewport
	m.chatView.SetContent(m.renderChatContent())

	return m, tea.Batch(cmds...)
}

// processCompleteMsg indicates processing is complete
type processCompleteMsg struct {
	err error
}

// errMsg indicates an error occurred
type errMsg struct {
	err error
}

// processInput processes user input through the orchestrator
func (m *Model) processInput(input string) tea.Cmd {
	return func() tea.Msg {
		err := m.orchestrator.ProcessInput(context.Background(), input)
		return processCompleteMsg{err: err}
	}
}

// stopPlayback stops Sonic Pi playback
func (m *Model) stopPlayback() tea.Cmd {
	return func() tea.Msg {
		err := builtin.StopAll()
		if err != nil {
			m.addChatMessage("[SYS]", fmt.Sprintf("Stop failed: %v", err), false)
		} else {
			m.addChatMessage("[SYS]", "Playback stopped.", false)
		}
		return nil
	}
}

// View implements tea.Model
func (m *Model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	if !m.ready {
		return "Initializing MogDAW..."
	}

	// Build the UI
	var sections []string

	// Header
	sections = append(sections, m.renderHeader())

	// Main content area
	mainContent := m.renderMainContent()
	sections = append(sections, mainContent)

	// Chat area
	sections = append(sections, m.renderChatArea())

	// Input area
	sections = append(sections, m.renderInputArea())

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// renderHeader renders the header bar
func (m *Model) renderHeader() string {
	title := styles.Title.Render("MOGDAW v0.1.0")

	// Agent indicators
	agentIndicators := m.agentPanel.View()

	// BPM display
	bpmDisplay := styles.Muted.Render(fmt.Sprintf("BPM:%d", m.bpm))

	// Calculate spacing
	titleWidth := lipgloss.Width(title)
	agentWidth := lipgloss.Width(agentIndicators)
	bpmWidth := lipgloss.Width(bpmDisplay)
	spacing := m.width - titleWidth - agentWidth - bpmWidth - 4

	if spacing < 0 {
		spacing = 0
	}

	header := title + strings.Repeat(" ", spacing) + agentIndicators + "  " + bpmDisplay

	return styles.Header.Width(m.width).Render(header)
}

// renderMainContent renders the main content area (timeline, MIDI, stems)
func (m *Model) renderMainContent() string {
	// Timeline panel
	timelineContent := m.timeline.View()
	timelinePanel := styles.Panel("TIMELINE", timelineContent, m.width-2)

	// MIDI and Stems side by side
	halfWidth := (m.width - 6) / 2

	midiContent := m.midiView.View()
	midiPanel := styles.Panel("MIDI", midiContent, halfWidth)

	stemContent := m.stemView.View()
	stemPanel := styles.Panel("STEMS", stemContent, halfWidth)

	bottomPanels := lipgloss.JoinHorizontal(lipgloss.Top, midiPanel, " ", stemPanel)

	return lipgloss.JoinVertical(lipgloss.Left, timelinePanel, bottomPanels)
}

// renderChatArea renders the chat message area
func (m *Model) renderChatArea() string {
	content := m.renderChatContent()

	// Create viewport content if chat is too long
	if len(m.chatMessages) > 6 {
		m.chatView.SetContent(content)
		content = m.chatView.View()
	}

	return styles.Panel("CHAT", content, m.width-2)
}

// renderChatContent renders the chat messages
func (m *Model) renderChatContent() string {
	m.chatMu.RLock()
	defer m.chatMu.RUnlock()

	if len(m.chatMessages) == 0 {
		return styles.Muted.Render("Welcome to MogDAW! Type a command to get started.")
	}

	lines := make([]string, 0, len(m.chatMessages))

	// Show last 6 messages
	start := 0
	if len(m.chatMessages) > 6 {
		start = len(m.chatMessages) - 6
	}

	for _, msg := range m.chatMessages[start:] {
		var line string
		if msg.isUser {
			line = styles.Prompt.Render("> ") + msg.content
		} else {
			fromStyle := getAgentStyle(msg.from)
			line = fromStyle.Render(msg.from) + " " + msg.content
		}
		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderInputArea renders the input area
func (m *Model) renderInputArea() string {
	prompt := styles.Prompt.Render("> ")

	var statusIndicator string
	if m.processing {
		statusIndicator = styles.Muted.Render(" [processing...]")
	}

	inputLine := prompt + m.input.View() + statusIndicator

	return styles.Footer.Width(m.width).Render(inputLine)
}

// getAgentStyle returns the style for an agent identifier
func getAgentStyle(from string) lipgloss.Style {
	switch from {
	case "[PM]":
		return styles.AgentPM
	case "[CO]":
		return styles.AgentComposer
	case "[EN]":
		return styles.AgentEngineer
	case "[MX]":
		return styles.AgentMixer
	case "[UX]":
		return styles.AgentUX
	default:
		return styles.Muted
	}
}
