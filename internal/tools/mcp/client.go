// Package mcp provides MCP client functionality for MogDAW
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is an MCP client for Sonic Pi
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// Config holds MCP client configuration
type Config struct {
	Host    string
	Port    int
	Timeout time.Duration
}

// DefaultConfig returns the default MCP configuration
func DefaultConfig() Config {
	return Config{
		Host:    "localhost",
		Port:    4560, // Sonic Pi MCP default port
		Timeout: 30 * time.Second,
	}
}

// NewClient creates a new MCP client
func NewClient(cfg Config) *Client {
	return &Client{
		baseURL: fmt.Sprintf("http://%s:%d", cfg.Host, cfg.Port),
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// MCPRequest represents an MCP request
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// MCPResponse represents an MCP response
type MCPResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *MCPError       `json:"error,omitempty"`
}

// MCPError represents an MCP error
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// CallTool calls an MCP tool
func (c *Client) CallTool(ctx context.Context, toolName string, args map[string]interface{}) (*MCPResponse, error) {
	req := MCPRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]interface{}{
			"name":      toolName,
			"arguments": args,
		},
	}

	return c.send(ctx, req)
}

// ListTools lists available MCP tools
func (c *Client) ListTools(ctx context.Context) (*MCPResponse, error) {
	req := MCPRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/list",
	}

	return c.send(ctx, req)
}

// send sends an MCP request
func (c *Client) send(ctx context.Context, req MCPRequest) (*MCPResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var mcpResp MCPResponse
	if err := json.Unmarshal(respBody, &mcpResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if mcpResp.Error != nil {
		return nil, fmt.Errorf("MCP error %d: %s", mcpResp.Error.Code, mcpResp.Error.Message)
	}

	return &mcpResp, nil
}

// ExecuteCode executes Sonic Pi code via MCP
func (c *Client) ExecuteCode(ctx context.Context, code string) error {
	_, err := c.CallTool(ctx, "run_code", map[string]interface{}{
		"code": code,
	})
	return err
}

// StopAllJobs stops all running Sonic Pi jobs
func (c *Client) StopAllJobs(ctx context.Context) error {
	_, err := c.CallTool(ctx, "stop", nil)
	return err
}

// IsConnected checks if the MCP server is reachable
func (c *Client) IsConnected(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	_, err := c.ListTools(ctx)
	return err == nil
}
