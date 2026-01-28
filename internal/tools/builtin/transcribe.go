package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/progyan/mogdaw/internal/tools"
)

// MIDITranscribeTool transcribes audio to MIDI using Basic Pitch
type MIDITranscribeTool struct {
	*tools.BaseTool
	pythonPath string
	scriptPath string
}

// NewMIDITranscribeTool creates a new MIDI transcription tool
func NewMIDITranscribeTool(pythonPath, scriptsDir string) *MIDITranscribeTool {
	return &MIDITranscribeTool{
		BaseTool: tools.NewBaseTool(
			"transcribe_to_midi",
			"Transcribe audio to MIDI notation using Basic Pitch. Returns note data as JSON for analysis.",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"audio_path": map[string]interface{}{
						"type":        "string",
						"description": "Path to the input audio file",
					},
					"output_path": map[string]interface{}{
						"type":        "string",
						"description": "Path for the output MIDI/JSON file",
					},
					"output_format": map[string]interface{}{
						"type":        "string",
						"description": "Output format: 'midi' or 'json'",
						"default":     "json",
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

// MIDINote represents a single MIDI note
type MIDINote struct {
	Pitch    int     `json:"pitch"`     // MIDI pitch (0-127)
	Start    float64 `json:"start"`     // Start time in seconds
	End      float64 `json:"end"`       // End time in seconds
	Velocity int     `json:"velocity"`  // Note velocity (0-127)
}

// MIDIResult represents the result of MIDI transcription
type MIDIResult struct {
	Notes     []MIDINote `json:"notes"`
	Duration  float64    `json:"duration"`
	NoteCount int        `json:"note_count"`
	FilePath  string     `json:"file_path"`
}

// Execute transcribes the audio to MIDI
func (t *MIDITranscribeTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	audioPath, ok := input["audio_path"].(string)
	if !ok {
		return nil, fmt.Errorf("audio_path parameter is required")
	}

	outputFormat := "json"
	if of, ok := input["output_format"].(string); ok {
		outputFormat = of
	}

	outputPath := ""
	if op, ok := input["output_path"].(string); ok {
		outputPath = op
	} else {
		// Generate output path
		baseName := filepath.Base(audioPath)
		ext := filepath.Ext(baseName)
		name := baseName[:len(baseName)-len(ext)]
		if outputFormat == "midi" {
			outputPath = filepath.Join(filepath.Dir(audioPath), name+".mid")
		} else {
			outputPath = filepath.Join(filepath.Dir(audioPath), name+"_midi.json")
		}
	}

	// Build command arguments
	args := []string{
		t.scriptPath,
		"--input", audioPath,
		"--output", outputPath,
		"--format", outputFormat,
	}

	// Execute Python script
	cmd := exec.CommandContext(ctx, t.pythonPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("MIDI transcription failed: %v\nOutput: %s", err, string(output)),
		}, nil
	}

	// Parse JSON output
	var result MIDIResult
	if err := json.Unmarshal(output, &result); err != nil {
		// Return basic result if parsing fails
		result = MIDIResult{
			FilePath: outputPath,
		}
	}

	return tools.ToolResult{
		Success: true,
		Data:    result,
	}, nil
}
