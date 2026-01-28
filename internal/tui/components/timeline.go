package components

import (
	"fmt"
	"math"

	"github.com/charmbracelet/lipgloss"
	"github.com/progyan/mogdaw/internal/tui/styles"
)

// Timeline displays a waveform timeline view
type Timeline struct {
	samples     []float64
	duration    float64 // in seconds
	position    float64 // current playhead position
	width       int
	height      int
	showMarkers bool
}

// NewTimeline creates a new timeline component
func NewTimeline() *Timeline {
	return &Timeline{
		samples:     []float64{},
		duration:    0,
		position:    0,
		width:       80,
		height:      3,
		showMarkers: true,
	}
}

// SetSamples sets the waveform samples
func (t *Timeline) SetSamples(samples []float64) {
	t.samples = samples
}

// SetDuration sets the total duration
func (t *Timeline) SetDuration(duration float64) {
	t.duration = duration
}

// SetPosition sets the current playhead position
func (t *Timeline) SetPosition(position float64) {
	t.position = position
}

// SetSize sets the timeline dimensions
func (t *Timeline) SetSize(width, height int) {
	t.width = width
	t.height = height
}

// View renders the timeline
func (t *Timeline) View() string {
	if t.width < 10 {
		return ""
	}

	lines := make([]string, 0, t.height)

	// Time markers
	if t.showMarkers && t.height >= 2 {
		lines = append(lines, t.renderTimeMarkers())
	}

	// Waveform
	lines = append(lines, t.renderWaveform())

	// Playhead marker
	if t.height >= 3 {
		lines = append(lines, t.renderPlayhead())
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderTimeMarkers renders the time markers line
func (t *Timeline) renderTimeMarkers() string {
	if t.duration <= 0 {
		t.duration = 180 // Default 3 minutes
	}

	markers := ""
	numMarkers := t.width / 10

	for i := 0; i <= numMarkers; i++ {
		time := (float64(i) / float64(numMarkers)) * t.duration
		timeStr := formatTime(time)

		if i == 0 {
			markers += timeStr
		} else {
			padding := 10 - len(timeStr)
			for j := 0; j < padding; j++ {
				markers += " "
			}
			markers += timeStr
		}
	}

	return styles.Muted.Render(markers)
}

// renderWaveform renders the waveform
func (t *Timeline) renderWaveform() string {
	if len(t.samples) == 0 {
		// Generate placeholder waveform
		t.samples = generatePlaceholderWaveform(t.width)
	}

	return styles.Waveform(t.samples, t.width)
}

// renderPlayhead renders the playhead position marker
func (t *Timeline) renderPlayhead() string {
	if t.duration <= 0 {
		return ""
	}

	// Calculate playhead position
	playheadPos := int((t.position / t.duration) * float64(t.width))
	if playheadPos >= t.width {
		playheadPos = t.width - 1
	}
	if playheadPos < 0 {
		playheadPos = 0
	}

	// Build marker line
	line := ""
	for i := 0; i < t.width; i++ {
		if i == playheadPos {
			line += styles.Prompt.Render("▼")
		} else {
			line += " "
		}
	}

	return line
}

// formatTime formats seconds as MM:SS
func formatTime(seconds float64) string {
	mins := int(seconds) / 60
	secs := int(seconds) % 60
	return fmt.Sprintf("%d:%02d", mins, secs)
}

// generatePlaceholderWaveform generates a placeholder waveform
func generatePlaceholderWaveform(width int) []float64 {
	samples := make([]float64, width)
	for i := 0; i < width; i++ {
		// Create a musical-looking pattern
		x := float64(i) / float64(width) * 8 * math.Pi
		samples[i] = (math.Sin(x) + math.Sin(x*2.5)*0.5 + math.Sin(x*0.5)*0.3 + 1) / 3
	}
	return samples
}
