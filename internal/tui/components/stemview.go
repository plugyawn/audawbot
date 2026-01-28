package components

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/progyan/mogdaw/internal/tui/styles"
)

// Stem represents an audio stem
type Stem struct {
	Name   string
	Level  float64 // 0.0 to 1.0
	Pan    float64 // -1.0 (left) to 1.0 (right)
	Muted  bool
	Solo   bool
	Color  lipgloss.Color
}

// StemView displays stem mixer controls
type StemView struct {
	stems  []Stem
	width  int
	height int
}

// NewStemView creates a new stem view component
func NewStemView() *StemView {
	return &StemView{
		stems:  defaultStems(),
		width:  40,
		height: 4,
	}
}

// defaultStems returns the default stem configuration
func defaultStems() []Stem {
	return []Stem{
		{Name: "DRUMS", Level: 0.75, Pan: 0, Muted: false, Solo: false, Color: styles.Colors.PM},
		{Name: "BASS", Level: 0.60, Pan: 0, Muted: false, Solo: false, Color: styles.Colors.Composer},
		{Name: "VOCALS", Level: 0.85, Pan: 0, Muted: false, Solo: false, Color: styles.Colors.Engineer},
		{Name: "OTHER", Level: 0.40, Pan: 0, Muted: false, Solo: false, Color: styles.Colors.Mixer},
	}
}

// SetStems sets the stems to display
func (v *StemView) SetStems(stems []Stem) {
	v.stems = stems
}

// SetWidth sets the view width
func (v *StemView) SetWidth(width int) {
	v.width = width
}

// SetStemLevel sets the level of a stem by index
func (v *StemView) SetStemLevel(index int, level float64) {
	if index >= 0 && index < len(v.stems) {
		v.stems[index].Level = level
	}
}

// ToggleMute toggles the mute state of a stem
func (v *StemView) ToggleMute(index int) {
	if index >= 0 && index < len(v.stems) {
		v.stems[index].Muted = !v.stems[index].Muted
	}
}

// ToggleSolo toggles the solo state of a stem
func (v *StemView) ToggleSolo(index int) {
	if index >= 0 && index < len(v.stems) {
		v.stems[index].Solo = !v.stems[index].Solo
	}
}

// View renders the stem mixer
func (v *StemView) View() string {
	if v.width < 20 || len(v.stems) == 0 {
		return ""
	}

	lines := make([]string, 0, len(v.stems))

	labelWidth := 8
	meterWidth := v.width - labelWidth - 12 // Space for level display

	for _, stem := range v.stems {
		line := v.renderStemRow(stem, labelWidth, meterWidth)
		lines = append(lines, line)
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderStemRow renders a single stem row
func (v *StemView) renderStemRow(stem Stem, labelWidth, meterWidth int) string {
	// Name label
	nameStyle := lipgloss.NewStyle().
		Foreground(stem.Color).
		Width(labelWidth)

	if stem.Muted {
		nameStyle = nameStyle.Faint(true)
	}
	if stem.Solo {
		nameStyle = nameStyle.Bold(true)
	}

	name := nameStyle.Render(stem.Name)

	// Meter
	meter := v.renderMeter(stem.Level, meterWidth, stem.Muted)

	// Level in dB
	db := levelToDb(stem.Level)
	dbStr := fmt.Sprintf("%+.1fdB", db)
	dbStyle := styles.Muted
	if stem.Muted {
		dbStyle = dbStyle.Faint(true)
	}

	return name + " " + meter + " " + dbStyle.Render(dbStr)
}

// renderMeter renders a level meter
func (v *StemView) renderMeter(level float64, width int, muted bool) string {
	if width < 4 {
		return ""
	}

	filled := int(level * float64(width))
	if filled > width {
		filled = width
	}

	meter := ""
	for i := 0; i < width; i++ {
		if i < filled {
			if muted {
				meter += styles.Muted.Render("█")
			} else {
				// Color based on level position
				if float64(i)/float64(width) < 0.6 {
					meter += lipgloss.NewStyle().Foreground(styles.Colors.Success).Render("█")
				} else if float64(i)/float64(width) < 0.8 {
					meter += lipgloss.NewStyle().Foreground(styles.Colors.Engineer).Render("█")
				} else {
					meter += lipgloss.NewStyle().Foreground(styles.Colors.Error).Render("█")
				}
			}
		} else {
			meter += styles.Muted.Render("░")
		}
	}

	return "[" + meter + "]"
}

// levelToDb converts a linear level (0-1) to dB
func levelToDb(level float64) float64 {
	if level <= 0 {
		return -96
	}
	return 20 * log10(level)
}

// log10 calculates log base 10 (simple approximation)
func log10(x float64) float64 {
	// Using natural log: log10(x) = ln(x) / ln(10)
	// ln(10) ≈ 2.302585
	if x <= 0 {
		return -100
	}
	return ln(x) / 2.302585
}

// ln calculates natural logarithm using Taylor series
func ln(x float64) float64 {
	if x <= 0 {
		return -100
	}
	if x == 1 {
		return 0
	}

	// Normalize x to be close to 1 for better convergence
	n := 0
	for x > 2 {
		x /= 2
		n++
	}
	for x < 0.5 {
		x *= 2
		n--
	}

	// Taylor series around 1
	y := (x - 1) / (x + 1)
	y2 := y * y
	result := y
	term := y
	for i := 3; i < 50; i += 2 {
		term *= y2
		result += term / float64(i)
	}

	return 2*result + float64(n)*0.693147 // ln(2) ≈ 0.693147
}
