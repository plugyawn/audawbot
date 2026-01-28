package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/progyan/mogdaw/internal/tools"
)

// AudioAnalyzerTool analyzes audio files for BPM, key, and other features
type AudioAnalyzerTool struct {
	*tools.BaseTool
	pythonPath string
	scriptPath string
}

// NewAudioAnalyzerTool creates a new audio analyzer tool
func NewAudioAnalyzerTool(pythonPath, scriptsDir string) *AudioAnalyzerTool {
	return &AudioAnalyzerTool{
		BaseTool: tools.NewBaseTool(
			"analyze_audio",
			"Analyze an audio file to extract BPM, key, time signature, and section boundaries using librosa.",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"audio_path": map[string]interface{}{
						"type":        "string",
						"description": "Path to the input audio file",
					},
					"detailed": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to include detailed section analysis",
						"default":     false,
					},
				},
				"required": []string{"audio_path"},
			},
			false,
		),
		pythonPath: pythonPath,
		scriptPath: filepath.Join(scriptsDir, "audio_analyzer.py"),
	}
}

// AudioAnalysis represents the analysis result
type AudioAnalysis struct {
	BPM           float64   `json:"bpm"`
	Key           string    `json:"key"`
	Mode          string    `json:"mode"` // "major" or "minor"
	TimeSignature string    `json:"time_signature"`
	Duration      float64   `json:"duration"` // in seconds
	Sections      []Section `json:"sections,omitempty"`
	Energy        float64   `json:"energy"`      // Overall energy level 0-1
	Danceability  float64   `json:"danceability"` // 0-1
}

// Section represents a section of the audio
type Section struct {
	Start    float64 `json:"start"`    // Start time in seconds
	End      float64 `json:"end"`      // End time in seconds
	Label    string  `json:"label"`    // Section label (intro, verse, chorus, etc.)
	Energy   float64 `json:"energy"`   // Section energy level
}

// Execute analyzes the audio file
func (t *AudioAnalyzerTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	audioPath, ok := input["audio_path"].(string)
	if !ok {
		return nil, fmt.Errorf("audio_path parameter is required")
	}

	detailed := false
	if d, ok := input["detailed"].(bool); ok {
		detailed = d
	}

	// Build command arguments
	args := []string{
		t.scriptPath,
		"--input", audioPath,
	}

	if detailed {
		args = append(args, "--detailed")
	}

	// Execute Python script
	cmd := exec.CommandContext(ctx, t.pythonPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Audio analysis failed: %v\nOutput: %s", err, string(output)),
		}, nil
	}

	// Parse JSON output
	var analysis AudioAnalysis
	if err := json.Unmarshal(output, &analysis); err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to parse analysis result: %v", err),
		}, nil
	}

	return tools.ToolResult{
		Success: true,
		Data:    analysis,
	}, nil
}

// AnalyzeTimelineTool analyzes the current Sonic Pi code
type AnalyzeTimelineTool struct {
	*tools.BaseTool
}

// NewAnalyzeTimelineTool creates a new timeline analysis tool
func NewAnalyzeTimelineTool() *AnalyzeTimelineTool {
	return &AnalyzeTimelineTool{
		BaseTool: tools.NewBaseTool(
			"analyze_timeline",
			"Analyze the current music timeline to understand what elements exist (drums, bass, melody, etc.) and find gaps",
			map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
			false,
		),
	}
}

// Execute analyzes the timeline
func (t *AnalyzeTimelineTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	code := GetCurrentCode()
	if code == "" {
		return tools.ToolResult{
			Success: false,
			Error:   "No code loaded. Generate some music first.",
		}, nil
	}

	editor := NewCodeEditor(code)
	loops := editor.GetLoopNames()
	bpm := editor.GetBPM()

	// Analyze what elements we have
	hasDrums := containsAnyKeyword(loops, []string{"drum", "kick", "snare", "hat", "beat", "perc"})
	hasBass := containsAnyKeyword(loops, []string{"bass", "sub", "low"})
	hasMelody := containsAnyKeyword(loops, []string{"melody", "lead", "synth", "piano", "keys", "chord"})
	hasFX := containsAnyKeyword(loops, []string{"fx", "ambient", "pad", "atmosphere", "vinyl", "noise"})

	summary := fmt.Sprintf(`Timeline Analysis:
- BPM: %d
- Loops (%d): %v

Elements present:
- Drums: %v
- Bass: %v
- Melody: %v
- FX/Atmosphere: %v

Suggestions:`, bpm, len(loops), loops, hasDrums, hasBass, hasMelody, hasFX)

	if !hasDrums {
		summary += "\n- Consider adding drums for rhythm"
	}
	if !hasBass {
		summary += "\n- Consider adding bass for low-end"
	}
	if !hasMelody {
		summary += "\n- Consider adding melody or chords"
	}
	if !hasFX {
		summary += "\n- Consider adding FX/texture for depth"
	}

	return tools.ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"summary":    summary,
			"bpm":        bpm,
			"loops":      loops,
			"has_drums":  hasDrums,
			"has_bass":   hasBass,
			"has_melody": hasMelody,
			"has_fx":     hasFX,
			"code":       code,
		},
	}, nil
}

func containsAnyKeyword(items []string, keywords []string) bool {
	for _, item := range items {
		for _, kw := range keywords {
			if containsIgnoreCase(item, kw) {
				return true
			}
		}
	}
	return false
}

func containsIgnoreCase(s, substr string) bool {
	sLower := make([]byte, len(s))
	substrLower := make([]byte, len(substr))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		sLower[i] = c
	}
	for i := 0; i < len(substr); i++ {
		c := substr[i]
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		substrLower[i] = c
	}
	for i := 0; i <= len(sLower)-len(substrLower); i++ {
		match := true
		for j := 0; j < len(substrLower); j++ {
			if sLower[i+j] != substrLower[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// TranscribeMIDITool converts audio to MIDI JSON
type TranscribeMIDITool struct {
	*tools.BaseTool
	pythonPath string
	scriptPath string
}

// NewTranscribeMIDITool creates a new transcription tool
func NewTranscribeMIDITool(pythonPath, scriptsDir string) *TranscribeMIDITool {
	return &TranscribeMIDITool{
		BaseTool: tools.NewBaseTool(
			"transcribe_audio",
			"Convert an audio file to MIDI/JSON to understand its musical content (notes, timing, velocity). Use this to analyze samples before adding them.",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"audio_path": map[string]interface{}{
						"type":        "string",
						"description": "Path to the audio file to transcribe",
					},
				},
				"required": []string{"audio_path"},
			},
			false,
		),
		pythonPath: pythonPath,
		scriptPath: filepath.Join(scriptsDir, "midi_transcriber.py"),
	}
}

// Execute transcribes audio to MIDI JSON
func (t *TranscribeMIDITool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	audioPath, ok := input["audio_path"].(string)
	if !ok {
		return tools.ToolResult{Success: false, Error: "audio_path is required"}, nil
	}

	outputPath := audioPath + ".midi.json"

	args := []string{
		t.scriptPath,
		"--input", audioPath,
		"--output", outputPath,
		"--format", "json",
	}

	cmd := exec.CommandContext(ctx, t.pythonPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Transcription failed: %v\nOutput: %s", err, string(output)),
		}, nil
	}

	var result MIDIResult
	if err := json.Unmarshal(output, &result); err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to parse result: %v", err),
		}, nil
	}

	// Build summary
	summary := fmt.Sprintf(`MIDI Transcription:
- Notes: %d
- Duration: %.2fs`, result.NoteCount, result.Duration)

	if len(result.Notes) > 0 {
		minPitch, maxPitch := result.Notes[0].Pitch, result.Notes[0].Pitch
		for _, n := range result.Notes {
			if n.Pitch < minPitch {
				minPitch = n.Pitch
			}
			if n.Pitch > maxPitch {
				maxPitch = n.Pitch
			}
		}
		summary += fmt.Sprintf("\n- Pitch range: %d-%d (MIDI)", minPitch, maxPitch)
		summary += "\n\nFirst 5 notes:"
		for i, n := range result.Notes {
			if i >= 5 {
				break
			}
			duration := n.End - n.Start
			summary += fmt.Sprintf("\n  Pitch %d @ %.2fs (%.2fs)", n.Pitch, n.Start, duration)
		}
	}

	return tools.ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"summary":    summary,
			"notes":      result.Notes,
			"note_count": result.NoteCount,
			"duration":   result.Duration,
		},
	}, nil
}

// AddSampleToCodeTool adds a sample to Sonic Pi code
type AddSampleToCodeTool struct {
	*tools.BaseTool
}

// NewAddSampleToCodeTool creates a tool for adding samples
func NewAddSampleToCodeTool() *AddSampleToCodeTool {
	return &AddSampleToCodeTool{
		BaseTool: tools.NewBaseTool(
			"add_sample_to_code",
			"Add a downloaded sample to the Sonic Pi code as a new loop",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"sample_path": map[string]interface{}{
						"type":        "string",
						"description": "Full path to the sample file",
					},
					"loop_name": map[string]interface{}{
						"type":        "string",
						"description": "Name for the new loop (e.g., 'vinyl', 'hihat_loop')",
					},
					"amp": map[string]interface{}{
						"type":        "number",
						"description": "Volume 0.0-1.0 (default: 0.5)",
					},
					"rate": map[string]interface{}{
						"type":        "number",
						"description": "Playback rate (1.0 = normal)",
					},
					"beat_stretch": map[string]interface{}{
						"type":        "number",
						"description": "Stretch sample to this many beats",
					},
				},
				"required": []string{"sample_path", "loop_name"},
			},
			false,
		),
	}
}

// Execute adds a sample loop to the code
func (t *AddSampleToCodeTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	samplePath, _ := input["sample_path"].(string)
	loopName, _ := input["loop_name"].(string)
	amp := 0.5
	if a, ok := input["amp"].(float64); ok {
		amp = a
	}
	rate := 1.0
	if r, ok := input["rate"].(float64); ok {
		rate = r
	}
	beatStretch := 0.0
	if bs, ok := input["beat_stretch"].(float64); ok {
		beatStretch = bs
	}

	// Build the sample code
	var sampleCode string
	if beatStretch > 0 {
		sampleCode = fmt.Sprintf(`sample "%s", amp: %.2f, rate: %.2f, beat_stretch: %.1f
  sleep %.1f`, samplePath, amp, rate, beatStretch, beatStretch)
	} else {
		sampleCode = fmt.Sprintf(`sample "%s", amp: %.2f, rate: %.2f
  sleep 4  # Adjust based on sample length`, samplePath, amp, rate)
	}

	editor := NewCodeEditor(GetCurrentCode())
	editor.AddLoop(loopName, sampleCode)
	SetCurrentCode(editor.GetCode())

	return tools.ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"message": fmt.Sprintf("Added sample loop '%s'", loopName),
			"code":    editor.GetCode(),
		},
	}, nil
}
