package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/progyan/mogdaw/internal/tools"
)

// FreesoundTool searches and downloads samples from Freesound
type FreesoundTool struct {
	*tools.BaseTool
	pythonPath string
	scriptPath string
	apiKey     string
}

// NewFreesoundTool creates a new Freesound sample tool
func NewFreesoundTool(pythonPath, scriptsDir, apiKey string) *FreesoundTool {
	return &FreesoundTool{
		BaseTool: tools.NewBaseTool(
			"search_samples",
			"Search for royalty-free audio samples on Freesound. Returns a list of matching samples with preview URLs.",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "Search query (e.g., 'jazz piano loop', '808 kick')",
					},
					"max_results": map[string]interface{}{
						"type":        "integer",
						"description": "Maximum number of results to return",
						"default":     5,
					},
					"min_duration": map[string]interface{}{
						"type":        "number",
						"description": "Minimum duration in seconds",
					},
					"max_duration": map[string]interface{}{
						"type":        "number",
						"description": "Maximum duration in seconds",
					},
					"download": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to download the first result",
						"default":     false,
					},
					"download_path": map[string]interface{}{
						"type":        "string",
						"description": "Path to save downloaded sample",
					},
				},
				"required": []string{"query"},
			},
			false,
		),
		pythonPath: pythonPath,
		scriptPath: filepath.Join(scriptsDir, "freesound_client.py"),
		apiKey:     apiKey,
	}
}

// Sample represents a Freesound sample
type Sample struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Duration    float64 `json:"duration"`
	Channels    int     `json:"channels"`
	Samplerate  int     `json:"samplerate"`
	Bitdepth    int     `json:"bitdepth"`
	Description string  `json:"description"`
	Tags        []string `json:"tags"`
	PreviewURL  string  `json:"preview_url"`
	License     string  `json:"license"`
	Username    string  `json:"username"`
}

// SampleSearchResult represents search results
type SampleSearchResult struct {
	Query        string   `json:"query"`
	Count        int      `json:"count"`
	Samples      []Sample `json:"samples"`
	DownloadedTo string   `json:"downloaded_to,omitempty"`
}

// Execute searches for samples
func (t *FreesoundTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	query, ok := input["query"].(string)
	if !ok {
		return nil, fmt.Errorf("query parameter is required")
	}

	maxResults := 5
	if mr, ok := input["max_results"].(float64); ok {
		maxResults = int(mr)
	}

	download := false
	if d, ok := input["download"].(bool); ok {
		download = d
	}

	// Build command arguments
	args := []string{
		t.scriptPath,
		"--query", query,
		"--max-results", fmt.Sprintf("%d", maxResults),
		"--api-key", t.apiKey,
	}

	if minDur, ok := input["min_duration"].(float64); ok {
		args = append(args, "--min-duration", fmt.Sprintf("%f", minDur))
	}

	if maxDur, ok := input["max_duration"].(float64); ok {
		args = append(args, "--max-duration", fmt.Sprintf("%f", maxDur))
	}

	if download {
		args = append(args, "--download")
		if dp, ok := input["download_path"].(string); ok {
			args = append(args, "--download-path", dp)
		}
	}

	// Execute Python script
	cmd := exec.CommandContext(ctx, t.pythonPath, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Sample search failed: %v\nOutput: %s", err, string(output)),
		}, nil
	}

	// Parse JSON output
	var result SampleSearchResult
	if err := json.Unmarshal(output, &result); err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to parse search result: %v", err),
		}, nil
	}

	return tools.ToolResult{
		Success: true,
		Data:    result,
	}, nil
}
