// MogDAW Web - Web UI for MogDAW
package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/progyan/mogdaw/internal/llm"
	"github.com/progyan/mogdaw/internal/tools/builtin"
)

//go:embed static/*
var staticFiles embed.FS

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Server struct {
	clients     map[*websocket.Conn]bool
	clientsMu   sync.RWMutex
	currentCode string
	fastMode    bool
	trackStates map[string]*TrackState
	trackMu     sync.RWMutex
}

// TrackState holds UI state for each track
type TrackState struct {
	Name   string  `json:"name"`
	Muted  bool    `json:"muted"`
	Soloed bool    `json:"soloed"`
	Volume float64 `json:"volume"`
	Color  string  `json:"color"`
}

type Message struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type GenerateRequest struct {
	Prompt string `json:"prompt"`
}

type CodeResponse struct {
	Code   string   `json:"code"`
	Loops  []Loop   `json:"loops"`
	BPM    int      `json:"bpm"`
}

type Loop struct {
	Name    string   `json:"name"`
	Samples []string `json:"samples"`
	Synths  []string `json:"synths"`
	Beats   float64  `json:"beats"`
	Type    string   `json:"type,omitempty"`
	Muted   bool     `json:"muted,omitempty"`
	Soloed  bool     `json:"soloed,omitempty"`
	Volume  float64  `json:"volume,omitempty"`
}

// Request types for track controls
type TrackMuteRequest struct {
	Track string `json:"track"`
	Muted bool   `json:"muted"`
}

type TrackSoloRequest struct {
	Track  string `json:"track"`
	Soloed bool   `json:"soloed"`
}

type TrackVolumeRequest struct {
	Track  string  `json:"track"`
	Volume float64 `json:"volume"`
}

type TrackRemoveRequest struct {
	Track string `json:"track"`
}

type BPMChangeRequest struct {
	BPM int `json:"bpm"`
}

func main() {
	server := &Server{
		clients:     make(map[*websocket.Conn]bool),
		trackStates: make(map[string]*TrackState),
	}

	// Setup Freesound credentials from environment or defaults
	freesoundKey := os.Getenv("FREESOUND_API_KEY")
	if freesoundKey == "" {
		freesoundKey = "RViTaw6kO70JZqxW53oCeNHJVROXiKLyD597i5o9" // Default key
	}
	builtin.SetFreesoundCredentials(freesoundKey, os.Getenv("FREESOUND_CLIENT_ID"))
	log.Printf("Freesound API configured")

	// Serve static files
	staticFS, _ := fs.Sub(staticFiles, "static")
	http.Handle("/", http.FileServer(http.FS(staticFS)))

	// WebSocket endpoint
	http.HandleFunc("/ws", server.handleWebSocket)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("MogDAW Web running at http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	s.clientsMu.Lock()
	s.clients[conn] = true
	s.clientsMu.Unlock()

	defer func() {
		s.clientsMu.Lock()
		delete(s.clients, conn)
		s.clientsMu.Unlock()
	}()

	// Send current state
	if s.currentCode != "" {
		s.sendCode(conn, s.currentCode)
	}

	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			break
		}

		switch msg.Type {
		case "generate":
			var req GenerateRequest
			data, _ := json.Marshal(msg.Payload)
			json.Unmarshal(data, &req)
			s.handleGenerate(conn, req.Prompt)

		case "stop":
			builtin.StopAll()
			s.broadcast(Message{Type: "stopped", Payload: nil})

		case "fast_mode":
			s.fastMode = !s.fastMode
			builtin.SetFastMode(s.fastMode)
			s.broadcast(Message{Type: "fast_mode", Payload: s.fastMode})

		case "track_mute":
			var req TrackMuteRequest
			data, _ := json.Marshal(msg.Payload)
			json.Unmarshal(data, &req)
			s.handleTrackMute(req.Track, req.Muted)

		case "track_solo":
			var req TrackSoloRequest
			data, _ := json.Marshal(msg.Payload)
			json.Unmarshal(data, &req)
			s.handleTrackSolo(req.Track, req.Soloed)

		case "track_volume":
			var req TrackVolumeRequest
			data, _ := json.Marshal(msg.Payload)
			json.Unmarshal(data, &req)
			s.handleTrackVolume(req.Track, req.Volume)

		case "track_remove":
			var req TrackRemoveRequest
			data, _ := json.Marshal(msg.Payload)
			json.Unmarshal(data, &req)
			s.handleTrackRemove(req.Track)

		case "bpm_change":
			var req BPMChangeRequest
			data, _ := json.Marshal(msg.Payload)
			json.Unmarshal(data, &req)
			s.handleBPMChange(req.BPM)

		case "play":
			s.handlePlay()
		}
	}
}

// Track state handlers

func (s *Server) handleTrackMute(track string, muted bool) {
	s.trackMu.Lock()
	if s.trackStates[track] == nil {
		s.trackStates[track] = &TrackState{Name: track, Volume: 1.0}
	}
	s.trackStates[track].Muted = muted
	s.trackMu.Unlock()

	log.Printf("Track %s muted: %v", track, muted)

	// Broadcast updated track states
	s.broadcastTrackStates()
}

func (s *Server) handleTrackSolo(track string, soloed bool) {
	s.trackMu.Lock()
	if s.trackStates[track] == nil {
		s.trackStates[track] = &TrackState{Name: track, Volume: 1.0}
	}
	s.trackStates[track].Soloed = soloed
	s.trackMu.Unlock()

	log.Printf("Track %s soloed: %v", track, soloed)

	// Broadcast updated track states
	s.broadcastTrackStates()
}

func (s *Server) handleTrackVolume(track string, volume float64) {
	s.trackMu.Lock()
	if s.trackStates[track] == nil {
		s.trackStates[track] = &TrackState{Name: track, Volume: 1.0}
	}
	s.trackStates[track].Volume = volume
	s.trackMu.Unlock()

	log.Printf("Track %s volume: %.2f", track, volume)
}

func (s *Server) handleTrackRemove(track string) {
	log.Printf("Removing track: %s", track)

	// Use the code editor to remove the loop
	ed := builtin.NewCodeEditor(s.currentCode)
	if ed.RemoveLoop(track) {
		s.currentCode = ed.GetCode()
		builtin.SetCurrentCode(s.currentCode)

		// Remove track state
		s.trackMu.Lock()
		delete(s.trackStates, track)
		s.trackMu.Unlock()

		// Replay the modified code
		builtin.StopAll()
		time.Sleep(100 * time.Millisecond)
		if err := builtin.PlayCode(s.currentCode); err != nil {
			s.broadcast(Message{Type: "error", Payload: err.Error()})
			return
		}

		s.broadcastCode(s.currentCode)
		s.broadcast(Message{Type: "status", Payload: fmt.Sprintf("Removed track '%s'", track)})
	} else {
		s.broadcast(Message{Type: "warning", Payload: fmt.Sprintf("Track '%s' not found", track)})
	}
}

func (s *Server) handleBPMChange(bpm int) {
	if bpm < 20 || bpm > 300 {
		s.broadcast(Message{Type: "warning", Payload: "BPM must be between 20 and 300"})
		return
	}

	log.Printf("Changing BPM to: %d", bpm)

	// Use the code editor to change BPM
	ed := builtin.NewCodeEditor(s.currentCode)
	ed.SetBPM(bpm)
	s.currentCode = ed.GetCode()
	builtin.SetCurrentCode(s.currentCode)

	// Replay the modified code
	builtin.StopAll()
	time.Sleep(100 * time.Millisecond)
	if err := builtin.PlayCode(s.currentCode); err != nil {
		s.broadcast(Message{Type: "error", Payload: err.Error()})
		return
	}

	s.broadcastCode(s.currentCode)
	s.broadcast(Message{Type: "status", Payload: fmt.Sprintf("BPM changed to %d", bpm)})
}

func (s *Server) handlePlay() {
	if s.currentCode == "" {
		s.broadcast(Message{Type: "status", Payload: "No code to play. Generate music first."})
		return
	}

	log.Printf("Replaying current code")

	// Stop any currently playing code first
	builtin.StopAll()
	time.Sleep(100 * time.Millisecond)

	// Play the stored code
	if err := builtin.PlayCode(s.currentCode); err != nil {
		s.broadcast(Message{Type: "error", Payload: err.Error()})
		return
	}

	s.broadcastCode(s.currentCode)
	s.broadcast(Message{Type: "status", Payload: "Playing!"})
}

func (s *Server) broadcastTrackStates() {
	s.trackMu.RLock()
	states := make(map[string]*TrackState)
	for k, v := range s.trackStates {
		states[k] = v
	}
	s.trackMu.RUnlock()

	s.broadcast(Message{
		Type: "track_state",
		Payload: map[string]interface{}{
			"tracks": states,
		},
	})
}

// getUIContext returns a string describing the current UI state for LLM context
func (s *Server) getUIContext() string {
	s.trackMu.RLock()
	defer s.trackMu.RUnlock()

	if len(s.trackStates) == 0 {
		return "No track state changes"
	}

	var parts []string
	for name, state := range s.trackStates {
		status := "playing"
		if state.Muted {
			status = "muted"
		} else if state.Soloed {
			status = "soloed"
		}
		if state.Volume != 1.0 {
			parts = append(parts, fmt.Sprintf("%s: %s at %.0f%% volume", name, status, state.Volume*100))
		} else {
			parts = append(parts, fmt.Sprintf("%s: %s", name, status))
		}
	}
	return strings.Join(parts, ", ")
}

func (s *Server) handleGenerate(conn *websocket.Conn, prompt string) {
	s.broadcast(Message{Type: "status", Payload: "Generating..."})

	// Check request type
	isEdit := s.currentCode != "" && isEditIntent(prompt)
	isProduce := s.currentCode != "" && isProduceIntent(prompt)

	client, err := llm.NewClient()
	if err != nil {
		s.broadcast(Message{Type: "error", Payload: err.Error()})
		return
	}

	if s.fastMode {
		client.SetFastMode(true)
	}

	// Use full producer workflow for sample searching/adding
	if isProduce {
		s.handleProduceWithTools(client, prompt)
		return
	}

	// Use tool-based editing for simple modifications
	if isEdit {
		s.handleEditWithTools(client, prompt)
		return
	}

	// Check if user wants a full song vs a loop
	wantsSong := containsAny(strings.ToLower(prompt), []string{"song", "full", "track", "complete", "arrangement", "structure"})

	var llmPrompt string

	// If we have existing code, include it as context
	if s.currentCode != "" {
		editor := builtin.NewCodeEditor(s.currentCode)
		loops := editor.GetLoopNames()
		bpm := editor.GetBPM()

		llmPrompt = fmt.Sprintf(`EXISTING CODE (BPM: %d, Loops: %v):
%s

USER REQUEST: "%s"

INSTRUCTIONS:
- If the user wants to ADD something, keep existing loops and add new ones
- If the user wants to MODIFY something, update the relevant loops
- If the user wants something COMPLETELY DIFFERENT, you may replace everything
- All live_loops must total the SAME number of beats
- Return the COMPLETE code (existing + modifications)`, bpm, loops, s.currentCode, prompt)
	} else if wantsSong {
		llmPrompt = fmt.Sprintf(`Create a FULL SONG in Sonic Pi: "%s"

Structure it with sections using the 'at' function for timing:
- Intro (0-8 beats)
- Verse (8-40 beats)
- Chorus (40-72 beats)
- Verse 2 (72-104 beats)
- Chorus 2 (104-136 beats)
- Outro (136-152 beats)

Make it ~2-3 minutes long. Return only the code.`, prompt)
	} else {
		llmPrompt = fmt.Sprintf(`Create Sonic Pi code: "%s"

CRITICAL: All live_loops must total the SAME number of beats (e.g., if drums=4 beats, bass must also=4 beats).

Return only code starting with use_bpm.`, prompt)
	}

	systemPrompt := `You are a Sonic Pi expert creating professional music.
Key rules:
1. All live_loops must have identical total sleep values
2. For full songs, use 'at' and 'in_thread' to schedule sections
3. Make it sound professional and groovy
4. When given existing code, preserve and build upon it unless asked to replace`

	// Stream the response with thinking
	s.broadcast(Message{Type: "stream_start", Payload: nil})

	if !s.fastMode {
		s.broadcast(Message{Type: "thinking_start", Payload: nil})
	}

	response, err := client.SimpleChatWithThinking(context.Background(), systemPrompt, llmPrompt, llm.StreamCallbacks{
		OnThinking: func(chunk string) {
			s.broadcast(Message{Type: "thinking", Payload: chunk})
		},
		OnText: func(chunk string) {
			s.broadcast(Message{Type: "stream", Payload: chunk})
		},
	})

	if err != nil {
		s.broadcast(Message{Type: "error", Payload: err.Error()})
		return
	}

	s.broadcast(Message{Type: "stream_end", Payload: nil})

	code := extractCode(response)
	s.playNewCode(code)
}

func (s *Server) handleEditWithTools(client *llm.Client, prompt string) {
	s.broadcast(Message{Type: "status", Payload: "Editing with tools..."})

	// Get current loops for context
	editor := builtin.NewCodeEditor(s.currentCode)
	loops := editor.GetLoopNames()
	bpm := editor.GetBPM()

	systemPrompt := `You are editing Sonic Pi code using tools. You have access to:
- list_loops: See what loops exist
- add_loop: Add a new loop
- remove_loop: Remove a loop
- modify_loop: Change a loop's code
- set_bpm: Change tempo
- done: Finish editing

Make surgical edits - don't regenerate everything. Keep loops synchronized (same total sleep).`

	userPrompt := fmt.Sprintf(`Current code has these loops: %v at %d BPM

User request: "%s"

Use the tools to make the requested changes. Call 'done' when finished.`, loops, bpm, prompt)

	s.broadcast(Message{Type: "stream_start", Payload: nil})
	if !s.fastMode {
		s.broadcast(Message{Type: "thinking_start", Payload: nil})
	}

	// Tool handler
	toolHandler := func(name string, input map[string]interface{}) (string, error) {
		log.Printf("Tool call: %s with %v", name, input)

		switch name {
		case "list_loops":
			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			return fmt.Sprintf("Loops: %v, BPM: %d", ed.GetLoopNames(), ed.GetBPM()), nil

		case "add_loop":
			loopName, _ := input["name"].(string)
			code, _ := input["code"].(string)
			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			ed.AddLoop(loopName, code)
			builtin.SetCurrentCode(ed.GetCode())
			s.currentCode = ed.GetCode()
			return fmt.Sprintf("Added loop '%s'", loopName), nil

		case "remove_loop":
			loopName, _ := input["name"].(string)
			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			if ed.RemoveLoop(loopName) {
				builtin.SetCurrentCode(ed.GetCode())
				s.currentCode = ed.GetCode()
				return fmt.Sprintf("Removed loop '%s'", loopName), nil
			}
			return fmt.Sprintf("Loop '%s' not found", loopName), nil

		case "modify_loop":
			loopName, _ := input["name"].(string)
			code, _ := input["code"].(string)
			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			if ed.ModifyLoop(loopName, code) {
				builtin.SetCurrentCode(ed.GetCode())
				s.currentCode = ed.GetCode()
				return fmt.Sprintf("Modified loop '%s'", loopName), nil
			}
			return fmt.Sprintf("Loop '%s' not found", loopName), nil

		case "set_bpm":
			bpmVal, _ := input["bpm"].(float64)
			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			ed.SetBPM(int(bpmVal))
			builtin.SetCurrentCode(ed.GetCode())
			s.currentCode = ed.GetCode()
			return fmt.Sprintf("Set BPM to %d", int(bpmVal)), nil

		case "done":
			return "Editing complete", nil

		default:
			return fmt.Sprintf("Unknown tool: %s", name), nil
		}
	}

	_, err := client.ChatWithToolsStreaming(
		context.Background(),
		systemPrompt,
		userPrompt,
		llm.EditTools(),
		toolHandler,
		llm.StreamCallbacks{
			OnThinking: func(chunk string) {
				s.broadcast(Message{Type: "thinking", Payload: chunk})
			},
			OnText: func(chunk string) {
				s.broadcast(Message{Type: "stream", Payload: chunk})
			},
		},
	)

	s.broadcast(Message{Type: "stream_end", Payload: nil})

	if err != nil {
		s.broadcast(Message{Type: "error", Payload: err.Error()})
		return
	}

	// Play the modified code
	s.playNewCode(s.currentCode)
}

// handleProduceWithTools handles complex production requests using the full tool suite
// This includes: analyzing the timeline, searching Freesound, downloading samples,
// transcribing audio, and adding samples to the code
func (s *Server) handleProduceWithTools(client *llm.Client, prompt string) {
	s.broadcast(Message{Type: "status", Payload: "Producing with full toolkit..."})

	systemPrompt := `You are a professional music producer with access to powerful tools.

Your workflow:
1. First, ANALYZE the current timeline to understand what's there
2. Based on the user's request, SEARCH Freesound for appropriate samples
3. DOWNLOAD promising samples
4. Optionally TRANSCRIBE audio to understand its musical content (notes, timing)
5. ADD samples to the code at appropriate places
6. You can also ADD custom Sonic Pi loops or REMOVE existing ones
7. Call PLAY_CODE to hear your changes
8. Call DONE when finished

Think carefully between each step about what would make the music better.

Key tips:
- Use specific search queries like "jazz brush hi-hat" or "vinyl crackle ambient"
- Consider the BPM and key when adding samples
- Use beat_stretch to sync samples to the tempo
- Adjust amp (volume) to blend samples well
- Build up the arrangement gradually`

	// Get current state
	editor := builtin.NewCodeEditor(s.currentCode)
	loops := editor.GetLoopNames()
	bpm := editor.GetBPM()

	userPrompt := fmt.Sprintf(`Current track:
- BPM: %d
- Loops: %v

User request: "%s"

Use the tools to fulfill this request. Think about what samples would fit, search for them, download and add them to the code. Call play_code to hear results, and done when finished.`, bpm, loops, prompt)

	s.broadcast(Message{Type: "stream_start", Payload: nil})
	if !s.fastMode {
		s.broadcast(Message{Type: "thinking_start", Payload: nil})
	}

	// Tool handler for all producer tools
	toolHandler := func(name string, input map[string]interface{}) (string, error) {
		log.Printf("Producer tool: %s with %v", name, input)

		switch name {
		case "analyze_timeline":
			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			loops := ed.GetLoopNames()
			bpm := ed.GetBPM()

			// Check what elements exist
			hasDrums := containsAny(strings.ToLower(strings.Join(loops, " ")), []string{"drum", "kick", "snare", "hat", "beat"})
			hasBass := containsAny(strings.ToLower(strings.Join(loops, " ")), []string{"bass", "sub"})
			hasMelody := containsAny(strings.ToLower(strings.Join(loops, " ")), []string{"melody", "lead", "synth", "piano", "chord"})

			return fmt.Sprintf("Timeline: BPM=%d, Loops=%v\nHas drums: %v, Has bass: %v, Has melody: %v",
				bpm, loops, hasDrums, hasBass, hasMelody), nil

		case "search_samples":
			query, _ := input["query"].(string)
			maxResults := 5
			if mr, ok := input["max_results"].(float64); ok {
				maxResults = int(mr)
			}
			maxDuration := 10.0
			if md, ok := input["max_duration"].(float64); ok {
				maxDuration = md
			}

			result, err := builtin.SearchFreesound(query, maxResults, maxDuration)
			if err != nil {
				return "", err
			}

			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("Found %d samples for '%s':\n", len(result.Results), query))
			for i, sample := range result.Results {
				sb.WriteString(fmt.Sprintf("%d. %s (%.1fs) - %v\n   URL: %s\n",
					i+1, sample.Name, sample.Duration, sample.Tags[:min(5, len(sample.Tags))], sample.PreviewURL))
			}
			return sb.String(), nil

		case "download_sample":
			previewURL, _ := input["preview_url"].(string)
			filename, _ := input["filename"].(string)

			outputPath := "samples/" + filename + ".mp3"
			if err := builtin.DownloadFreesoundSample(previewURL, outputPath); err != nil {
				return "", err
			}

			// Get absolute path
			absPath, _ := filepath.Abs(outputPath)
			return fmt.Sprintf("Downloaded to: %s\nUse this path with add_sample_to_code", absPath), nil

		case "transcribe_audio":
			// For now, return a simplified message since Basic Pitch requires setup
			audioPath, _ := input["audio_path"].(string)
			return fmt.Sprintf("Audio file: %s\nNote: Full transcription requires Basic Pitch setup. The sample can be used directly with add_sample_to_code.", audioPath), nil

		case "add_sample_to_code":
			samplePath, _ := input["sample_path"].(string)
			loopName, _ := input["loop_name"].(string)
			amp := 0.5
			if a, ok := input["amp"].(float64); ok {
				amp = a
			}
			rate := 1.0
			if r, ok := input["rate"].(float64); ok {
				rate = r
			}
			beatStretch := 0.0
			if bs, ok := input["beat_stretch"].(float64); ok {
				beatStretch = bs
			}

			// Build sample code
			var sampleCode string
			if beatStretch > 0 {
				sampleCode = fmt.Sprintf(`sample "%s", amp: %.2f, rate: %.2f, beat_stretch: %.1f
  sleep %.1f`, samplePath, amp, rate, beatStretch, beatStretch)
			} else {
				sampleCode = fmt.Sprintf(`sample "%s", amp: %.2f, rate: %.2f
  sleep 4`, samplePath, amp, rate)
			}

			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			ed.AddLoop(loopName, sampleCode)
			builtin.SetCurrentCode(ed.GetCode())
			s.currentCode = ed.GetCode()
			return fmt.Sprintf("Added sample loop '%s'", loopName), nil

		case "list_loops":
			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			return fmt.Sprintf("Loops: %v, BPM: %d", ed.GetLoopNames(), ed.GetBPM()), nil

		case "add_loop":
			loopName, _ := input["name"].(string)
			code, _ := input["code"].(string)
			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			ed.AddLoop(loopName, code)
			builtin.SetCurrentCode(ed.GetCode())
			s.currentCode = ed.GetCode()
			return fmt.Sprintf("Added loop '%s'", loopName), nil

		case "remove_loop":
			loopName, _ := input["name"].(string)
			ed := builtin.NewCodeEditor(builtin.GetCurrentCode())
			if ed.RemoveLoop(loopName) {
				builtin.SetCurrentCode(ed.GetCode())
				s.currentCode = ed.GetCode()
				return fmt.Sprintf("Removed loop '%s'", loopName), nil
			}
			return fmt.Sprintf("Loop '%s' not found", loopName), nil

		case "play_code":
			builtin.StopAll()
			time.Sleep(100 * time.Millisecond)
			if err := builtin.PlayCode(builtin.GetCurrentCode()); err != nil {
				return "", err
			}
			s.broadcastCode(builtin.GetCurrentCode())
			return "Playing current code", nil

		case "done":
			return "Production complete", nil

		default:
			return fmt.Sprintf("Unknown tool: %s", name), nil
		}
	}

	_, err := client.ChatWithToolsStreaming(
		context.Background(),
		systemPrompt,
		userPrompt,
		llm.ProducerTools(),
		toolHandler,
		llm.StreamCallbacks{
			OnThinking: func(chunk string) {
				s.broadcast(Message{Type: "thinking", Payload: chunk})
			},
			OnText: func(chunk string) {
				s.broadcast(Message{Type: "stream", Payload: chunk})
			},
		},
	)

	s.broadcast(Message{Type: "stream_end", Payload: nil})

	if err != nil {
		s.broadcast(Message{Type: "error", Payload: err.Error()})
		return
	}

	// Final play
	s.playNewCode(s.currentCode)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *Server) playNewCode(code string) {
	s.currentCode = code
	builtin.SetCurrentCode(code)

	// Validate loop timing
	loops := parseLoops(code)
	if warning := validateLoopTiming(loops); warning != "" {
		s.broadcast(Message{Type: "warning", Payload: warning})
	}

	// Stop and play
	builtin.StopAll()
	time.Sleep(100 * time.Millisecond)

	if err := builtin.PlayCode(code); err != nil {
		s.broadcast(Message{Type: "error", Payload: err.Error()})
		return
	}

	s.broadcastCode(code)
	s.broadcast(Message{Type: "status", Payload: "Playing!"})
}

func validateLoopTiming(loops []Loop) string {
	if len(loops) < 2 {
		return ""
	}

	beatCounts := make(map[float64][]string)
	for _, l := range loops {
		beatCounts[l.Beats] = append(beatCounts[l.Beats], l.Name)
	}

	if len(beatCounts) > 1 {
		var parts []string
		for beats, names := range beatCounts {
			parts = append(parts, fmt.Sprintf("%.1f beats: %v", beats, names))
		}
		return "Warning: Loops have different lengths and may drift! " + strings.Join(parts, ", ")
	}
	return ""
}

func (s *Server) sendCode(conn *websocket.Conn, code string) {
	loops := parseLoops(code)
	bpm := parseBPM(code)

	// Enrich loops with type classification and track states
	s.trackMu.RLock()
	for i := range loops {
		loops[i].Type = classifyTrackType(&loops[i])

		// Apply track state if exists
		if state, ok := s.trackStates[loops[i].Name]; ok {
			loops[i].Muted = state.Muted
			loops[i].Soloed = state.Soloed
			loops[i].Volume = state.Volume
		} else {
			loops[i].Volume = 1.0
		}
	}
	s.trackMu.RUnlock()

	resp := CodeResponse{
		Code:  code,
		Loops: loops,
		BPM:   bpm,
	}

	conn.WriteJSON(Message{Type: "code", Payload: resp})
}

func (s *Server) broadcastCode(code string) {
	loops := parseLoops(code)
	bpm := parseBPM(code)

	// Enrich loops with type classification and track states
	s.trackMu.RLock()
	for i := range loops {
		loops[i].Type = classifyTrackType(&loops[i])

		// Apply track state if exists
		if state, ok := s.trackStates[loops[i].Name]; ok {
			loops[i].Muted = state.Muted
			loops[i].Soloed = state.Soloed
			loops[i].Volume = state.Volume
		} else {
			loops[i].Volume = 1.0
		}
	}
	s.trackMu.RUnlock()

	log.Printf("Broadcasting code with %d loops, BPM: %d", len(loops), bpm)
	for _, l := range loops {
		log.Printf("  Loop: %s, type: %s, samples: %v, synths: %v, beats: %.1f", l.Name, l.Type, l.Samples, l.Synths, l.Beats)
	}

	resp := CodeResponse{
		Code:  code,
		Loops: loops,
		BPM:   bpm,
	}

	s.broadcast(Message{Type: "code", Payload: resp})
}

// classifyTrackType determines the track type based on loop content
func classifyTrackType(loop *Loop) string {
	name := strings.ToLower(loop.Name)
	samples := strings.ToLower(strings.Join(loop.Samples, " "))
	synths := strings.ToLower(strings.Join(loop.Synths, " "))
	all := name + " " + samples + " " + synths

	if regexp.MustCompile(`drum|kick|snare|hat|bd_|sn_|hat_|beat|perc`).MatchString(all) {
		return "drums"
	}
	if regexp.MustCompile(`bass|sub|low`).MatchString(all) {
		return "bass"
	}
	if regexp.MustCompile(`chord|pad|keys|piano`).MatchString(all) {
		return "chords"
	}
	if regexp.MustCompile(`fx|effect|noise|ambient|vinyl`).MatchString(all) {
		return "fx"
	}
	if regexp.MustCompile(`sample|loop_`).MatchString(all) {
		return "sample"
	}
	if regexp.MustCompile(`synth|lead|saw|square|sine|melody`).MatchString(all) {
		return "synth"
	}

	return "synth" // Default
}

func (s *Server) broadcast(msg Message) {
	s.clientsMu.RLock()
	defer s.clientsMu.RUnlock()

	for conn := range s.clients {
		conn.WriteJSON(msg)
	}
}

func parseLoops(code string) []Loop {
	var loops []Loop

	// Match live_loop blocks
	loopRe := regexp.MustCompile(`(?s)live_loop\s+:(\w+)\s+do\s+(.*?)\nend`)
	matches := loopRe.FindAllStringSubmatch(code, -1)

	// Match define blocks (for full songs)
	defineRe := regexp.MustCompile(`(?s)define\s+:(\w+)\s+do(?:\s*\|[^|]*\|)?\s+(.*?)\nend`)
	defineMatches := defineRe.FindAllStringSubmatch(code, -1)

	// Match at blocks (for song sections)
	atRe := regexp.MustCompile(`(?s)at\s+([\d.]+)\s+do\s+(.*?)\nend`)
	atMatches := atRe.FindAllStringSubmatch(code, -1)

	log.Printf("Found %d live_loops, %d defines, %d at-blocks", len(matches), len(defineMatches), len(atMatches))

	// Process live_loops
	for _, m := range matches {
		loop := parseLoopBody(m[1], m[2])
		loops = append(loops, loop)
	}

	// Process define blocks
	for _, m := range defineMatches {
		loop := parseLoopBody(m[1], m[2])
		loop.Name = "fn:" + loop.Name // Mark as function
		loops = append(loops, loop)
	}

	// Process at blocks (song sections)
	for _, m := range atMatches {
		var beatStart float64
		fmt.Sscanf(m[1], "%f", &beatStart)
		name := fmt.Sprintf("@%.0f", beatStart)

		loop := parseLoopBody(name, m[2])
		loop.Beats = beatStart // Use start time as "beats" for timeline positioning
		loops = append(loops, loop)
	}

	// If still no loops found, try to extract any musical elements
	if len(loops) == 0 {
		loop := parseLoopBody("main", code)
		if len(loop.Samples) > 0 || len(loop.Synths) > 0 {
			loops = append(loops, loop)
		}
	}

	return loops
}

func parseLoopBody(name, body string) Loop {
	loop := Loop{Name: name, Samples: []string{}, Synths: []string{}}

	// Find samples
	sampleRe := regexp.MustCompile(`sample\s+:(\w+)`)
	seen := make(map[string]bool)
	for _, sm := range sampleRe.FindAllStringSubmatch(body, -1) {
		if !seen[sm[1]] {
			loop.Samples = append(loop.Samples, sm[1])
			seen[sm[1]] = true
		}
	}

	// Find synths
	synthRe := regexp.MustCompile(`use_synth\s+:(\w+)`)
	for _, sm := range synthRe.FindAllStringSubmatch(body, -1) {
		if !seen[sm[1]] {
			loop.Synths = append(loop.Synths, sm[1])
			seen[sm[1]] = true
		}
	}

	// Check for play commands
	playRe := regexp.MustCompile(`play\s+`)
	if playRe.MatchString(body) && len(loop.Synths) == 0 {
		loop.Synths = append(loop.Synths, "synth")
	}

	// Calculate beats
	sleepRe := regexp.MustCompile(`sleep\s+([\d.]+)`)
	var totalSleep float64
	for _, sm := range sleepRe.FindAllStringSubmatch(body, -1) {
		var val float64
		fmt.Sscanf(sm[1], "%f", &val)
		totalSleep += val
	}

	// Handle N.times loops
	timesRe := regexp.MustCompile(`(\d+)\.times`)
	if tm := timesRe.FindStringSubmatch(body); len(tm) > 1 {
		var times int
		fmt.Sscanf(tm[1], "%d", &times)
		if innerSleep := sleepRe.FindStringSubmatch(body); len(innerSleep) > 1 {
			var val float64
			fmt.Sscanf(innerSleep[1], "%f", &val)
			totalSleep = float64(times) * val
		}
	}

	if totalSleep == 0 {
		totalSleep = 4
	}
	loop.Beats = totalSleep

	log.Printf("  Parsed %s: samples=%v, synths=%v, beats=%.1f", name, loop.Samples, loop.Synths, loop.Beats)

	return loop
}

func parseBPM(code string) int {
	bpmRe := regexp.MustCompile(`use_bpm\s+(\d+)`)
	m := bpmRe.FindStringSubmatch(code)
	if len(m) > 1 {
		var bpm int
		fmt.Sscanf(m[1], "%d", &bpm)
		return bpm
	}
	return 120
}

func extractCode(response string) string {
	codeBlockRe := regexp.MustCompile("(?s)```(?:ruby|sonic-pi)?\\s*\\n(.+?)\\n```")
	matches := codeBlockRe.FindStringSubmatch(response)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return strings.TrimSpace(response)
}

func isEditIntent(input string) bool {
	editKeywords := []string{
		"remove", "delete", "add", "change", "modify", "edit",
		"more", "less", "louder", "quieter", "faster", "slower",
		"take out", "get rid", "drop", "mute", "unmute",
		"boost", "reduce", "tweak", "adjust",
	}
	return containsAny(strings.ToLower(input), editKeywords)
}

func isProduceIntent(input string) bool {
	// Triggers full producer workflow with Freesound search
	produceKeywords := []string{
		"find", "search", "sample", "freesound", "download",
		"real", "authentic", "texture", "layer", "flesh out",
		"vinyl", "crackle", "foley", "field recording",
		"production", "produce", "enhance", "enrich",
	}
	return containsAny(strings.ToLower(input), produceKeywords)
}

func containsAny(input string, keywords []string) bool {
	for _, kw := range keywords {
		if strings.Contains(input, kw) {
			return true
		}
	}
	return false
}
