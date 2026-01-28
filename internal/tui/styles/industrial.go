// Package styles provides the industrial monospace theme for MogDAW
package styles

import (
	"github.com/charmbracelet/lipgloss"
)

// Colors defines the industrial color palette
var Colors = struct {
	Background lipgloss.Color
	Foreground lipgloss.Color
	Accent     lipgloss.Color
	Border     lipgloss.Color
	Muted      lipgloss.Color
	Error      lipgloss.Color
	Success    lipgloss.Color

	// Agent colors
	PM       lipgloss.Color
	Composer lipgloss.Color
	Engineer lipgloss.Color
	Mixer    lipgloss.Color
	UX       lipgloss.Color
}{
	Background: lipgloss.Color("#0a0a0a"),
	Foreground: lipgloss.Color("#e0e0e0"),
	Accent:     lipgloss.Color("#00ff88"),
	Border:     lipgloss.Color("#333333"),
	Muted:      lipgloss.Color("#666666"),
	Error:      lipgloss.Color("#ff4444"),
	Success:    lipgloss.Color("#44ff44"),

	PM:       lipgloss.Color("#ff6b6b"),
	Composer: lipgloss.Color("#4ecdc4"),
	Engineer: lipgloss.Color("#ffe66d"),
	Mixer:    lipgloss.Color("#95e1d3"),
	UX:       lipgloss.Color("#dda0dd"),
}

// Base styles
var (
	// Base is the base style for all elements
	Base = lipgloss.NewStyle().
		Background(Colors.Background).
		Foreground(Colors.Foreground)

	// Title is the style for titles
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(Colors.Accent).
		Padding(0, 1)

	// Subtitle is the style for subtitles
	Subtitle = lipgloss.NewStyle().
		Foreground(Colors.Muted).
		Padding(0, 1)

	// Border is the style for bordered containers
	Border = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Colors.Border).
		Padding(0, 1)

	// DoubleBorder is the style for double-bordered containers
	DoubleBorder = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(Colors.Border).
			Padding(0, 1)

	// Header is the style for the header bar
	Header = lipgloss.NewStyle().
		Bold(true).
		Background(Colors.Background).
		Foreground(Colors.Foreground).
		Padding(0, 1).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(Colors.Border)

	// Footer is the style for the footer/input bar
	Footer = lipgloss.NewStyle().
		Background(Colors.Background).
		Foreground(Colors.Foreground).
		Padding(0, 1).
		Border(lipgloss.NormalBorder(), true, false, false, false).
		BorderForeground(Colors.Border)

	// Input is the style for input text
	Input = lipgloss.NewStyle().
		Foreground(Colors.Accent)

	// Prompt is the style for the prompt character
	Prompt = lipgloss.NewStyle().
		Foreground(Colors.Accent).
		Bold(true)

	// Muted is the style for muted text
	Muted = lipgloss.NewStyle().
		Foreground(Colors.Muted)

	// Error is the style for error messages
	Error = lipgloss.NewStyle().
		Foreground(Colors.Error)

	// Success is the style for success messages
	Success = lipgloss.NewStyle().
		Foreground(Colors.Success)
)

// Agent styles
var (
	// AgentPM is the style for PM agent
	AgentPM = lipgloss.NewStyle().
		Foreground(Colors.PM).
		Bold(true)

	// AgentComposer is the style for Composer agent
	AgentComposer = lipgloss.NewStyle().
			Foreground(Colors.Composer).
			Bold(true)

	// AgentEngineer is the style for Engineer agent
	AgentEngineer = lipgloss.NewStyle().
			Foreground(Colors.Engineer).
			Bold(true)

	// AgentMixer is the style for Mixer agent
	AgentMixer = lipgloss.NewStyle().
			Foreground(Colors.Mixer).
			Bold(true)

	// AgentUX is the style for UX agent
	AgentUX = lipgloss.NewStyle().
		Foreground(Colors.UX).
		Bold(true)
)

// AgentIndicator creates an agent indicator badge
func AgentIndicator(icon string, color lipgloss.Color, active bool) string {
	style := lipgloss.NewStyle().
		Foreground(color).
		Padding(0, 1)

	if active {
		style = style.Bold(true).Background(color).Foreground(Colors.Background)
	}

	return style.Render(icon)
}

// Panel creates a bordered panel with title
func Panel(title string, content string, width int) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(Colors.Muted).
		Bold(true)

	contentStyle := Border.
		Width(width).
		BorderTop(false)

	header := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder(), true, true, false, true).
		BorderForeground(Colors.Border).
		Width(width).
		Render("─ " + titleStyle.Render(title) + " ")

	return lipgloss.JoinVertical(lipgloss.Left, header, contentStyle.Render(content))
}

// ProgressBar creates a progress bar
func ProgressBar(progress float64, width int, label string) string {
	filled := int(progress * float64(width))
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	bar := ""
	for i := 0; i < width; i++ {
		if i < filled {
			bar += "█"
		} else {
			bar += "░"
		}
	}

	barStyle := lipgloss.NewStyle().Foreground(Colors.Accent)
	labelStyle := lipgloss.NewStyle().Foreground(Colors.Muted).Width(12)

	return labelStyle.Render(label) + " [" + barStyle.Render(bar) + "]"
}

// MeterBar creates a VU-style meter bar
func MeterBar(level float64, width int) string {
	filled := int(level * float64(width))
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	bar := ""
	greenZone := int(float64(width) * 0.6)
	yellowZone := int(float64(width) * 0.8)

	for i := 0; i < width; i++ {
		if i < filled {
			if i < greenZone {
				bar += lipgloss.NewStyle().Foreground(Colors.Success).Render("█")
			} else if i < yellowZone {
				bar += lipgloss.NewStyle().Foreground(Colors.Engineer).Render("█")
			} else {
				bar += lipgloss.NewStyle().Foreground(Colors.Error).Render("█")
			}
		} else {
			bar += lipgloss.NewStyle().Foreground(Colors.Border).Render("░")
		}
	}

	return "[" + bar + "]"
}

// Waveform creates an ASCII waveform visualization
func Waveform(samples []float64, width int) string {
	if len(samples) == 0 {
		return Muted.Render(repeat("─", width))
	}

	// Resample to fit width
	resampled := make([]float64, width)
	ratio := float64(len(samples)) / float64(width)
	for i := 0; i < width; i++ {
		idx := int(float64(i) * ratio)
		if idx >= len(samples) {
			idx = len(samples) - 1
		}
		resampled[i] = samples[idx]
	}

	// Map to waveform characters
	chars := []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}
	result := ""
	for _, s := range resampled {
		idx := int(s * 7)
		if idx > 7 {
			idx = 7
		}
		if idx < 0 {
			idx = 0
		}
		result += chars[idx]
	}

	return lipgloss.NewStyle().Foreground(Colors.Accent).Render(result)
}

// repeat repeats a string n times
func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}
