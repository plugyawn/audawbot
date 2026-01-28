#!/usr/bin/env python3
"""
Stem separator for MogDAW using Demucs v4.

Separates audio files into individual stems:
- drums
- bass
- vocals
- other (instruments)
"""

import argparse
import json
import os
import sys
from pathlib import Path


def separate_stems(input_path: str, output_dir: str, model: str = "htdemucs") -> dict:
    """
    Separate an audio file into stems using Demucs.

    Args:
        input_path: Path to the input audio file
        output_dir: Directory to save the separated stems
        model: Demucs model to use (htdemucs, htdemucs_ft, htdemucs_6s)

    Returns:
        Dictionary with paths to the separated stems
    """
    try:
        import demucs.separate
        import torch
    except ImportError:
        return {
            "error": "Demucs not installed. Run: pip install demucs"
        }

    input_path = Path(input_path)
    output_dir = Path(output_dir)

    if not input_path.exists():
        return {"error": f"Input file not found: {input_path}"}

    # Create output directory
    output_dir.mkdir(parents=True, exist_ok=True)

    # Get base name for output files
    base_name = input_path.stem

    try:
        # Run Demucs separation
        demucs.separate.main([
            "--name", model,
            "--out", str(output_dir),
            str(input_path)
        ])

        # Demucs outputs to a subdirectory
        stems_dir = output_dir / model / base_name

        # Expected stem files
        stems = {
            "drums": str(stems_dir / "drums.wav"),
            "bass": str(stems_dir / "bass.wav"),
            "vocals": str(stems_dir / "vocals.wav"),
            "other": str(stems_dir / "other.wav"),
        }

        # Verify files exist
        for stem_name, stem_path in stems.items():
            if not Path(stem_path).exists():
                return {"error": f"Expected stem file not found: {stem_path}"}

        return stems

    except Exception as e:
        return {"error": f"Separation failed: {str(e)}"}


def main():
    parser = argparse.ArgumentParser(description="Separate audio into stems using Demucs")
    parser.add_argument("--input", "-i", required=True, help="Input audio file")
    parser.add_argument("--output", "-o", required=True, help="Output directory")
    parser.add_argument(
        "--model", "-m",
        default="htdemucs",
        choices=["htdemucs", "htdemucs_ft", "htdemucs_6s", "mdx_extra"],
        help="Demucs model to use"
    )

    args = parser.parse_args()

    result = separate_stems(args.input, args.output, args.model)

    # Output JSON result
    print(json.dumps(result, indent=2))

    # Exit with error code if failed
    if "error" in result:
        sys.exit(1)


if __name__ == "__main__":
    main()
