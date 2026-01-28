// Package builtin provides built-in tools for MogDAW
package builtin

import (
	"context"
	"fmt"

	"github.com/progyan/mogdaw/internal/tools"
	"github.com/progyan/mogdaw/internal/tools/builtin/osc"
)

// SonicPiTool executes Sonic Pi code via OSC
type SonicPiTool struct {
	*tools.BaseTool
	client *osc.Client
}

// NewSonicPiTool creates a new Sonic Pi execution tool
func NewSonicPiTool() *SonicPiTool {
	client := osc.NewClient(osc.DefaultConfig())

	return &SonicPiTool{
		BaseTool: tools.NewBaseTool(
			"sonic_pi_execute",
			"Execute Sonic Pi code to play music. The code will be sent to Sonic Pi for live execution.",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"code": map[string]interface{}{
						"type":        "string",
						"description": "Valid Sonic Pi code to execute",
					},
					"stop_previous": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to stop all previous sounds before executing",
						"default":     true,
					},
				},
				"required": []string{"code"},
			},
			false,
		),
		client: client,
	}
}

// Execute runs the Sonic Pi code
func (t *SonicPiTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	code, ok := input["code"].(string)
	if !ok {
		return nil, fmt.Errorf("code parameter is required and must be a string")
	}

	// Check if we should stop previous sounds
	stopPrevious := true
	if sp, ok := input["stop_previous"].(bool); ok {
		stopPrevious = sp
	}

	if stopPrevious {
		_ = t.client.StopAllJobs() // Ignore error - might fail if nothing playing
	}

	// Execute the code
	if err := t.client.RunCode(code); err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to execute code: %v", err),
		}, nil
	}

	return tools.ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"message": "Code sent to Sonic Pi",
			"code":    code,
		},
	}, nil
}

// IsConnected checks if Sonic Pi is reachable
func (t *SonicPiTool) IsConnected() bool {
	return t.client.IsConnected()
}

// SonicPiStopTool stops all Sonic Pi sounds
type SonicPiStopTool struct {
	*tools.BaseTool
	client *osc.Client
}

// NewSonicPiStopTool creates a new Sonic Pi stop tool
func NewSonicPiStopTool() *SonicPiStopTool {
	client := osc.NewClient(osc.DefaultConfig())

	return &SonicPiStopTool{
		BaseTool: tools.NewBaseTool(
			"sonic_pi_stop",
			"Stop all currently playing Sonic Pi sounds",
			map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
			false,
		),
		client: client,
	}
}

// Execute stops all Sonic Pi sounds
func (t *SonicPiStopTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	if err := t.client.StopAllJobs(); err != nil {
		return tools.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("Failed to stop: %v", err),
		}, nil
	}

	return tools.ToolResult{
		Success: true,
		Data: map[string]interface{}{
			"message": "All sounds stopped",
		},
	}, nil
}

// Global Sonic Pi client for the application
var globalSonicPi *osc.Client

// Global state
var (
	currentCode string
	fastMode    bool
)

// GetSonicPiClient returns the global Sonic Pi OSC client
func GetSonicPiClient() *osc.Client {
	if globalSonicPi == nil {
		globalSonicPi = osc.NewClient(osc.DefaultConfig())
	}
	return globalSonicPi
}

// ReinitSonicPi reinitializes the Sonic Pi client (call after Sonic Pi restart)
func ReinitSonicPi() *osc.Client {
	if globalSonicPi != nil {
		_ = globalSonicPi.Close()
	}
	globalSonicPi = osc.NewClient(osc.DefaultConfig())
	return globalSonicPi
}

// PlayCode is a convenience function to play code on Sonic Pi
func PlayCode(code string) error {
	client := GetSonicPiClient()
	return client.RunCode(code)
}

// StopAll is a convenience function to stop all Sonic Pi sounds
func StopAll() error {
	client := GetSonicPiClient()
	return client.StopAllJobs()
}

// GetSonicPiConfig returns the current Sonic Pi connection config for debugging
func GetSonicPiConfig() (host string, port int, token string) {
	client := GetSonicPiClient()
	return client.GetConfig()
}

// SetCurrentCode stores the currently playing code
func SetCurrentCode(code string) {
	currentCode = code
}

// GetCurrentCode returns the currently playing code
func GetCurrentCode() string {
	return currentCode
}

// SetFastMode enables/disables fast mode (Haiku vs Sonnet)
func SetFastMode(fast bool) {
	fastMode = fast
}

// IsFastMode returns whether fast mode is enabled
func IsFastMode() bool {
	return fastMode
}
