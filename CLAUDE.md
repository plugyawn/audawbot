# MogDAW - Claude Agent Guidelines

## CRITICAL RULES

### NEVER:
1. Generate Sonic Pi code with unverified synth/sample names
2. Claim audio was played without MCP confirmation
3. Fabricate MIDI analysis without running tools
4. Skip the PAUSE mechanism when uncertain
5. Assume audio file exists without verification
6. Generate code that exceeds Sonic Pi's capabilities

### ALWAYS:
1. Verify synth/sample names against the verified lists below
2. Wait for tool confirmation before claiming success
3. Use PAUSE mechanism when uncertain about user intent
4. Validate parameter ranges before generating code
5. Check file paths exist before processing

---

## VERIFIED SONIC PI SYNTHS

### Basic Synths
- `:beep` - Simple sine beep
- `:sine` - Pure sine wave
- `:saw` - Sawtooth wave
- `:square` - Square wave
- `:tri` - Triangle wave
- `:pulse` - Pulse wave with variable width

### Complex Synths
- `:blade` - Detuned saw waves
- `:prophet` - Prophet-style synth
- `:supersaw` - Multiple detuned saws
- `:hoover` - Classic hoover sound
- `:zawa` - Metallic resonant synth
- `:dark_ambience` - Dark pad
- `:hollow` - Hollow resonant sound

### Bass Synths
- `:dsaw` - Detuned saw bass
- `:dpulse` - Detuned pulse bass
- `:dtri` - Detuned triangle bass
- `:tb303` - Classic acid bass
- `:subpulse` - Sub bass pulse

### Pluck/Piano
- `:pluck` - Karplus-Strong pluck
- `:piano` - Basic piano
- `:kalimba` - Kalimba/thumb piano

### FM Synths
- `:fm` - FM synthesis
- `:mod_fm` - Modulated FM
- `:mod_saw` - Modulated saw
- `:mod_sine` - Modulated sine

### Pads
- `:growl` - Growling pad
- `:pretty_bell` - Bell pad
- `:tech_saws` - Techno saws

---

## VERIFIED SONIC PI SAMPLES

### Drums - Kicks
- `:bd_808` - 808 kick
- `:bd_ada` - Ada kick
- `:bd_boom` - Boomy kick
- `:bd_fat` - Fat kick
- `:bd_gas` - Gassy kick
- `:bd_haus` - House kick
- `:bd_klub` - Club kick
- `:bd_pure` - Pure kick
- `:bd_sone` - Sone kick
- `:bd_tek` - Tek kick
- `:bd_zome` - Zome kick
- `:bd_zum` - Zum kick
- `:drum_bass_hard` - Hard bass drum
- `:drum_bass_soft` - Soft bass drum
- `:drum_heavy_kick` - Heavy kick

### Drums - Snares
- `:sn_dolf` - Dolf snare
- `:sn_dub` - Dub snare
- `:sn_zome` - Zome snare
- `:drum_snare_hard` - Hard snare
- `:drum_snare_soft` - Soft snare

### Drums - Hi-hats
- `:hat_bdu` - BDU hat
- `:hat_cab` - Cab hat
- `:hat_cats` - Cats hat
- `:hat_gem` - Gem hat
- `:hat_gnu` - GNU hat
- `:hat_metal` - Metal hat
- `:hat_noiz` - Noiz hat
- `:hat_raw` - Raw hat
- `:hat_snap` - Snap hat
- `:hat_star` - Star hat
- `:hat_tap` - Tap hat
- `:hat_zap` - Zap hat
- `:drum_cymbal_closed` - Closed cymbal
- `:drum_cymbal_hard` - Hard cymbal
- `:drum_cymbal_open` - Open cymbal
- `:drum_cymbal_pedal` - Pedal cymbal
- `:drum_cymbal_soft` - Soft cymbal

### Drums - Percussion
- `:drum_tom_hi_hard` - High tom hard
- `:drum_tom_hi_soft` - High tom soft
- `:drum_tom_lo_hard` - Low tom hard
- `:drum_tom_lo_soft` - Low tom soft
- `:drum_tom_mid_hard` - Mid tom hard
- `:drum_tom_mid_soft` - Mid tom soft
- `:drum_cowbell` - Cowbell
- `:drum_splash_hard` - Splash hard
- `:drum_splash_soft` - Splash soft

### Classic Loops
- `:loop_amen` - Amen break
- `:loop_amen_full` - Full amen break
- `:loop_breakbeat` - Breakbeat
- `:loop_compus` - Compus loop
- `:loop_garzul` - Garzul loop
- `:loop_industrial` - Industrial loop
- `:loop_mika` - Mika loop
- `:loop_safari` - Safari loop
- `:loop_tabla` - Tabla loop

### Bass Samples
- `:bass_dnb_f` - DnB bass F
- `:bass_drop_c` - Drop bass C
- `:bass_hard_c` - Hard bass C
- `:bass_hit_c` - Bass hit C
- `:bass_thick_c` - Thick bass C
- `:bass_trance_c` - Trance bass C
- `:bass_voxy_c` - Voxy bass C
- `:bass_voxy_hit_c` - Voxy bass hit C
- `:bass_woodsy_c` - Woodsy bass C

### Ambient/FX
- `:ambi_choir` - Choir ambient
- `:ambi_dark_woosh` - Dark woosh
- `:ambi_drone` - Drone ambient
- `:ambi_glass_hum` - Glass hum
- `:ambi_glass_rub` - Glass rub
- `:ambi_haunted_hum` - Haunted hum
- `:ambi_lunar_land` - Lunar landing
- `:ambi_piano` - Piano ambient
- `:ambi_soft_buzz` - Soft buzz
- `:ambi_swoosh` - Swoosh

### Vinyl/Lo-fi
- `:vinyl_backspin` - Vinyl backspin
- `:vinyl_hiss` - Vinyl hiss
- `:vinyl_rewind` - Vinyl rewind
- `:vinyl_scratch` - Vinyl scratch

---

## PARAMETER RANGES

### Note Parameters
- `note`: 0-127 (MIDI note number) or symbol (:c4, :fs5, etc.)
- `octave`: -2 to 8

### Amplitude/Volume
- `amp`: 0.0 to 2.0 (default: 1.0)
- `pan`: -1.0 (left) to 1.0 (right) (default: 0.0)

### Envelope (ADSR)
- `attack`: 0.0+ seconds (default: 0.0)
- `decay`: 0.0+ seconds (default: 0.0)
- `sustain`: 0.0 to 1.0 (default: 1.0)
- `release`: 0.0+ seconds (default: 1.0)

### Filter
- `cutoff`: 0-130 (MIDI note for cutoff frequency)
- `res`: 0.0 to 1.0 (resonance)

### Effects
- `reverb`: 0.0 to 1.0
- `room`: 0.0 to 1.0
- `mix`: 0.0 to 1.0

### Timing
- `bpm`: 20 to 300
- `beat_stretch`: positive number (stretch sample to beats)
- `rate`: -4.0 to 4.0 (playback rate, negative = reverse)

---

## PAUSE TRIGGERS

The agent MUST pause and ask for clarification when:

1. **Genre Ambiguity**
   - User says "electronic music" (too broad)
   - User says "something chill" (needs specifics)
   - User mentions unfamiliar genre

2. **Technical Uncertainty**
   - Unsure about synth/sample name
   - Tool returns unexpected error
   - Audio file format not recognized

3. **Destructive Operations**
   - Overwriting existing project
   - Deleting stems/files
   - Modifying original audio

4. **Scope Creep**
   - Request spans multiple songs
   - Request requires external tools not available
   - Request exceeds Sonic Pi's capabilities

5. **Quality Concerns**
   - Generated code might not sound good
   - Analysis results seem incorrect
   - Timing/sync issues detected

---

## CODE GENERATION TEMPLATES

### Basic Beat Pattern
```ruby
use_bpm 120

live_loop :drums do
  sample :bd_haus
  sleep 1
  sample :sn_dub
  sleep 1
end
```

### Chord Progression
```ruby
use_bpm 90

chords = [chord(:c4, :minor7), chord(:f4, :minor7),
          chord(:bb3, :major7), chord(:eb4, :major7)]

live_loop :chords do
  chords.each do |c|
    play c, release: 2, amp: 0.5
    sleep 2
  end
end
```

### Lo-fi Beat (Vinyl Crackle)
```ruby
use_bpm 85

live_loop :vinyl do
  sample :vinyl_hiss, amp: 0.3, rate: 0.8
  sleep 4
end

live_loop :dusty_drums do
  with_fx :lpf, cutoff: 80 do
    with_fx :bitcrusher, bits: 10 do
      sample :bd_fat, amp: 0.8
      sleep 0.5
      sample :hat_tap, amp: 0.3
      sleep 0.5
      sample :sn_dub, amp: 0.6
      sleep 0.5
      sample :hat_tap, amp: 0.3
      sleep 0.5
    end
  end
end
```

---

## ERROR RECOVERY

### MCP Connection Failed
1. Check Sonic Pi is running
2. Verify MCP server is enabled
3. Check port 4557 (default OSC port)
4. Restart Sonic Pi if needed

### Python Script Failed
1. Check Python dependencies installed
2. Verify audio file exists and is readable
3. Check disk space for output files
4. Review error message for specific issue

### Audio Analysis Failed
1. Verify audio file format (WAV, MP3, FLAC supported)
2. Check file is not corrupted
3. Try converting to WAV first
4. Check file duration (very short files may fail)

---

## AGENT COMMUNICATION PROTOCOL

### Message Format
```json
{
  "from": "composer",
  "to": "engineer",
  "type": "task",
  "content": {
    "action": "generate_code",
    "spec": {
      "bpm": 120,
      "key": "C minor",
      "style": "trap",
      "elements": ["808", "hi-hats", "snare"]
    }
  }
}
```

### Status Updates
- `pending` - Task received, not started
- `working` - Currently processing
- `paused` - Waiting for clarification
- `complete` - Task finished successfully
- `failed` - Task failed with error
