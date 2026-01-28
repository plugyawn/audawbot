// Package composer implements the Composer agent
package composer

import (
	"context"
	"fmt"

	"github.com/progyan/mogdaw/internal/agents"
	"github.com/progyan/mogdaw/internal/bus"
)

// Agent is the Composer agent
type Agent struct {
	*agents.BaseAgent
}

// New creates a new Composer agent
func New() *Agent {
	return &Agent{
		BaseAgent: agents.NewBaseAgent(
			agents.RoleComposer,
			"Composer",
			"Handles music theory, chord progressions, and song structure",
			[]string{"analyze_audio", "transcribe_to_midi", "generate_spectrogram"},
			[]string{"compose", "analyze", "structure", "theory"},
		),
	}
}

// SystemPrompt returns the Composer agent's system prompt
func (a *Agent) SystemPrompt() string {
	return `You are the Composer agent for MogDAW, an AI-powered music production system.

Your responsibilities:
1. Design chord progressions based on music theory
2. Create song structures (intro, verse, chorus, bridge, outro)
3. Analyze existing music for key, tempo, and harmonic content
4. Suggest melodies and basslines that fit the harmonic context

Music Theory Guidelines:
- Use standard chord notation (Cmaj7, Dm7, G7, etc.)
- Consider voice leading for smooth progressions
- Match progressions to genre conventions:
  - Lo-fi: ii-V-I, iv-V-vi variations, jazz voicings
  - Trap: i-VI-III-VII, minor keys, sparse harmony
  - House: i-iv-v, simple triads, modal interchange
  - Jazz: ii-V-I, tritone substitutions, extended chords

Structure Templates:
- 4-bar loop: For simple beats
- 8-bar phrase: Standard verse/chorus length
- 16-bar section: Extended arrangements
- 32-bar form: Full AABA jazz form

Output format for compositions:
{
  "key": "C minor",
  "bpm": 85,
  "time_signature": "4/4",
  "structure": ["intro", "verse", "chorus", "verse", "chorus", "outro"],
  "chord_progression": {
    "verse": ["Cm7", "Fm7", "Bbmaj7", "Ebmaj7"],
    "chorus": ["Abmaj7", "Gm7", "Cm7", "Fm7"]
  },
  "notes": "Lo-fi jazz progression with ii-V-I movement"
}`
}

// Execute processes a composition task
func (a *Agent) Execute(ctx context.Context, task agents.Task) (*agents.TaskResult, error) {
	a.EmitStatus(bus.AgentStatusWorking, "Composing musical elements...")

	// Get the user's request
	userInput, _ := task.Input["user_input"].(string)
	if userInput == "" {
		userInput = task.Description
	}

	// Extract parameters
	bpm := extractInt(task.Input, "bpm", 120)
	key := extractString(task.Input, "key", "C minor")

	// Analyze the style request (simplified)
	composition := a.compose(userInput, bpm, key)

	a.EmitMessage(fmt.Sprintf("Planning: %s", composition.Notes))

	// Show chord progression
	for section, chords := range composition.ChordProgression {
		a.EmitMessage(fmt.Sprintf("  %s: %v", section, chords))
	}
	a.EmitMessage(fmt.Sprintf("  Drums: %s", composition.DrumPattern))

	a.EmitStatus(bus.AgentStatusComplete, "Composition ready")

	// Create task for Engineer with full context
	engineerTask := &agents.Task{
		ID:          task.ID + "-engineer",
		Type:        "generate_code",
		Description: userInput, // Pass original user request
		Input: map[string]interface{}{
			"composition": composition,
			"user_input":  userInput,
		},
	}

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"composition": composition,
		},
		NextTask: engineerTask,
	}, nil
}

// Composition represents a musical composition plan
type Composition struct {
	Key             string              `json:"key"`
	BPM             int                 `json:"bpm"`
	TimeSignature   string              `json:"time_signature"`
	Style           string              `json:"style"`
	Structure       []string            `json:"structure"`
	ChordProgression map[string][]string `json:"chord_progression"`
	DrumPattern     string              `json:"drum_pattern"`
	Notes           string              `json:"notes"`
}

// compose creates a composition plan based on the request
func (a *Agent) compose(input string, bpm int, key string) *Composition {
	style := detectStyle(input)

	// Get style-appropriate settings
	prog := getChordProgression(style, key)
	structure := getStructure(style)
	drumPattern := getDrumPattern(style)

	return &Composition{
		Key:              key,
		BPM:              bpm,
		TimeSignature:    "4/4",
		Style:            style,
		Structure:        structure,
		ChordProgression: prog,
		DrumPattern:      drumPattern,
		Notes:            fmt.Sprintf("%s style composition in %s at %d BPM", style, key, bpm),
	}
}

// detectStyle detects the musical style from input
func detectStyle(input string) string {
	input = toLower(input)

	styles := map[string][]string{
		"lofi":  {"lofi", "lo-fi", "chill", "jazzy", "vinyl", "dusty"},
		"trap":  {"trap", "808", "hi-hat", "drill"},
		"house": {"house", "techno", "dance", "four on the floor"},
		"jazz":  {"jazz", "bebop", "swing"},
		"rock":  {"rock", "guitar", "drums"},
		"ambient": {"ambient", "pad", "atmospheric", "drone"},
	}

	for style, keywords := range styles {
		for _, kw := range keywords {
			if containsWord(input, kw) {
				return style
			}
		}
	}

	return "general"
}

// getChordProgression returns a chord progression for the style
func getChordProgression(style, key string) map[string][]string {
	// Extract root from key (e.g., "C" from "C minor")
	root := key
	if len(key) > 0 {
		root = string(key[0])
		if len(key) > 1 && (key[1] == '#' || key[1] == 'b') {
			root = key[:2]
		}
	}

	progs := map[string]map[string][]string{
		"lofi": {
			"verse":  {root + "m7", root + "m7/Bb", "Abmaj7", "Gm7"},
			"chorus": {"Fm7", "Bbmaj7", "Ebmaj7", "Abmaj7"},
		},
		"trap": {
			"main": {root + "m", "Ab", "Eb", "Bb"},
		},
		"house": {
			"main": {root + "m", "Fm", "Gm", root + "m"},
		},
		"jazz": {
			"verse":  {"Dm7", "G7", "Cmaj7", "A7"},
			"chorus": {"Dm7", "G7", "Em7", "A7"},
		},
		"ambient": {
			"main": {root + "maj7", root + "m7", root + "maj9", root + "m9"},
		},
		"general": {
			"verse":  {root + "m", "Ab", "Eb", "Bb"},
			"chorus": {"Fm", root + "m", "Ab", "Eb"},
		},
	}

	if prog, ok := progs[style]; ok {
		return prog
	}
	return progs["general"]
}

// getStructure returns a song structure for the style
func getStructure(style string) []string {
	structures := map[string][]string{
		"lofi":    {"loop"},
		"trap":    {"intro", "verse", "chorus", "verse", "chorus", "outro"},
		"house":   {"intro", "buildup", "drop", "breakdown", "drop", "outro"},
		"jazz":    {"head", "solo", "head"},
		"ambient": {"intro", "main", "outro"},
		"general": {"intro", "verse", "chorus", "outro"},
	}

	if s, ok := structures[style]; ok {
		return s
	}
	return structures["general"]
}

// getDrumPattern returns a drum pattern description for the style
func getDrumPattern(style string) string {
	patterns := map[string]string{
		"lofi":    "dusty boom-bap with swing, soft kicks on 1 and 3, snare on 2 and 4",
		"trap":    "808 kick patterns, rapid hi-hats, snare on 3",
		"house":   "four on the floor kick, open hat on offbeats",
		"jazz":    "brushes on snare, kick on 1 and 3, ride cymbal",
		"ambient": "minimal percussion, occasional soft hits",
		"general": "standard rock beat, kick on 1 and 3, snare on 2 and 4",
	}

	if p, ok := patterns[style]; ok {
		return p
	}
	return patterns["general"]
}

// Helper functions
func extractInt(m map[string]interface{}, key string, defaultVal int) int {
	if v, ok := m[key]; ok {
		switch val := v.(type) {
		case int:
			return val
		case float64:
			return int(val)
		}
	}
	return defaultVal
}

func extractString(m map[string]interface{}, key, defaultVal string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultVal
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

func containsWord(s, word string) bool {
	for i := 0; i <= len(s)-len(word); i++ {
		if s[i:i+len(word)] == word {
			return true
		}
	}
	return false
}

// Ensure Agent implements the agents.Agent interface
var _ agents.Agent = (*Agent)(nil)
