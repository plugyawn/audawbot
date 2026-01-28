# MogDAW

AI-powered terminal music production system with multi-agent orchestration.

```
╔═══════════════════════════════════════════════════════════════════╗
║  MOGDAW v0.1.0                    [PM][CO][EN][MX][UX]   BPM:120  ║
╠═══════════════════════════════════════════════════════════════════╣
║ ┌─ TIMELINE ─────────────────────────────────────────────────────┐║
║ │ 0:00    0:30    1:00    1:30    2:00    2:30    3:00          │║
║ │ ▁▂▃▄▅▆▇█▇▆▅▄▃▂▁▁▂▃▄▅▆▇█▇▆▅▄▃▂▁▁▂▃▄▅▆▇█▇▆▅▄▃▂▁▁▂▃▄▅▆▇█▇▆▅▄▃▂▁ │║
║ └────────────────────────────────────────────────────────────────┘║
║ ┌─ CHAT ─────────────────────────────────────────────────────────┐║
║ │ [PM] Understood. Creating an 808 trap beat at 140 BPM.         │║
║ │ [CO] Planning: 4-bar intro, 8-bar verse pattern...             │║
║ │ [EN] Generating Sonic Pi code for drum pattern...              │║
║ └────────────────────────────────────────────────────────────────┘║
║ > make a lofi hip hop beat with vinyl crackle                     ║
╚═══════════════════════════════════════════════════════════════════╝
```

## Features

- **Natural Language Music Creation**: Describe what you want, let AI create it
- **Multi-Agent System**: Specialized agents for different aspects of music production
- **Sonic Pi Integration**: Real-time code generation and playback via MCP
- **Stem Separation**: AI-powered audio separation using Demucs
- **MIDI Transcription**: Convert audio to MIDI using Basic Pitch
- **Audio Analysis**: Automatic BPM, key, and structure detection

## Architecture

MogDAW uses a multi-agent system where specialized agents collaborate:

| Agent | Role |
|-------|------|
| **PM** (Product Manager) | Interprets user intent, delegates tasks |
| **CO** (Composer) | Music theory, chord progressions, song structure |
| **EN** (Engineer) | Sonic Pi code generation, sample selection |
| **MX** (Mixer) | Stem separation, effects, mastering |
| **UX** | Interface decisions, user feedback |

## Installation

### Prerequisites

- Go 1.22+
- Python 3.10+
- [Sonic Pi](https://sonic-pi.net/) with MCP server enabled
- Anthropic API key

### Setup

```bash
# Clone the repository
git clone https://github.com/progyan/mogdaw
cd mogdaw

# Install Go dependencies
make deps

# Install Python dependencies
make python-deps

# Build
make build
```

### Environment Variables

```bash
export ANTHROPIC_API_KEY="your-api-key"
export FREESOUND_API_KEY="your-freesound-key"  # Optional
```

## Usage

```bash
# Start MogDAW
./build/mogdaw

# With debug mode
./build/mogdaw --debug
```

### Example Commands

```
> make a lofi hip hop beat with vinyl crackle
> create a trap beat at 140 BPM
> separate stems from song.mp3
> add reverb to the vocals
> analyze the key and BPM of this track
```

### Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `Enter` | Send input to agents |
| `Ctrl+C` | Quit MogDAW |
| `Tab` | Cycle through panels |
| `↑/↓` | Scroll chat history |

## Project Structure

```
mogdaw/
├── cmd/mogdaw/main.go           # Entry point
├── internal/
│   ├── agents/                  # Multi-agent system
│   ├── bus/                     # Event system
│   ├── llm/                     # Claude integration
│   ├── session/                 # State management
│   ├── tools/                   # Tool system
│   └── tui/                     # Terminal UI
├── scripts/python/              # Audio processing
├── CLAUDE.md                    # Anti-hallucination guidelines
├── go.mod
└── Makefile
```

## Audio Pipeline

```
Input: song.mp3
        │
        ▼
┌───────────────────────┐
│   STEM SEPARATION     │
│   (Demucs v4)         │
└───────────────────────┘
        │
   ┌────┼────┬────┐
   │    │    │    │
   ▼    ▼    ▼    ▼
 Drums Bass Vox Other
   │    │    │    │
   └────┴────┴────┘
        │
        ▼
┌───────────────────────┐
│  MIDI TRANSCRIPTION   │
│  (Basic Pitch)        │
└───────────────────────┘
        │
        ▼
┌───────────────────────┐
│  AUDIO ANALYSIS       │
│  (librosa)            │
│  • BPM                │
│  • Key                │
│  • Sections           │
└───────────────────────┘
        │
        ▼
    Claude AI
```

## Development

```bash
# Run tests
make test

# Lint code
make lint

# Format code
make fmt

# Clean build artifacts
make clean
```

## License

MIT License - see LICENSE file for details.

## Acknowledgments

- [Sonic Pi](https://sonic-pi.net/) - Live coding music synth
- [Demucs](https://github.com/facebookresearch/demucs) - Audio source separation
- [Basic Pitch](https://github.com/spotify/basic-pitch) - MIDI transcription
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [Anthropic Claude](https://www.anthropic.com/) - AI backbone
