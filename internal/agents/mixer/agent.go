// Package mixer implements the Mixer agent
package mixer

import (
	"context"
	"fmt"

	"github.com/progyan/mogdaw/internal/agents"
	"github.com/progyan/mogdaw/internal/bus"
)

// Agent is the Mixer agent
type Agent struct {
	*agents.BaseAgent
}

// New creates a new Mixer agent
func New() *Agent {
	return &Agent{
		BaseAgent: agents.NewBaseAgent(
			agents.RoleMixer,
			"Mixer",
			"Handles stem separation, effects, and mastering",
			[]string{"separate_stems", "sonic_pi_execute", "generate_spectrogram"},
			[]string{"mix", "stems", "effects", "master"},
		),
	}
}

// SystemPrompt returns the Mixer agent's system prompt
func (a *Agent) SystemPrompt() string {
	return `You are the Mixer agent for MogDAW, an AI-powered music production system.

Your responsibilities:
1. Separate audio into stems (drums, bass, vocals, other)
2. Apply effects and processing to individual stems
3. Balance levels and create final mix
4. Provide mastering suggestions

Stem Separation:
- Use Demucs v4 for high-quality separation
- Output format: WAV, 44.1kHz, 16-bit
- Stems: drums, bass, vocals, other

Effects (via Sonic Pi):
- :reverb - room, mix, damp
- :delay - time, decay, mix
- :echo - phase, decay
- :lpf/:hpf - cutoff, res
- :distortion - distort, mix
- :compressor - threshold, ratio
- :bitcrusher - bits, sample_rate

Mixing Guidelines:
- Kick and bass: -6 to -3 dB, panned center
- Snare: -6 to -3 dB, slight reverb
- Hi-hats: -12 to -6 dB, slight pan
- Vocals: -6 to 0 dB, compression, reverb
- Pads/synths: -12 to -6 dB, stereo spread

Output format:
{
  "stems": ["drums.wav", "bass.wav", "vocals.wav", "other.wav"],
  "levels": {"drums": -3.2, "bass": -6.1, "vocals": -1.8, "other": -12.4},
  "effects": {"drums": ["compression"], "vocals": ["reverb", "delay"]},
  "notes": "Mix notes and suggestions"
}`
}

// Execute processes a mixing task
func (a *Agent) Execute(ctx context.Context, task agents.Task) (*agents.TaskResult, error) {
	a.EmitStatus(bus.AgentStatusWorking, "Processing audio...")

	taskType := task.Type
	var result *agents.TaskResult

	switch taskType {
	case "stems":
		result = a.handleStemSeparation(ctx, task)
	case "effects":
		result = a.handleEffects(ctx, task)
	case "mix":
		result = a.handleMix(ctx, task)
	default:
		// Detect from description
		result = a.handleGenericMix(ctx, task)
	}

	return result, nil
}

// handleStemSeparation handles stem separation requests
func (a *Agent) handleStemSeparation(ctx context.Context, task agents.Task) *agents.TaskResult {
	audioPath, ok := task.Input["audio_path"].(string)
	if !ok {
		a.EmitStatus(bus.AgentStatusError, "No audio file specified")
		return &agents.TaskResult{
			TaskID:  task.ID,
			Success: false,
			Error:   "audio_path not provided",
		}
	}

	a.EmitMessage(fmt.Sprintf("Separating stems from %s...", audioPath))

	// In real implementation, this would call the stem_separator.py script
	stems := StemResult{
		Drums:  audioPath + "_drums.wav",
		Bass:   audioPath + "_bass.wav",
		Vocals: audioPath + "_vocals.wav",
		Other:  audioPath + "_other.wav",
	}

	a.EmitStatus(bus.AgentStatusComplete, "Stems separated")

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"stems": stems,
		},
	}
}

// handleEffects handles effects processing requests
func (a *Agent) handleEffects(ctx context.Context, task agents.Task) *agents.TaskResult {
	effects, _ := task.Input["effects"].([]string)
	stem, _ := task.Input["stem"].(string)

	a.EmitMessage(fmt.Sprintf("Applying effects to %s: %v", stem, effects))

	// Generate Sonic Pi effects code
	code := a.generateEffectsCode(stem, effects)

	a.EmitStatus(bus.AgentStatusComplete, "Effects applied")

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"code":    code,
			"effects": effects,
		},
	}
}

// handleMix handles mixing requests
func (a *Agent) handleMix(ctx context.Context, task agents.Task) *agents.TaskResult {
	a.EmitMessage("Creating final mix...")

	levels := map[string]float64{
		"drums":  -3.2,
		"bass":   -6.1,
		"vocals": -1.8,
		"other":  -12.4,
	}

	a.EmitStatus(bus.AgentStatusComplete, "Mix complete")

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"levels": levels,
			"notes":  "Standard mix with balanced levels",
		},
	}
}

// handleGenericMix handles generic mixing requests
func (a *Agent) handleGenericMix(ctx context.Context, task agents.Task) *agents.TaskResult {
	userInput, _ := task.Input["user_input"].(string)

	a.EmitMessage(fmt.Sprintf("Processing: %s", userInput))

	// Detect what's needed from the description
	if containsWord(userInput, "stem") || containsWord(userInput, "separate") {
		return a.handleStemSeparation(ctx, task)
	}

	if containsWord(userInput, "reverb") || containsWord(userInput, "effect") {
		return a.handleEffects(ctx, task)
	}

	return a.handleMix(ctx, task)
}

// generateEffectsCode generates Sonic Pi effects code
func (a *Agent) generateEffectsCode(stem string, effects []string) string {
	code := fmt.Sprintf("# Effects for %s\n", stem)

	for _, effect := range effects {
		switch effect {
		case "reverb":
			code += "with_fx :reverb, room: 0.7, mix: 0.5 do\n"
		case "delay":
			code += "with_fx :echo, phase: 0.25, decay: 4 do\n"
		case "compression":
			code += "with_fx :compressor, threshold: 0.3 do\n"
		case "lowpass", "lpf":
			code += "with_fx :lpf, cutoff: 80 do\n"
		case "highpass", "hpf":
			code += "with_fx :hpf, cutoff: 40 do\n"
		case "distortion":
			code += "with_fx :distortion, distort: 0.3 do\n"
		case "bitcrusher":
			code += "with_fx :bitcrusher, bits: 10 do\n"
		}
	}

	code += fmt.Sprintf("  sample \"%s\"\n", stem)

	// Close all effect blocks
	for range effects {
		code += "end\n"
	}

	return code
}

// StemResult represents the result of stem separation
type StemResult struct {
	Drums  string `json:"drums"`
	Bass   string `json:"bass"`
	Vocals string `json:"vocals"`
	Other  string `json:"other"`
}

// containsWord checks if a string contains a word
func containsWord(s, word string) bool {
	s = toLower(s)
	word = toLower(word)
	for i := 0; i <= len(s)-len(word); i++ {
		if s[i:i+len(word)] == word {
			return true
		}
	}
	return false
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

// Ensure Agent implements the agents.Agent interface
var _ agents.Agent = (*Agent)(nil)
