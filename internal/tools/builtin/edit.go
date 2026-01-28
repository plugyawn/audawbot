// Package builtin provides built-in tools for MogDAW
package builtin

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/progyan/mogdaw/internal/tools"
)

// EditOperation represents a single edit operation
type EditOperation struct {
	Action string `json:"action"` // add_loop, remove_loop, modify_loop, set_bpm, add_fx, remove_fx
	Target string `json:"target"` // loop name or "global"
	Code   string `json:"code"`   // new code for add/modify operations
}

// CodeEditor provides surgical edit operations on Sonic Pi code
type CodeEditor struct {
	code string
}

// NewCodeEditor creates a new editor with the given code
func NewCodeEditor(code string) *CodeEditor {
	return &CodeEditor{code: code}
}

// GetCode returns the current code
func (e *CodeEditor) GetCode() string {
	return e.code
}

// SetBPM changes the BPM
func (e *CodeEditor) SetBPM(bpm int) {
	bpmRe := regexp.MustCompile(`use_bpm\s+\d+`)
	if bpmRe.MatchString(e.code) {
		e.code = bpmRe.ReplaceAllString(e.code, fmt.Sprintf("use_bpm %d", bpm))
	} else {
		e.code = fmt.Sprintf("use_bpm %d\n\n%s", bpm, e.code)
	}
}

// AddLoop adds a new live_loop
func (e *CodeEditor) AddLoop(name, body string) {
	newLoop := fmt.Sprintf("\nlive_loop :%s do\n%s\nend\n", name, indentCode(body))
	e.code = e.code + newLoop
}

// RemoveLoop removes a live_loop by name
func (e *CodeEditor) RemoveLoop(name string) bool {
	// Match the entire live_loop block
	pattern := fmt.Sprintf(`(?s)\n?live_loop\s+:%s\s+do.*?\nend\n?`, regexp.QuoteMeta(name))
	re := regexp.MustCompile(pattern)
	if re.MatchString(e.code) {
		e.code = re.ReplaceAllString(e.code, "\n")
		return true
	}
	return false
}

// ModifyLoop replaces a loop's body
func (e *CodeEditor) ModifyLoop(name, newBody string) bool {
	pattern := fmt.Sprintf(`(?s)(live_loop\s+:%s\s+do\s*\n).*?(\nend)`, regexp.QuoteMeta(name))
	re := regexp.MustCompile(pattern)
	if re.MatchString(e.code) {
		replacement := fmt.Sprintf("${1}%s${2}", indentCode(newBody))
		e.code = re.ReplaceAllString(e.code, replacement)
		return true
	}
	return false
}

// WrapLoopWithFX wraps a loop with an effect
func (e *CodeEditor) WrapLoopWithFX(loopName, fxName string, params map[string]float64) bool {
	pattern := fmt.Sprintf(`(?s)(live_loop\s+:%s\s+do\s*\n)(.*?)(\nend)`, regexp.QuoteMeta(loopName))
	re := regexp.MustCompile(pattern)

	if !re.MatchString(e.code) {
		return false
	}

	// Build params string
	var paramParts []string
	for k, v := range params {
		paramParts = append(paramParts, fmt.Sprintf("%s: %.2f", k, v))
	}
	paramStr := ""
	if len(paramParts) > 0 {
		paramStr = ", " + strings.Join(paramParts, ", ")
	}

	replacement := fmt.Sprintf("${1}  with_fx :%s%s do\n  ${2}\n  end${3}", fxName, paramStr)
	e.code = re.ReplaceAllString(e.code, replacement)
	return true
}

// RemoveFXFromLoop removes an effect wrapper from a loop
func (e *CodeEditor) RemoveFXFromLoop(loopName, fxName string) bool {
	// This is complex - for now, just flag it
	// A full implementation would parse and restructure
	return false
}

// GetLoopNames returns all loop names in the code
func (e *CodeEditor) GetLoopNames() []string {
	var names []string
	re := regexp.MustCompile(`live_loop\s+:(\w+)`)
	matches := re.FindAllStringSubmatch(e.code, -1)
	for _, m := range matches {
		names = append(names, m[1])
	}
	return names
}

// GetBPM returns the current BPM
func (e *CodeEditor) GetBPM() int {
	re := regexp.MustCompile(`use_bpm\s+(\d+)`)
	if m := re.FindStringSubmatch(e.code); len(m) > 1 {
		var bpm int
		fmt.Sscanf(m[1], "%d", &bpm)
		return bpm
	}
	return 120
}

// Helper to indent code
func indentCode(code string) string {
	lines := strings.Split(code, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			lines[i] = "  " + line
		}
	}
	return strings.Join(lines, "\n")
}

// EditTool exposes code editing as a tool for the LLM
type EditTool struct {
	*tools.BaseTool
}

// NewEditTool creates a new edit tool
func NewEditTool() *EditTool {
	return &EditTool{
		BaseTool: tools.NewBaseTool(
			"edit_code",
			"Make surgical edits to the current Sonic Pi code without regenerating everything",
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"action": map[string]interface{}{
						"type":        "string",
						"enum":        []string{"add_loop", "remove_loop", "modify_loop", "set_bpm", "list_loops"},
						"description": "The edit action to perform",
					},
					"target": map[string]interface{}{
						"type":        "string",
						"description": "Target loop name (for loop operations)",
					},
					"code": map[string]interface{}{
						"type":        "string",
						"description": "New code content (for add/modify)",
					},
					"bpm": map[string]interface{}{
						"type":        "integer",
						"description": "New BPM value (for set_bpm)",
					},
				},
				"required": []string{"action"},
			},
			false,
		),
	}
}

// Execute performs the edit operation
func (t *EditTool) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	action, _ := input["action"].(string)
	target, _ := input["target"].(string)
	code, _ := input["code"].(string)
	bpm, _ := input["bpm"].(float64)

	currentCode := GetCurrentCode()
	if currentCode == "" {
		return tools.ToolResult{
			Success: false,
			Error:   "No code currently loaded. Generate code first.",
		}, nil
	}

	editor := NewCodeEditor(currentCode)

	switch action {
	case "list_loops":
		loops := editor.GetLoopNames()
		return tools.ToolResult{
			Success: true,
			Data: map[string]interface{}{
				"loops": loops,
				"bpm":   editor.GetBPM(),
			},
		}, nil

	case "add_loop":
		if target == "" || code == "" {
			return tools.ToolResult{Success: false, Error: "add_loop requires target (loop name) and code"}, nil
		}
		editor.AddLoop(target, code)
		SetCurrentCode(editor.GetCode())
		return tools.ToolResult{
			Success: true,
			Data:    map[string]interface{}{"message": fmt.Sprintf("Added loop '%s'", target), "code": editor.GetCode()},
		}, nil

	case "remove_loop":
		if target == "" {
			return tools.ToolResult{Success: false, Error: "remove_loop requires target (loop name)"}, nil
		}
		if editor.RemoveLoop(target) {
			SetCurrentCode(editor.GetCode())
			return tools.ToolResult{
				Success: true,
				Data:    map[string]interface{}{"message": fmt.Sprintf("Removed loop '%s'", target), "code": editor.GetCode()},
			}, nil
		}
		return tools.ToolResult{Success: false, Error: fmt.Sprintf("Loop '%s' not found", target)}, nil

	case "modify_loop":
		if target == "" || code == "" {
			return tools.ToolResult{Success: false, Error: "modify_loop requires target and code"}, nil
		}
		if editor.ModifyLoop(target, code) {
			SetCurrentCode(editor.GetCode())
			return tools.ToolResult{
				Success: true,
				Data:    map[string]interface{}{"message": fmt.Sprintf("Modified loop '%s'", target), "code": editor.GetCode()},
			}, nil
		}
		return tools.ToolResult{Success: false, Error: fmt.Sprintf("Loop '%s' not found", target)}, nil

	case "set_bpm":
		if bpm == 0 {
			return tools.ToolResult{Success: false, Error: "set_bpm requires bpm value"}, nil
		}
		editor.SetBPM(int(bpm))
		SetCurrentCode(editor.GetCode())
		return tools.ToolResult{
			Success: true,
			Data:    map[string]interface{}{"message": fmt.Sprintf("Set BPM to %d", int(bpm)), "code": editor.GetCode()},
		}, nil

	default:
		return tools.ToolResult{Success: false, Error: fmt.Sprintf("Unknown action: %s", action)}, nil
	}
}
