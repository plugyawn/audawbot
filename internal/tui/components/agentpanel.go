// Package components provides TUI components for MogDAW
package components

import (
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/progyan/mogdaw/internal/agents"
	"github.com/progyan/mogdaw/internal/bus"
	"github.com/progyan/mogdaw/internal/tui/styles"
)

// AgentPanel displays the status of all agents
type AgentPanel struct {
	mu       sync.RWMutex
	statuses map[agents.AgentRole]bus.AgentStatus
	width    int
}

// NewAgentPanel creates a new agent panel
func NewAgentPanel() *AgentPanel {
	return &AgentPanel{
		statuses: make(map[agents.AgentRole]bus.AgentStatus),
		width:    40,
	}
}

// SetStatus sets the status of an agent
func (p *AgentPanel) SetStatus(role agents.AgentRole, status bus.AgentStatus) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.statuses[role] = status
}

// SetWidth sets the panel width
func (p *AgentPanel) SetWidth(width int) {
	p.width = width
}

// View renders the agent panel
func (p *AgentPanel) View() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	roles := []agents.AgentRole{
		agents.RoleProductManager,
		agents.RoleComposer,
		agents.RoleEngineer,
		agents.RoleMixer,
		agents.RoleUX,
	}

	indicators := ""
	for _, role := range roles {
		status := p.statuses[role]
		color := getAgentColor(role)
		active := status == bus.AgentStatusWorking

		indicator := styles.AgentIndicator(string(role.Icon()), color, active)
		indicators += indicator
	}

	return indicators
}

// getAgentColor returns the color for an agent role
func getAgentColor(role agents.AgentRole) lipgloss.Color {
	switch role {
	case agents.RoleProductManager:
		return styles.Colors.PM
	case agents.RoleComposer:
		return styles.Colors.Composer
	case agents.RoleEngineer:
		return styles.Colors.Engineer
	case agents.RoleMixer:
		return styles.Colors.Mixer
	case agents.RoleUX:
		return styles.Colors.UX
	default:
		return styles.Colors.Muted
	}
}

// AgentStatusIndicator renders a single agent status indicator with name
func AgentStatusIndicator(role agents.AgentRole, status bus.AgentStatus) string {
	color := getAgentColor(role)
	icon := role.Icon()

	var statusIcon string
	switch status {
	case bus.AgentStatusIdle:
		statusIcon = "○"
	case bus.AgentStatusWorking:
		statusIcon = "●"
	case bus.AgentStatusPaused:
		statusIcon = "◐"
	case bus.AgentStatusError:
		statusIcon = "✕"
	case bus.AgentStatusComplete:
		statusIcon = "✓"
	default:
		statusIcon = "?"
	}

	nameStyle := lipgloss.NewStyle().Foreground(color)
	iconStyle := lipgloss.NewStyle().Foreground(color)

	if status == bus.AgentStatusWorking {
		nameStyle = nameStyle.Bold(true)
		iconStyle = iconStyle.Bold(true)
	}

	return iconStyle.Render(statusIcon) + " " + nameStyle.Render(icon)
}
