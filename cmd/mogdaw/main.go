// MogDAW - AI-powered terminal music production system
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/progyan/mogdaw/internal/tui"
)

// Version is set at build time
var Version = "0.1.0"

func main() {
	// Check for version flag
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Printf("MogDAW v%s\n", Version)
		os.Exit(0)
	}

	// Check for help flag
	if len(os.Args) > 1 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		printHelp()
		os.Exit(0)
	}

	// Create and run the TUI
	model := tui.New()
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running MogDAW: %v\n", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println(`MogDAW - AI-powered terminal music production system

USAGE:
    mogdaw [OPTIONS]

OPTIONS:
    -h, --help      Show this help message
    -v, --version   Show version information
    --debug         Enable debug mode

KEYBOARD SHORTCUTS:
    Enter           Send input to agents
    Ctrl+C, Esc     Quit MogDAW
    Tab             Cycle through panels
    ↑/↓             Scroll chat history

EXAMPLE COMMANDS:
    "make a lofi hip hop beat with vinyl crackle"
    "create a trap beat at 140 BPM"
    "stop"              Stop Sonic Pi playback
    "/stop"             Stop Sonic Pi playback

SONIC PI SETUP:
    1. Download Sonic Pi from https://sonic-pi.net/
    2. Launch Sonic Pi (it must be running for audio playback)
    3. MogDAW automatically connects via OSC on port 4560

ENVIRONMENT VARIABLES:
    ANTHROPIC_API_KEY    Required for AI features
    FREESOUND_API_KEY    Optional for sample search

For more information, visit: https://github.com/progyan/mogdaw`)
}
