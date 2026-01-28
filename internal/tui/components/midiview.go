package components

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/progyan/mogdaw/internal/tui/styles"
)

// MIDINote represents a note for the MIDI view
type MIDINote struct {
	Pitch    int
	Start    float64
	Duration float64
	Velocity int
}

// MIDIView displays a piano roll style MIDI view
type MIDIView struct {
	notes        []MIDINote
	minPitch     int
	maxPitch     int
	duration     float64
	width        int
	height       int
	viewStart    float64 // Start of visible range
	viewDuration float64 // Duration of visible range
}

// NewMIDIView creates a new MIDI view component
func NewMIDIView() *MIDIView {
	return &MIDIView{
		notes:        []MIDINote{},
		minPitch:     60, // Middle C
		maxPitch:     72, // C5
		duration:     8,  // 8 beats default
		width:        40,
		height:       8,
		viewStart:    0,
		viewDuration: 8,
	}
}

// SetNotes sets the MIDI notes to display
func (v *MIDIView) SetNotes(notes []MIDINote) {
	v.notes = notes
	if len(notes) > 0 {
		v.calculatePitchRange()
	}
}

// SetSize sets the view dimensions
func (v *MIDIView) SetSize(width, height int) {
	v.width = width
	v.height = height
}

// SetViewRange sets the visible time range
func (v *MIDIView) SetViewRange(start, duration float64) {
	v.viewStart = start
	v.viewDuration = duration
}

// calculatePitchRange calculates the min/max pitch from notes
func (v *MIDIView) calculatePitchRange() {
	v.minPitch = 127
	v.maxPitch = 0
	for _, note := range v.notes {
		if note.Pitch < v.minPitch {
			v.minPitch = note.Pitch
		}
		if note.Pitch > v.maxPitch {
			v.maxPitch = note.Pitch
		}
	}
	// Add padding
	v.minPitch -= 2
	v.maxPitch += 2
	if v.minPitch < 0 {
		v.minPitch = 0
	}
	if v.maxPitch > 127 {
		v.maxPitch = 127
	}
}

// View renders the MIDI piano roll
func (v *MIDIView) View() string {
	if v.width < 10 || v.height < 2 {
		return ""
	}

	// Calculate dimensions
	labelWidth := 3 // "C4│" etc
	gridWidth := v.width - labelWidth

	// Pitch range for display
	pitchRange := v.maxPitch - v.minPitch
	if pitchRange < v.height {
		pitchRange = v.height
	}

	// Build the grid
	lines := make([]string, 0, v.height)

	for row := 0; row < v.height; row++ {
		pitch := v.maxPitch - (row * pitchRange / v.height)
		line := v.renderPitchLabel(pitch) + "│"

		// Render grid for this pitch
		for col := 0; col < gridWidth; col++ {
			time := v.viewStart + (float64(col)/float64(gridWidth))*v.viewDuration
			char := v.getNoteChar(pitch, time, gridWidth)
			line += char
		}

		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderPitchLabel renders the pitch label (e.g., "C4")
func (v *MIDIView) renderPitchLabel(pitch int) string {
	noteNames := []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	noteName := noteNames[pitch%12]
	octave := (pitch / 12) - 1

	label := noteName
	if len(label) == 1 {
		label += " "
	}
	// Only add octave for natural notes
	if len(noteName) == 1 {
		label = noteName + string(rune('0'+octave))
	}

	return styles.Muted.Render(label[:2])
}

// getNoteChar returns the character for a specific pitch and time
func (v *MIDIView) getNoteChar(pitch int, time float64, gridWidth int) string {
	// Check if any note is active at this position
	for _, note := range v.notes {
		if note.Pitch != pitch {
			continue
		}

		noteEnd := note.Start + note.Duration
		if time >= note.Start && time < noteEnd {
			// Note is active
			timeInNote := time - note.Start
			relPos := timeInNote / note.Duration

			// Determine character based on position in note
			if relPos < 0.15 {
				return styles.Input.Render("▐")
			} else if relPos > 0.85 {
				return styles.Input.Render("▌")
			} else {
				return styles.Input.Render("█")
			}
		}
	}

	// No note - show grid
	return styles.Muted.Render("·")
}

// GenerateSampleNotes generates sample notes for demo
func GenerateSampleNotes() []MIDINote {
	return []MIDINote{
		{Pitch: 60, Start: 0, Duration: 1, Velocity: 100},   // C4
		{Pitch: 64, Start: 0, Duration: 1, Velocity: 90},    // E4
		{Pitch: 67, Start: 0, Duration: 1, Velocity: 90},    // G4
		{Pitch: 62, Start: 2, Duration: 1.5, Velocity: 100}, // D4
		{Pitch: 65, Start: 2, Duration: 1.5, Velocity: 90},  // F4
		{Pitch: 69, Start: 2, Duration: 1.5, Velocity: 90},  // A4
		{Pitch: 64, Start: 4, Duration: 2, Velocity: 100},   // E4
		{Pitch: 67, Start: 4, Duration: 2, Velocity: 90},    // G4
		{Pitch: 71, Start: 4, Duration: 2, Velocity: 90},    // B4
		{Pitch: 60, Start: 6, Duration: 2, Velocity: 100},   // C4
		{Pitch: 64, Start: 6, Duration: 2, Velocity: 90},    // E4
		{Pitch: 67, Start: 6, Duration: 2, Velocity: 90},    // G4
	}
}
