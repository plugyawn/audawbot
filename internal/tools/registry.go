// Package tools provides the tool system for MogDAW
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/progyan/mogdaw/internal/bus"
)

// Tool is the interface that all tools must implement
type Tool interface {
	// Name returns the tool's name
	Name() string

	// Description returns the tool's description for LLM
	Description() string

	// Parameters returns the JSON schema for the tool's parameters
	Parameters() map[string]interface{}

	// Execute runs the tool with the given input
	Execute(ctx context.Context, input map[string]interface{}) (interface{}, error)

	// RequiresPermission returns true if this tool requires user permission
	RequiresPermission() bool
}

// Registry manages all registered tools
type Registry struct {
	mu    sync.RWMutex
	tools map[string]Tool
}

// NewRegistry creates a new tool registry
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register registers a tool with the registry
func (r *Registry) Register(tool Tool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := tool.Name()
	if _, exists := r.tools[name]; exists {
		return fmt.Errorf("tool %s already registered", name)
	}

	r.tools[name] = tool
	return nil
}

// Get returns a tool by name
func (r *Registry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tool, ok := r.tools[name]
	return tool, ok
}

// All returns all registered tools
func (r *Registry) All() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// Names returns all tool names
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	return names
}

// GetByNames returns tools matching the given names
func (r *Registry) GetByNames(names []string) []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]Tool, 0, len(names))
	for _, name := range names {
		if tool, ok := r.tools[name]; ok {
			tools = append(tools, tool)
		}
	}
	return tools
}

// Execute executes a tool by name with the given input
func (r *Registry) Execute(ctx context.Context, name string, input map[string]interface{}) (interface{}, error) {
	tool, ok := r.Get(name)
	if !ok {
		return nil, fmt.Errorf("tool %s not found", name)
	}

	// Emit executing event
	start := time.Now()
	bus.Emit(bus.EventToolExecuting, name, map[string]interface{}{
		"tool_name": name,
		"input":     input,
	})

	// Execute the tool
	result, err := tool.Execute(ctx, input)
	duration := time.Since(start)

	// Emit result event
	if err != nil {
		bus.Emit(bus.EventToolError, name, map[string]interface{}{
			"tool_name": name,
			"error":     err.Error(),
			"duration":  duration.Milliseconds(),
		})
		return nil, err
	}

	bus.Emit(bus.EventToolCompleted, name, map[string]interface{}{
		"tool_name": name,
		"output":    result,
		"duration":  duration.Milliseconds(),
	})

	return result, nil
}

// ToLLMTools converts tools to LLM tool definitions
func (r *Registry) ToLLMTools(names []string) []map[string]interface{} {
	tools := r.GetByNames(names)
	definitions := make([]map[string]interface{}, len(tools))

	for i, tool := range tools {
		definitions[i] = map[string]interface{}{
			"name":        tool.Name(),
			"description": tool.Description(),
			"parameters":  tool.Parameters(),
		}
	}

	return definitions
}

// DefaultRegistry is the default global tool registry
var DefaultRegistry = NewRegistry()

// Register registers a tool with the default registry
func Register(tool Tool) error {
	return DefaultRegistry.Register(tool)
}

// Get returns a tool from the default registry
func Get(name string) (Tool, bool) {
	return DefaultRegistry.Get(name)
}

// Execute executes a tool from the default registry
func Execute(ctx context.Context, name string, input map[string]interface{}) (interface{}, error) {
	return DefaultRegistry.Execute(ctx, name, input)
}

// BaseTool provides common functionality for tools
type BaseTool struct {
	name               string
	description        string
	parameters         map[string]interface{}
	requiresPermission bool
}

// NewBaseTool creates a new base tool
func NewBaseTool(name, description string, parameters map[string]interface{}, requiresPermission bool) *BaseTool {
	return &BaseTool{
		name:               name,
		description:        description,
		parameters:         parameters,
		requiresPermission: requiresPermission,
	}
}

// Name returns the tool's name
func (t *BaseTool) Name() string {
	return t.name
}

// Description returns the tool's description
func (t *BaseTool) Description() string {
	return t.description
}

// Parameters returns the tool's parameters schema
func (t *BaseTool) Parameters() map[string]interface{} {
	return t.parameters
}

// RequiresPermission returns whether the tool requires permission
func (t *BaseTool) RequiresPermission() bool {
	return t.requiresPermission
}

// ToolResult is a helper for returning tool results
type ToolResult struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// JSON returns the result as JSON bytes
func (r ToolResult) JSON() ([]byte, error) {
	return json.Marshal(r)
}
