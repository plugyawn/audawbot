#!/usr/bin/env python3
"""
MIDI transcriber for MogDAW using Basic Pitch.

Transcribes audio files to MIDI notation, outputting either:
- MIDI file (.mid)
- JSON with note data for Claude analysis
"""

import argparse
import json
import sys
from pathlib import Path


def transcribe_to_midi(
    input_path: str,
    output_path: str,
    output_format: str = "json"
) -> dict:
    """
    Transcribe audio to MIDI using Basic Pitch.

    Args:
        input_path: Path to the input audio file
        output_path: Path for the output file
        output_format: Output format ('midi' or 'json')

    Returns:
        Dictionary with transcription results
    """
    try:
        from basic_pitch.inference import predict
        from basic_pitch import ICASSP_2022_MODEL_PATH
        import numpy as np
    except ImportError:
        return {
            "error": "Basic Pitch not installed. Run: pip install basic-pitch"
        }

    input_path = Path(input_path)
    output_path = Path(output_path)

    if not input_path.exists():
        return {"error": f"Input file not found: {input_path}"}

    try:
        # Run Basic Pitch inference
        model_output, midi_data, note_events = predict(str(input_path))

        if output_format == "midi":
            # Save MIDI file
            output_path.parent.mkdir(parents=True, exist_ok=True)
            midi_data.write(str(output_path))

            return {
                "file_path": str(output_path),
                "note_count": len(note_events),
                "duration": float(midi_data.get_end_time())
            }

        else:  # json format
            # Convert note events to JSON-serializable format
            notes = []
            for start_time, end_time, pitch, velocity, _ in note_events:
                notes.append({
                    "pitch": int(pitch),
                    "start": float(start_time),
                    "end": float(end_time),
                    "velocity": int(velocity * 127),  # Basic Pitch uses 0-1
                    "duration": float(end_time - start_time)
                })

            # Sort by start time
            notes.sort(key=lambda x: x["start"])

            result = {
                "notes": notes,
                "note_count": len(notes),
                "duration": float(midi_data.get_end_time()) if notes else 0,
                "file_path": str(output_path)
            }

            # Save JSON file
            output_path.parent.mkdir(parents=True, exist_ok=True)
            with open(output_path, 'w') as f:
                json.dump(result, f, indent=2)

            return result

    except Exception as e:
        return {"error": f"Transcription failed: {str(e)}"}


def main():
    parser = argparse.ArgumentParser(description="Transcribe audio to MIDI using Basic Pitch")
    parser.add_argument("--input", "-i", required=True, help="Input audio file")
    parser.add_argument("--output", "-o", required=True, help="Output file path")
    parser.add_argument(
        "--format", "-f",
        default="json",
        choices=["midi", "json"],
        help="Output format"
    )

    args = parser.parse_args()

    result = transcribe_to_midi(args.input, args.output, args.format)

    # Output JSON result
    print(json.dumps(result, indent=2))

    # Exit with error code if failed
    if "error" in result:
        sys.exit(1)


if __name__ == "__main__":
    main()
