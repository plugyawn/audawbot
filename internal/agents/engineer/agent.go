// Package engineer implements the Engineer agent
package engineer

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/progyan/mogdaw/internal/agents"
	"github.com/progyan/mogdaw/internal/bus"
	"github.com/progyan/mogdaw/internal/llm"
	"github.com/progyan/mogdaw/internal/tools/builtin"
)

// Agent is the Engineer agent
type Agent struct {
	*agents.BaseAgent
}

// New creates a new Engineer agent
func New() *Agent {
	return &Agent{
		BaseAgent: agents.NewBaseAgent(
			agents.RoleEngineer,
			"Engineer",
			"Generates Sonic Pi code and handles sample selection",
			[]string{"sonic_pi_execute", "search_samples", "analyze_audio"},
			[]string{"generate_code", "execute", "samples"},
		),
	}
}

// SystemPrompt returns the Engineer agent's system prompt
func (a *Agent) SystemPrompt() string {
	return `You are an expert Sonic Pi programmer creating music for MogDAW.

## CRITICAL TIMING RULES (beats skip if you get this wrong!)

1. ALL live_loops MUST complete in the SAME total sleep time to stay in sync
   - If drums loop is 4 beats, bass loop must also be 4 beats total
   - Count your sleeps! They must add up to the same value across loops

2. Common timing patterns (in a 4/4 beat where 1 = one beat):
   - Kick on 1 and 3: sample kick; sleep 2; sample kick; sleep 2  (total = 4)
   - Snare on 2 and 4: sleep 1; sample snare; sleep 2; sample snare; sleep 1

3. CORRECT drum pattern example:
   live_loop :drums do
     sample :bd_haus      # beat 1
     sleep 1
     sample :sn_dub       # beat 2
     sleep 1
     sample :bd_haus      # beat 3
     sleep 1
     sample :sn_dub       # beat 4
     sleep 1              # total = 4 beats
   end

## VERIFIED SYNTHS (use ONLY these)
:beep, :blade, :dark_ambience, :dpulse, :dsaw, :dtri, :fm, :growl, :hollow, :hoover, :kalimba, :piano, :pluck, :pretty_bell, :prophet, :pulse, :saw, :sine, :square, :subpulse, :supersaw, :tb303, :tech_saws, :tri, :zawa

## VERIFIED SAMPLES (use ONLY these)
Kicks: :bd_808, :bd_ada, :bd_boom, :bd_fat, :bd_gas, :bd_haus, :bd_klub, :bd_pure, :bd_sone, :bd_tek, :bd_zome, :bd_zum, :drum_bass_hard, :drum_bass_soft
Snares: :sn_dolf, :sn_dub, :sn_zome, :drum_snare_hard, :drum_snare_soft
Hi-hats: :hat_bdu, :hat_cab, :hat_gem, :hat_metal, :hat_noiz, :hat_raw, :hat_snap, :hat_star, :hat_tap, :hat_zap, :drum_cymbal_closed, :drum_cymbal_open
FX: :vinyl_hiss, :vinyl_scratch, :ambi_drone, :ambi_choir`
}

// Execute processes a code generation task
func (a *Agent) Execute(ctx context.Context, task agents.Task) (*agents.TaskResult, error) {
	// Check if fast mode is enabled
	fastMode := builtin.IsFastMode()
	if fastMode {
		a.EmitStatus(bus.AgentStatusWorking, "Generating code with Haiku (fast)...")
	} else {
		a.EmitStatus(bus.AgentStatusWorking, "Generating Sonic Pi code...")
	}

	// Get the original user request
	userRequest := task.Description
	if req, ok := task.Input["user_input"].(string); ok {
		userRequest = req
	}

	// Get currently playing code for editing context
	currentCode := builtin.GetCurrentCode()
	isEditRequest := isEditIntent(userRequest) && currentCode != ""

	// Get composition from previous agent if available
	composition, ok := task.Input["composition"].(*Composition)
	if !ok {
		if compMap, ok := task.Input["composition"].(map[string]interface{}); ok {
			composition = compositionFromMap(compMap)
		}
	}

	// Build context for Claude
	var compositionContext string
	if composition != nil {
		compositionContext = fmt.Sprintf("\nStyle: %s, Key: %s, BPM: %d\n",
			composition.Style, composition.Key, composition.BPM)
	}

	// Create LLM client
	client, err := llm.NewClient()
	if err != nil {
		a.EmitMessage(fmt.Sprintf("LLM Error: %v - using fallback", err))
		return a.executeFallback(ctx, task, composition)
	}

	// Enable fast mode if set
	if fastMode {
		client.SetFastMode(true)
	}

	// Build the prompt based on whether this is an edit or new creation
	var prompt string
	if isEditRequest {
		a.EmitMessage("Editing current code...")
		prompt = buildEditPrompt(userRequest, currentCode, compositionContext)
	} else {
		prompt = buildCreatePrompt(userRequest, compositionContext)
	}

	a.EmitMessage("Calling Claude...")

	// Call Claude
	response, err := client.SimpleChat(ctx, a.SystemPrompt(), prompt)
	if err != nil {
		a.EmitMessage(fmt.Sprintf("Claude API error: %v - using fallback", err))
		return a.executeFallback(ctx, task, composition)
	}

	// Extract code from response
	code := extractCode(response)

	a.EmitMessage("--- Generated Code ---")
	lines := splitLines(code)
	for i, line := range lines {
		if i < 15 && line != "" {
			a.EmitMessage(line)
		}
	}
	if len(lines) > 15 {
		a.EmitMessage(fmt.Sprintf("... (%d more lines)", len(lines)-15))
	}
	a.EmitMessage("---")

	// Store the code for future edits
	builtin.SetCurrentCode(code)

	// Play the code
	if err := playSonicPi(code); err != nil {
		a.EmitMessage(fmt.Sprintf("Playback error: %v", err))
	} else {
		a.EmitMessage("Playing!")
	}

	a.EmitStatus(bus.AgentStatusComplete, "Done")

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output: map[string]interface{}{
			"code":        code,
			"description": userRequest,
		},
	}, nil
}

// isEditIntent detects if the user wants to edit existing code
func isEditIntent(input string) bool {
	editKeywords := []string{
		"remove", "delete", "take out", "get rid of",
		"add", "put in", "include",
		"change", "modify", "adjust", "tweak",
		"more", "less", "louder", "quieter", "softer",
		"faster", "slower", "speed up", "slow down",
		"the hi-hat", "the bass", "the kick", "the snare", "the drums",
	}
	inputLower := strings.ToLower(input)
	for _, kw := range editKeywords {
		if strings.Contains(inputLower, kw) {
			return true
		}
	}
	return false
}

// buildCreatePrompt builds a prompt for creating new code
func buildCreatePrompt(userRequest, compositionContext string) string {
	return fmt.Sprintf(`Create Sonic Pi code for: "%s"
%s
RULES:
- All live_loops must have the SAME total sleep value (e.g., all = 4 beats)
- Use verified synths and samples only
- Make it sound musical and groovy
- Return ONLY the code, no explanations
- Start with use_bpm`, userRequest, compositionContext)
}

// buildEditPrompt builds a prompt for editing existing code
func buildEditPrompt(userRequest, currentCode, compositionContext string) string {
	return fmt.Sprintf(`CURRENT CODE:
%s

USER REQUEST: "%s"
%s
Modify the code above based on the user's request.
- Keep all loops synchronized (same total sleep)
- Return the COMPLETE modified code
- Return ONLY code, no explanations`, currentCode, userRequest, compositionContext)
}

// executeFallback uses hardcoded templates when Claude is unavailable
func (a *Agent) executeFallback(ctx context.Context, task agents.Task, composition *Composition) (*agents.TaskResult, error) {
	if composition == nil {
		composition = &Composition{BPM: 120, Key: "C minor", Style: "general"}
	}

	code := a.generateCode(composition)
	a.EmitMessage(fmt.Sprintf("(Fallback) Generated %s beat", composition.Style))

	builtin.SetCurrentCode(code.Code)

	if err := playSonicPi(code.Code); err != nil {
		a.EmitMessage(fmt.Sprintf("Note: %v", err))
	} else {
		a.EmitMessage("Playing!")
	}

	a.EmitStatus(bus.AgentStatusComplete, "Done (fallback)")

	return &agents.TaskResult{
		TaskID:  task.ID,
		Success: true,
		Output:  map[string]interface{}{"code": code.Code},
	}, nil
}

// extractCode extracts Sonic Pi code from Claude's response
func extractCode(response string) string {
	codeBlockRe := regexp.MustCompile("(?s)```(?:ruby|sonic-pi)?\\s*\\n(.+?)\\n```")
	matches := codeBlockRe.FindStringSubmatch(response)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return strings.TrimSpace(response)
}

// Composition mirrors the composer's composition type
type Composition struct {
	Key              string              `json:"key"`
	BPM              int                 `json:"bpm"`
	TimeSignature    string              `json:"time_signature"`
	Style            string              `json:"style"`
	Structure        []string            `json:"structure"`
	ChordProgression map[string][]string `json:"chord_progression"`
	DrumPattern      string              `json:"drum_pattern"`
}

// GeneratedCode represents generated Sonic Pi code
type GeneratedCode struct {
	Code        string   `json:"code"`
	Description string   `json:"description"`
	Synths      []string `json:"synths"`
	Samples     []string `json:"samples"`
}

// generateCode generates Sonic Pi code for a composition (fallback)
func (a *Agent) generateCode(comp *Composition) *GeneratedCode {
	var code strings.Builder
	code.WriteString(fmt.Sprintf("use_bpm %d\n\n", comp.BPM))

	switch comp.Style {
	case "lofi":
		code.WriteString(lofiTemplate)
	case "trap":
		code.WriteString(trapTemplate)
	case "house":
		code.WriteString(houseTemplate)
	default:
		code.WriteString(genericTemplate)
	}

	return &GeneratedCode{Code: code.String(), Description: comp.Style + " beat"}
}

var lofiTemplate = `live_loop :drums do
  with_fx :lpf, cutoff: 80 do
    sample :bd_fat, amp: 0.8
    sleep 1
    sample :sn_dub, amp: 0.6
    sleep 1
  end
end

live_loop :hats do
  sample :hat_tap, amp: 0.3
  sleep 0.5
end

live_loop :vinyl do
  sample :vinyl_hiss, amp: 0.2
  sleep 4
end
`

var trapTemplate = `live_loop :kick do
  sample :bd_808, amp: 1.2
  sleep 2
  sample :bd_808, amp: 0.9
  sleep 2
end

live_loop :snare do
  sleep 2
  sample :sn_dolf, amp: 0.8
  sleep 2
end

live_loop :hats do
  16.times do
    sample :hat_tap, amp: rrand(0.2, 0.4)
    sleep 0.25
  end
end
`

var houseTemplate = `live_loop :kick do
  sample :bd_haus
  sleep 1
end

live_loop :hats do
  sleep 0.5
  sample :drum_cymbal_open, amp: 0.3, finish: 0.1
  sleep 0.5
end

live_loop :clap do
  sleep 1
  sample :sn_dub, amp: 0.6
  sleep 1
end
`

var genericTemplate = `live_loop :drums do
  sample :drum_bass_hard
  sleep 1
  sample :drum_snare_hard
  sleep 1
end

live_loop :hats do
  sample :drum_cymbal_closed, amp: 0.5
  sleep 0.5
end
`

func splitLines(s string) []string {
	return strings.Split(s, "\n")
}

func compositionFromMap(m map[string]interface{}) *Composition {
	comp := &Composition{BPM: 120, Key: "C minor", Style: "general"}
	if v, ok := m["bpm"].(float64); ok {
		comp.BPM = int(v)
	}
	if v, ok := m["key"].(string); ok {
		comp.Key = v
	}
	if v, ok := m["style"].(string); ok {
		comp.Style = v
	}
	return comp
}

func playSonicPi(code string) error {
	return builtin.PlayCode(code)
}

var _ agents.Agent = (*Agent)(nil)
