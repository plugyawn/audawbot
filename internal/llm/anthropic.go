// Package llm provides LLM integration for MogDAW
package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Client wraps the Anthropic client
type Client struct {
	client   anthropic.Client
	model    anthropic.Model
	fastMode bool
}

// Model constants
const (
	ModelSonnet = "claude-sonnet-4-5"
	ModelHaiku  = "claude-haiku-4-5"
)

// Message represents a conversation message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ToolDefinition defines a tool that can be used by the LLM
type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// Response represents an LLM response
type Response struct {
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	StopReason string     `json:"stop_reason"`
	Usage      Usage      `json:"usage"`
}

// ToolCall represents a tool call from the LLM
type ToolCall struct {
	ID    string                 `json:"id"`
	Name  string                 `json:"name"`
	Input map[string]interface{} `json:"input"`
}

// ToolHandler is a function that handles tool calls
type ToolHandler func(name string, input map[string]interface{}) (string, error)

// Usage represents token usage
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// NewClient creates a new Anthropic client
func NewClient() (*Client, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY environment variable not set")
	}

	client := anthropic.NewClient(
		option.WithAPIKey(apiKey),
	)

	return &Client{
		client: client,
		model:  "claude-sonnet-4-5",
	}, nil
}

// SetModel sets the model to use
func (c *Client) SetModel(model string) {
	c.model = anthropic.Model(model)
}

// SetFastMode enables/disables fast mode (uses Haiku instead of Sonnet)
func (c *Client) SetFastMode(fast bool) {
	c.fastMode = fast
	if fast {
		c.model = ModelHaiku
	} else {
		c.model = ModelSonnet
	}
}

// IsFastMode returns whether fast mode is enabled
func (c *Client) IsFastMode() bool {
	return c.fastMode
}

// Chat sends a chat request to Claude
func (c *Client) Chat(ctx context.Context, systemPrompt string, messages []Message, tools []ToolDefinition) (*Response, error) {
	// Convert messages to Anthropic format
	anthropicMessages := make([]anthropic.MessageParam, len(messages))
	for i, msg := range messages {
		anthropicMessages[i] = anthropic.MessageParam{
			Role: anthropic.MessageParamRole(msg.Role),
			Content: []anthropic.ContentBlockParamUnion{
				anthropic.NewTextBlock(msg.Content),
			},
		}
	}

	// Build parameters
	params := anthropic.MessageNewParams{
		Model:     c.model,
		MaxTokens: 4096,
		Messages:  anthropicMessages,
	}

	// Add system prompt if provided
	if systemPrompt != "" {
		params.System = []anthropic.TextBlockParam{
			{Text: systemPrompt},
		}
	}

	// Add tools if provided
	if len(tools) > 0 {
		anthropicTools := make([]anthropic.ToolUnionParam, len(tools))
		for i, tool := range tools {
			// Convert parameters to input schema
			schemaBytes, _ := json.Marshal(tool.Parameters)
			var inputSchema anthropic.ToolInputSchemaParam
			json.Unmarshal(schemaBytes, &inputSchema)

			anthropicTools[i] = anthropic.ToolUnionParam{
				OfTool: &anthropic.ToolParam{
					Name:        tool.Name,
					Description: anthropic.String(tool.Description),
					InputSchema: inputSchema,
				},
			}
		}
		params.Tools = anthropicTools
	}

	// Send request
	resp, err := c.client.Messages.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Parse response
	response := &Response{
		StopReason: string(resp.StopReason),
		Usage: Usage{
			InputTokens:  int(resp.Usage.InputTokens),
			OutputTokens: int(resp.Usage.OutputTokens),
		},
	}

	// Extract content and tool calls
	for _, block := range resp.Content {
		switch block.Type {
		case "text":
			response.Content += block.Text
		case "tool_use":
			var input map[string]interface{}
			json.Unmarshal(block.Input, &input)

			response.ToolCalls = append(response.ToolCalls, ToolCall{
				ID:    block.ID,
				Name:  block.Name,
				Input: input,
			})
		}
	}

	return response, nil
}

// SimpleChat sends a simple chat request without tools
func (c *Client) SimpleChat(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	resp, err := c.Chat(ctx, systemPrompt, []Message{
		{Role: "user", Content: userMessage},
	}, nil)
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}

// StreamCallbacks holds callbacks for different stream events
type StreamCallbacks struct {
	OnThinking func(string) // Called with thinking content
	OnText     func(string) // Called with text content
}

// SimpleChatWithCallback sends a chat request and calls the callback for each streamed chunk
func (c *Client) SimpleChatWithCallback(ctx context.Context, systemPrompt, userMessage string, onChunk func(string)) (string, error) {
	return c.SimpleChatWithThinking(ctx, systemPrompt, userMessage, StreamCallbacks{
		OnText: onChunk,
	})
}

// EditTools returns the tool definitions for code editing
func EditTools() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "list_loops",
			Description: "List all loops in the current code and get the BPM",
			Parameters: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "add_loop",
			Description: "Add a new live_loop to the code",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name for the new loop (e.g., 'hats', 'bass')",
					},
					"code": map[string]interface{}{
						"type":        "string",
						"description": "The Sonic Pi code for inside the loop (without live_loop wrapper)",
					},
				},
				"required": []string{"name", "code"},
			},
		},
		{
			Name:        "remove_loop",
			Description: "Remove a live_loop from the code by name",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the loop to remove",
					},
				},
				"required": []string{"name"},
			},
		},
		{
			Name:        "modify_loop",
			Description: "Replace the contents of an existing loop",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Name of the loop to modify",
					},
					"code": map[string]interface{}{
						"type":        "string",
						"description": "New code for inside the loop",
					},
				},
				"required": []string{"name", "code"},
			},
		},
		{
			Name:        "set_bpm",
			Description: "Change the BPM of the code",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"bpm": map[string]interface{}{
						"type":        "integer",
						"description": "New BPM value",
					},
				},
				"required": []string{"bpm"},
			},
		},
		{
			Name:        "done",
			Description: "Call this when you've finished making all edits",
			Parameters: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
	}
}

// ProducerTools returns tool definitions for the full production workflow
// This includes: analyzing timeline, searching Freesound, downloading samples,
// transcribing to MIDI, and adding samples to code
func ProducerTools() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "analyze_timeline",
			Description: "Analyze the current music timeline to see what elements exist (drums, bass, melody, FX) and find gaps. Call this first to understand what's there.",
			Parameters: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "search_samples",
			Description: "Search Freesound for audio samples. Use specific queries like 'jazz hi-hat brush', 'vinyl crackle loop', '808 kick'. Returns sample names, durations, and preview URLs.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "Search query for samples",
					},
					"max_results": map[string]interface{}{
						"type":        "integer",
						"description": "Maximum results (default: 5)",
					},
					"max_duration": map[string]interface{}{
						"type":        "number",
						"description": "Maximum sample duration in seconds (default: 10)",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "download_sample",
			Description: "Download a sample from Freesound. Use the preview_url from search results.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"preview_url": map[string]interface{}{
						"type":        "string",
						"description": "The preview URL from search results",
					},
					"filename": map[string]interface{}{
						"type":        "string",
						"description": "Filename to save (without extension)",
					},
				},
				"required": []string{"preview_url", "filename"},
			},
		},
		{
			Name:        "transcribe_audio",
			Description: "Convert an audio file to MIDI JSON to understand its musical content. Shows notes, timing, and velocity. Use this to analyze a downloaded sample before adding it.",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"audio_path": map[string]interface{}{
						"type":        "string",
						"description": "Path to the audio file",
					},
				},
				"required": []string{"audio_path"},
			},
		},
		{
			Name:        "add_sample_to_code",
			Description: "Add a downloaded sample to the Sonic Pi code as a new loop",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"sample_path": map[string]interface{}{
						"type":        "string",
						"description": "Full path to the sample file",
					},
					"loop_name": map[string]interface{}{
						"type":        "string",
						"description": "Name for the loop (e.g., 'vinyl', 'hihat')",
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
						"description": "Stretch to fit this many beats",
					},
				},
				"required": []string{"sample_path", "loop_name"},
			},
		},
		{
			Name:        "list_loops",
			Description: "List all loops in the current code",
			Parameters: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "add_loop",
			Description: "Add a new Sonic Pi loop with custom code",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Loop name",
					},
					"code": map[string]interface{}{
						"type":        "string",
						"description": "Sonic Pi code for inside the loop",
					},
				},
				"required": []string{"name", "code"},
			},
		},
		{
			Name:        "remove_loop",
			Description: "Remove a loop by name",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]interface{}{
						"type":        "string",
						"description": "Loop name to remove",
					},
				},
				"required": []string{"name"},
			},
		},
		{
			Name:        "play_code",
			Description: "Play the current code in Sonic Pi to hear it",
			Parameters: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
		{
			Name:        "done",
			Description: "Call when finished with all changes",
			Parameters: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			},
		},
	}
}

// ChatWithToolsStreaming sends a chat with tools and streams thinking/text, calling tools as needed
func (c *Client) ChatWithToolsStreaming(ctx context.Context, systemPrompt, userMessage string, tools []ToolDefinition, toolHandler ToolHandler, callbacks StreamCallbacks) (string, error) {
	messages := []anthropic.MessageParam{
		{
			Role: anthropic.MessageParamRoleUser,
			Content: []anthropic.ContentBlockParamUnion{
				anthropic.NewTextBlock(userMessage),
			},
		},
	}

	// Convert tools
	anthropicTools := make([]anthropic.ToolUnionParam, len(tools))
	for i, tool := range tools {
		schemaBytes, _ := json.Marshal(tool.Parameters)
		var inputSchema anthropic.ToolInputSchemaParam
		json.Unmarshal(schemaBytes, &inputSchema)

		anthropicTools[i] = anthropic.ToolUnionParam{
			OfTool: &anthropic.ToolParam{
				Name:        tool.Name,
				Description: anthropic.String(tool.Description),
				InputSchema: inputSchema,
			},
		}
	}

	maxIterations := 10
	var finalContent string

	for i := 0; i < maxIterations; i++ {
		params := anthropic.MessageNewParams{
			Model:     c.model,
			MaxTokens: 8000,
			Messages:  messages,
			Tools:     anthropicTools,
		}

		if systemPrompt != "" {
			params.System = []anthropic.TextBlockParam{{Text: systemPrompt}}
		}

		// Enable thinking if not fast mode
		if !c.fastMode {
			params.Thinking = anthropic.ThinkingConfigParamUnion{
				OfThinkingConfigEnabled: &anthropic.ThinkingConfigEnabledParam{
					Type:         "enabled",
					BudgetTokens: 3000,
				},
			}
		}

		// Stream the response
		stream := c.client.Messages.NewStreaming(ctx, params)

		var textContent string
		var toolCalls []ToolCall
		var currentToolCall *ToolCall
		var currentToolInput string
		var isThinking bool
		var stopReason string

		for stream.Next() {
			event := stream.Current()

			switch evt := event.AsAny().(type) {
			case anthropic.ContentBlockStartEvent:
				if evt.ContentBlock.Type == "thinking" {
					isThinking = true
				} else if evt.ContentBlock.Type == "tool_use" {
					currentToolCall = &ToolCall{
						ID:   evt.ContentBlock.ID,
						Name: evt.ContentBlock.Name,
					}
					currentToolInput = ""
					isThinking = false
				} else {
					isThinking = false
				}

			case anthropic.ContentBlockDeltaEvent:
				if isThinking {
					if evt.Delta.Thinking != "" && callbacks.OnThinking != nil {
						callbacks.OnThinking(evt.Delta.Thinking)
					}
				} else if currentToolCall != nil {
					// Accumulate tool input JSON
					if evt.Delta.PartialJSON != "" {
						currentToolInput += evt.Delta.PartialJSON
					}
				} else {
					if evt.Delta.Text != "" {
						textContent += evt.Delta.Text
						if callbacks.OnText != nil {
							callbacks.OnText(evt.Delta.Text)
						}
					}
				}

			case anthropic.ContentBlockStopEvent:
				if currentToolCall != nil {
					// Parse the accumulated JSON - ensure we always have a valid map
					input := make(map[string]interface{})
					if currentToolInput != "" {
						if err := json.Unmarshal([]byte(currentToolInput), &input); err != nil {
							log.Printf("Failed to parse tool input JSON: %v, raw: %s", err, currentToolInput)
						}
					}
					log.Printf("Tool call: %s, ID: %s, Input: %v", currentToolCall.Name, currentToolCall.ID, input)
					currentToolCall.Input = input
					toolCalls = append(toolCalls, *currentToolCall)
					currentToolCall = nil
					currentToolInput = ""
				}
				isThinking = false

			case anthropic.MessageDeltaEvent:
				stopReason = evt.Delta.StopReason
			}
		}

		if err := stream.Err(); err != nil {
			return finalContent, fmt.Errorf("stream error: %w", err)
		}

		// Check stop reason
		if stopReason == "end_turn" || len(toolCalls) == 0 {
			finalContent = textContent
			break
		}

		// Handle tool calls
		var toolResults []anthropic.ContentBlockParamUnion
		for _, tc := range toolCalls {
			if tc.Name == "done" {
				return finalContent, nil
			}

			if toolHandler != nil {
				result, err := toolHandler(tc.Name, tc.Input)
				if err != nil {
					result = fmt.Sprintf("Error: %v", err)
				}
				if callbacks.OnText != nil {
					callbacks.OnText(fmt.Sprintf("\n[Tool: %s] %s\n", tc.Name, truncate(result, 100)))
				}
				toolResults = append(toolResults, anthropic.NewToolResultBlock(tc.ID, result, false))
			}
		}

		// Add assistant message and tool results to conversation
		var assistantContent []anthropic.ContentBlockParamUnion
		if textContent != "" {
			assistantContent = append(assistantContent, anthropic.NewTextBlock(textContent))
		}
		for _, tc := range toolCalls {
			// Ensure input is never nil and convert to raw JSON
			input := tc.Input
			if input == nil {
				input = make(map[string]interface{})
			}
			// Marshal input to json.RawMessage for the API
			inputBytes, _ := json.Marshal(input)
			log.Printf("Adding tool use to assistant message: %s, ID: %s, Input JSON: %s", tc.Name, tc.ID, string(inputBytes))
			assistantContent = append(assistantContent, anthropic.ContentBlockParamUnion{
				OfRequestToolUseBlock: &anthropic.ToolUseBlockParam{
					ID:    tc.ID,
					Name:  tc.Name,
					Input: json.RawMessage(inputBytes),
				},
			})
		}

		messages = append(messages, anthropic.MessageParam{
			Role:    anthropic.MessageParamRoleAssistant,
			Content: assistantContent,
		})

		messages = append(messages, anthropic.MessageParam{
			Role:    anthropic.MessageParamRoleUser,
			Content: toolResults,
		})

		finalContent = textContent
	}

	return finalContent, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// SimpleChatWithThinking sends a chat request with extended thinking enabled
func (c *Client) SimpleChatWithThinking(ctx context.Context, systemPrompt, userMessage string, callbacks StreamCallbacks) (string, error) {
	// Build messages
	messages := []anthropic.MessageParam{
		{
			Role: anthropic.MessageParamRoleUser,
			Content: []anthropic.ContentBlockParamUnion{
				anthropic.NewTextBlock(userMessage),
			},
		},
	}

	// Build parameters
	params := anthropic.MessageNewParams{
		Model:     c.model,
		MaxTokens: 16000, // Need higher limit for thinking
		Messages:  messages,
	}

	if systemPrompt != "" {
		params.System = []anthropic.TextBlockParam{
			{Text: systemPrompt},
		}
	}

	// Enable extended thinking if not in fast mode
	if !c.fastMode {
		params.Thinking = anthropic.ThinkingConfigParamUnion{
			OfThinkingConfigEnabled: &anthropic.ThinkingConfigEnabledParam{
				Type:         "enabled",
				BudgetTokens: 5000, // Allow up to 5k tokens of thinking
			},
		}
	}

	// Use streaming
	stream := c.client.Messages.NewStreaming(ctx, params)

	var fullContent string
	var isThinking bool

	for stream.Next() {
		event := stream.Current()

		switch evt := event.AsAny().(type) {
		case anthropic.ContentBlockStartEvent:
			// Check if this is a thinking block
			if evt.ContentBlock.Type == "thinking" {
				isThinking = true
			} else {
				isThinking = false
			}
		case anthropic.ContentBlockDeltaEvent:
			if isThinking {
				if evt.Delta.Thinking != "" && callbacks.OnThinking != nil {
					callbacks.OnThinking(evt.Delta.Thinking)
				}
			} else {
				if evt.Delta.Text != "" {
					fullContent += evt.Delta.Text
					if callbacks.OnText != nil {
						callbacks.OnText(evt.Delta.Text)
					}
				}
			}
		case anthropic.ContentBlockStopEvent:
			isThinking = false
		}
	}

	if err := stream.Err(); err != nil {
		return fullContent, fmt.Errorf("stream error: %w", err)
	}

	return fullContent, nil
}
