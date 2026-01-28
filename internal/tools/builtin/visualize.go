package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/progyan/mogdaw/internal/tools"
)

// SpectrogramTool generates spectrograms from audio files
type SpectrogramTool struct {
	*tools.BaseTool
	pythonPath string
	scriptPath string
}

// NewSpectrogramTool creates a new spectrogram generation tool
func NewSpectrogramTool(pythonPath, scriptsDir string) *SpectrogramTool {
	return &SpectrogramTool{
		BaseTool: tools.NewBaseTool(
			"generate_spectrogram",
			"Generate a spectrogram visualization from an audio file. Useful for visual analysis of frequency content.",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"audio_path": map[string]interface{}{
						"type":        "string",
						"description": "Path to the input audio file",
					},
					"output_path": map[string]interface{}{
						"type":        "string",
						"description": "Path for the output image file (PNG)",
					},
					"spectrogram_type": map[string]interface{}{
						"type":        "string",
						"description": "Type of spectrogram: 'mel', 'stft', or 'chroma'",
						"default":     "mel",
					},
					"width": map[string]interface{}{
						"type":        "integer",
						"description": "Width of output image in pixels",
						"default":     1200,
					},
					"height": map[string]interface{}{
						"type":        "integer",
						"description": "Height of output image in pixels",
						"default":     400,
					},
				},
				"required": []string{"audio_path"},
			},
			false,
		),
		pythonPath: pythonPath,
		scriptPath: filepath.Join(scriptsDir, "spectrogram.py"),
	}
}

// SpectrogramResult represents the result of spectrogram generation
type SpectrogramResult struct {
	ImagePath string `json:"image_path"`
	Type      string `json:"type"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

// Execute generates the spectrogram
func (t *SpectrogramTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	audioPath, ok := input["audio_path"].(string)
	if !ok {
		return nil, fmt.Errorf("audio_path parameter is required")
	}

	spectrogramType := "mel"
	if st, ok := input["spectrogram_type"].(string); ok {
		spectrogramType = st
	}

	width := 1200
	if w, ok := input["width"].(float64); ok {
		width = int(w)
	}

	height := 400
	if h, ok := input["height"].(float64); ok {
		height = int(h)
	}

	outputPath := ""
	if op, ok := input["output_path"].(string); ok {
		outputPath = op
	} else {
		// Generate output path
		baseName := filepath.Base(audioPath)
		ext := filepath.Ext(baseName)
		name := baseName[:len(baseName)-len(ext)]
		outputPath = filepath.Join(filepath.Dir(audioPath), fmt.Sprintf("%s_%s.png", name, spectrogramType))
	}

	// Build command arguments
	args := []string{
		t.scriptPath,
		"--input", audioPath,
		"--output", outputPath,
		"--type", spectrogramType,
		"--width", fmt.Sprintf("%d", width),
		"--height", fmt.Sprintf("%d", height),
	}

	// Execute Python script
	cmd := exec.CommandContext(ctx, t.pythonPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Spectrogram generation failed: %v\nOutput: %s", err, string(output)),
		}, nil
	}

	// Parse JSON output
	var result SpectrogramResult
	if err := json.Unmarshal(output, &result); err != nil {
		result = SpectrogramResult{
			ImagePath: outputPath,
			Type:      spectrogramType,
			Width:     width,
			Height:    height,
		}
	}

	return tools.ToolResult{
		Success: true,
		Data:    result,
	}, nil
}
