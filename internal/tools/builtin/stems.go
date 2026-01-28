package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/progyan/mogdaw/internal/tools"
)

// StemSeparatorTool separates audio into stems using Demucs
type StemSeparatorTool struct {
	*tools.BaseTool
	pythonPath string
	scriptPath string
}

// NewStemSeparatorTool creates a new stem separator tool
func NewStemSeparatorTool(pythonPath, scriptsDir string) *StemSeparatorTool {
	return &StemSeparatorTool{
		BaseTool: tools.NewBaseTool(
			"separate_stems",
			"Separate an audio file into individual stems (drums, bass, vocals, other) using Demucs v4.",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"audio_path": map[string]interface{}{
						"type":        "string",
						"description": "Path to the input audio file (WAV, MP3, or FLAC)",
					},
					"output_dir": map[string]interface{}{
						"type":        "string",
						"description": "Directory to save the separated stems",
					},
					"model": map[string]interface{}{
						"type":        "string",
						"description": "Demucs model to use (htdemucs, htdemucs_ft, htdemucs_6s)",
						"default":     "htdemucs",
					},
				},
				"required": []string{"audio_path"},
			},
			true, // Requires permission as it processes files
		),
		pythonPath: pythonPath,
		scriptPath: filepath.Join(scriptsDir, "stem_separator.py"),
	}
}

// StemResult represents the result of stem separation
type StemResult struct {
	Drums  string `json:"drums"`
	Bass   string `json:"bass"`
	Vocals string `json:"vocals"`
	Other  string `json:"other"`
}

// Execute separates the audio into stems
func (t *StemSeparatorTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	audioPath, ok := input["audio_path"].(string)
	if !ok {
		return nil, fmt.Errorf("audio_path parameter is required")
	}

	outputDir := ""
	if od, ok := input["output_dir"].(string); ok {
		outputDir = od
	} else {
		// Use the audio file's directory
		outputDir = filepath.Dir(audioPath)
	}

	model := "htdemucs"
	if m, ok := input["model"].(string); ok {
		model = m
	}

	// Build command arguments
	args := []string{
		t.scriptPath,
		"--input", audioPath,
		"--output", outputDir,
		"--model", model,
	}

	// Execute Python script
	cmd := exec.CommandContext(ctx, t.pythonPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Stem separation failed: %v\nOutput: %s", err, string(output)),
		}, nil
	}

	// Parse output
	var result StemResult
	if err := json.Unmarshal(output, &result); err != nil {
		// If JSON parsing fails, construct result from expected paths
		baseName := filepath.Base(audioPath)
		ext := filepath.Ext(baseName)
		name := baseName[:len(baseName)-len(ext)]

		result = StemResult{
			Drums:  filepath.Join(outputDir, name+"_drums.wav"),
			Bass:   filepath.Join(outputDir, name+"_bass.wav"),
			Vocals: filepath.Join(outputDir, name+"_vocals.wav"),
			Other:  filepath.Join(outputDir, name+"_other.wav"),
		}
	}

	return tools.ToolResult{
		Success: true,
		Data:    result,
	}, nil
}
