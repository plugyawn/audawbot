#!/usr/bin/env python3
"""
Spectrogram generator for MogDAW using librosa.

Generates various spectrogram visualizations:
- Mel spectrogram
- STFT spectrogram
- Chroma features
"""

import argparse
import json
import sys
from pathlib import Path


def generate_spectrogram(
    input_path: str,
    output_path: str,
    spec_type: str = "mel",
    width: int = 1200,
    height: int = 400
) -> dict:
    """
    Generate a spectrogram visualization from an audio file.

    Args:
        input_path: Path to the input audio file
        output_path: Path for the output image
        spec_type: Type of spectrogram ('mel', 'stft', 'chroma')
        width: Output image width in pixels
        height: Output image height in pixels

    Returns:
        Dictionary with spectrogram result info
    """
    try:
        import librosa
        import librosa.display
        import matplotlib.pyplot as plt
        import numpy as np
    except ImportError:
        return {
            "error": "Required libraries not installed. Run: pip install librosa matplotlib numpy"
        }

    input_path = Path(input_path)
    output_path = Path(output_path)

    if not input_path.exists():
        return {"error": f"Input file not found: {input_path}"}

    try:
        # Load audio
        y, sr = librosa.load(str(input_path), sr=None)

        # Create figure with proper sizing
        fig_width = width / 100  # Convert pixels to inches (100 dpi)
        fig_height = height / 100
        fig, ax = plt.subplots(figsize=(fig_width, fig_height))

        # Set dark background for industrial aesthetic
        fig.patch.set_facecolor('#0a0a0a')
        ax.set_facecolor('#0a0a0a')

        # Generate spectrogram based on type
        if spec_type == "mel":
            S = librosa.feature.melspectrogram(y=y, sr=sr, n_mels=128)
            S_dB = librosa.power_to_db(S, ref=np.max)
            img = librosa.display.specshow(
                S_dB, sr=sr, x_axis='time', y_axis='mel',
                ax=ax, cmap='viridis'
            )
            ax.set_title('Mel Spectrogram', color='#e0e0e0')

        elif spec_type == "stft":
            D = librosa.stft(y)
            S_dB = librosa.amplitude_to_db(np.abs(D), ref=np.max)
            img = librosa.display.specshow(
                S_dB, sr=sr, x_axis='time', y_axis='log',
                ax=ax, cmap='magma'
            )
            ax.set_title('STFT Spectrogram', color='#e0e0e0')

        elif spec_type == "chroma":
            chroma = librosa.feature.chroma_stft(y=y, sr=sr)
            img = librosa.display.specshow(
                chroma, sr=sr, x_axis='time', y_axis='chroma',
                ax=ax, cmap='coolwarm'
            )
            ax.set_title('Chromagram', color='#e0e0e0')

        else:
            return {"error": f"Unknown spectrogram type: {spec_type}"}

        # Style axes
        ax.tick_params(colors='#666666')
        ax.xaxis.label.set_color('#666666')
        ax.yaxis.label.set_color('#666666')
        for spine in ax.spines.values():
            spine.set_color('#333333')

        # Add colorbar
        cbar = fig.colorbar(img, ax=ax, format='%+2.0f dB')
        cbar.ax.yaxis.set_tick_params(color='#666666')
        cbar.outline.set_edgecolor('#333333')
        plt.setp(plt.getp(cbar.ax.axes, 'yticklabels'), color='#666666')

        # Save figure
        output_path.parent.mkdir(parents=True, exist_ok=True)
        fig.savefig(
            str(output_path),
            dpi=100,
            facecolor='#0a0a0a',
            edgecolor='none',
            bbox_inches='tight'
        )
        plt.close(fig)

        return {
            "image_path": str(output_path),
            "type": spec_type,
            "width": width,
            "height": height,
            "duration": float(librosa.get_duration(y=y, sr=sr)),
            "sample_rate": sr
        }

    except Exception as e:
        return {"error": f"Spectrogram generation failed: {str(e)}"}


def main():
    parser = argparse.ArgumentParser(description="Generate spectrogram from audio")
    parser.add_argument("--input", "-i", required=True, help="Input audio file")
    parser.add_argument("--output", "-o", required=True, help="Output image path")
    parser.add_argument(
        "--type", "-t",
        default="mel",
        choices=["mel", "stft", "chroma"],
        help="Spectrogram type"
    )
    parser.add_argument("--width", "-W", type=int, default=1200, help="Output width in pixels")
    parser.add_argument("--height", "-H", type=int, default=400, help="Output height in pixels")

    args = parser.parse_args()

    result = generate_spectrogram(
        args.input,
        args.output,
        args.type,
        args.width,
        args.height
    )

    # Output JSON result
    print(json.dumps(result, indent=2))

    # Exit with error code if failed
    if "error" in result:
        sys.exit(1)


if __name__ == "__main__":
    main()
