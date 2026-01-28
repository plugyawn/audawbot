// Package builtin provides built-in tools for MogDAW
package builtin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"

	"github.com/progyan/mogdaw/internal/tools"
)

// Freesound API credentials
var (
	freesoundAPIKey = os.Getenv("FREESOUND_API_KEY")
	freesoundClientID = os.Getenv("FREESOUND_CLIENT_ID")
)

// SetFreesoundCredentials sets the API credentials
func SetFreesoundCredentials(apiKey, clientID string) {
	freesoundAPIKey = apiKey
	freesoundClientID = clientID
}

// FreesoundSample represents a sample from Freesound
type FreesoundSample struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Duration    float64  `json:"duration"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
	PreviewURL  string   `json:"preview_url"`
	License     string   `json:"license"`
	Username    string   `json:"username"`
}

// FreesoundSearchResult represents search results
type FreesoundSearchResult struct {
	Count   int               `json:"count"`
	Results []FreesoundSample `json:"results"`
}

// SearchFreesound searches for samples on Freesound
func SearchFreesound(query string, maxResults int, maxDuration float64) (*FreesoundSearchResult, error) {
	if freesoundAPIKey == "" {
		return nil, fmt.Errorf("FREESOUND_API_KEY not set")
	}

	// Build URL
	baseURL := "https://freesound.org/apiv2/search/text/"
	params := url.Values{}
	params.Set("query", query)
	params.Set("token", freesoundAPIKey)
	params.Set("fields", "id,name,duration,tags,description,previews,license,username")
	params.Set("page_size", strconv.Itoa(maxResults))

	if maxDuration > 0 {
		params.Set("filter", fmt.Sprintf("duration:[0 TO %.1f]", maxDuration))
	}

	resp, err := http.Get(baseURL + "?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("search failed: %s - %s", resp.Status, string(body))
	}

	// Parse response
	var apiResp struct {
		Count   int `json:"count"`
		Results []struct {
			ID          int      `json:"id"`
			Name        string   `json:"name"`
			Duration    float64  `json:"duration"`
			Tags        []string `json:"tags"`
			Description string   `json:"description"`
			Previews    struct {
				PreviewHQMP3 string `json:"preview-hq-mp3"`
			} `json:"previews"`
			License  string `json:"license"`
			Username string `json:"username"`
		} `json:"results"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert to our format
	result := &FreesoundSearchResult{
		Count:   apiResp.Count,
		Results: make([]FreesoundSample, len(apiResp.Results)),
	}

	for i, r := range apiResp.Results {
		result.Results[i] = FreesoundSample{
			ID:          r.ID,
			Name:        r.Name,
			Duration:    r.Duration,
			Tags:        r.Tags,
			Description: truncateString(r.Description, 200),
			PreviewURL:  r.Previews.PreviewHQMP3,
			License:     r.License,
			Username:    r.Username,
		}
	}

	return result, nil
}

// DownloadFreesoundSample downloads a sample preview
func DownloadFreesoundSample(previewURL, outputPath string) error {
	resp, err := http.Get(previewURL)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("download failed: %s", resp.Status)
	}

	// Create output directory
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write file
	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// FreesoundSearchTool provides sample search as an LLM tool
type FreesoundSearchTool struct {
	*tools.BaseTool
}

// NewFreesoundSearchTool creates a new search tool
func NewFreesoundSearchTool() *FreesoundSearchTool {
	return &FreesoundSearchTool{
		BaseTool: tools.NewBaseTool(
			"search_samples",
			"Search Freesound for audio samples matching a query. Returns sample names, durations, and tags.",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "Search query (e.g., 'jazz hi-hat', 'vinyl crackle', '808 kick')",
					},
					"max_results": map[string]interface{}{
						"type":        "integer",
						"description": "Maximum results to return (default: 5)",
					},
					"max_duration": map[string]interface{}{
						"type":        "number",
						"description": "Maximum duration in seconds (default: 10)",
					},
				},
				"required": []string{"query"},
			},
			false,
		),
	}
}

// Execute searches Freesound
func (t *FreesoundSearchTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	query, _ := input["query"].(string)
	maxResults := 5
	if mr, ok := input["max_results"].(float64); ok {
		maxResults = int(mr)
	}
	maxDuration := 10.0
	if md, ok := input["max_duration"].(float64); ok {
		maxDuration = md
	}

	result, err := SearchFreesound(query, maxResults, maxDuration)
	if err != nil {
		return tools.ToolResult{Success: false, Error: err.Error()}, nil
	}

	// Format for Claude
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "Found %d samples:\n", len(result.Results))
	for i, s := range result.Results {
		fmt.Fprintf(&buf, "%d. %s (%.1fs) - tags: %v\n", i+1, s.Name, s.Duration, s.Tags[:min(5, len(s.Tags))])
	}

	return tools.ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"summary": buf.String(),
			"samples": result.Results,
		},
	}, nil
}

// FreesoundDownloadTool downloads a sample
type FreesoundDownloadTool struct {
	*tools.BaseTool
}

// NewFreesoundDownloadTool creates a download tool
func NewFreesoundDownloadTool() *FreesoundDownloadTool {
	return &FreesoundDownloadTool{
		BaseTool: tools.NewBaseTool(
			"download_sample",
			"Download a sample from Freesound to use in Sonic Pi",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"preview_url": map[string]interface{}{
						"type":        "string",
						"description": "The preview URL from search results",
					},
					"filename": map[string]interface{}{
						"type":        "string",
						"description": "Filename to save as (without extension)",
					},
				},
				"required": []string{"preview_url", "filename"},
			},
			false,
		),
	}
}

// Execute downloads the sample
func (t *FreesoundDownloadTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	previewURL, _ := input["preview_url"].(string)
	filename, _ := input["filename"].(string)

	// Save to samples directory
	outputPath := filepath.Join("samples", filename+".mp3")

	if err := DownloadFreesoundSample(previewURL, outputPath); err != nil {
		return tools.ToolResult{Success: false, Error: err.Error()}, nil
	}

	// Get absolute path for Sonic Pi
	absPath, _ := filepath.Abs(outputPath)

	return tools.ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"file_path":     absPath,
			"sonic_pi_path": absPath, // Can use directly in Sonic Pi: sample "/path/to/file.mp3"
			"message":       fmt.Sprintf("Downloaded to %s", absPath),
		},
	}, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
