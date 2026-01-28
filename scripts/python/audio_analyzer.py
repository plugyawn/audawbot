#!/usr/bin/env python3
"""
Audio analyzer for MogDAW using librosa.

Analyzes audio files to extract:
- BPM (tempo)
- Key and mode
- Time signature
- Section boundaries
- Energy and danceability metrics
"""

import argparse
import json
import sys
from pathlib import Path


def analyze_audio(input_path: str, detailed: bool = False) -> dict:
    """
    Analyze an audio file to extract musical features.

    Args:
        input_path: Path to the input audio file
        detailed: Whether to include detailed section analysis

    Returns:
        Dictionary with analysis results
    """
    try:
        import librosa
        import numpy as np
    except ImportError:
        return {
            "error": "Required libraries not installed. Run: pip install librosa numpy"
        }

    input_path = Path(input_path)

    if not input_path.exists():
        return {"error": f"Input file not found: {input_path}"}

    try:
        # Load audio
        y, sr = librosa.load(str(input_path), sr=None)
        duration = librosa.get_duration(y=y, sr=sr)

        # Tempo (BPM) detection
        tempo, beat_frames = librosa.beat.beat_track(y=y, sr=sr)
        bpm = float(tempo) if isinstance(tempo, (int, float)) else float(tempo[0])

        # Key detection using chroma features
        chroma = librosa.feature.chroma_cqt(y=y, sr=sr)
        key, mode = detect_key(chroma)

        # Time signature estimation (simplified - defaults to 4/4)
        time_signature = estimate_time_signature(beat_frames, sr)

        # Energy analysis
        rms = librosa.feature.rms(y=y)[0]
        energy = float(np.mean(rms))

        # Danceability (based on tempo stability and beat strength)
        onset_env = librosa.onset.onset_strength(y=y, sr=sr)
        danceability = calculate_danceability(onset_env, bpm)

        result = {
            "bpm": round(bpm, 1),
            "key": key,
            "mode": mode,
            "time_signature": time_signature,
            "duration": round(duration, 2),
            "energy": round(energy, 3),
            "danceability": round(danceability, 3)
        }

        # Detailed section analysis
        if detailed:
            sections = analyze_sections(y, sr, beat_frames)
            result["sections"] = sections

        return result

    except Exception as e:
        return {"error": f"Analysis failed: {str(e)}"}


def detect_key(chroma) -> tuple:
    """
    Detect the musical key from chroma features.

    Returns:
        Tuple of (key_name, mode)
    """
    import numpy as np

    # Key profiles (Krumhansl-Kessler)
    major_profile = np.array([6.35, 2.23, 3.48, 2.33, 4.38, 4.09, 2.52, 5.19, 2.39, 3.66, 2.29, 2.88])
    minor_profile = np.array([6.33, 2.68, 3.52, 5.38, 2.60, 3.53, 2.54, 4.75, 3.98, 2.69, 3.34, 3.17])

    # Get average chroma
    chroma_mean = np.mean(chroma, axis=1)

    # Correlate with all possible keys
    key_names = ['C', 'C#', 'D', 'D#', 'E', 'F', 'F#', 'G', 'G#', 'A', 'A#', 'B']

    best_corr = -1
    best_key = 'C'
    best_mode = 'major'

    for i in range(12):
        # Rotate chroma to align with current key
        rotated = np.roll(chroma_mean, -i)

        # Check major
        corr_major = np.corrcoef(rotated, major_profile)[0, 1]
        if corr_major > best_corr:
            best_corr = corr_major
            best_key = key_names[i]
            best_mode = 'major'

        # Check minor
        corr_minor = np.corrcoef(rotated, minor_profile)[0, 1]
        if corr_minor > best_corr:
            best_corr = corr_minor
            best_key = key_names[i]
            best_mode = 'minor'

    return best_key, best_mode


def estimate_time_signature(beat_frames, sr) -> str:
    """
    Estimate time signature from beat frames.

    Returns:
        Time signature string (e.g., "4/4")
    """
    import numpy as np

    if len(beat_frames) < 8:
        return "4/4"  # Default

    # Calculate inter-beat intervals
    beat_times = beat_frames / sr
    intervals = np.diff(beat_times)

    if len(intervals) < 4:
        return "4/4"

    # Check for waltz feel (3/4) by looking at accent patterns
    # This is simplified - full analysis would require more complex methods
    mean_interval = np.mean(intervals)
    std_interval = np.std(intervals)

    # If intervals are very regular, likely 4/4
    if std_interval / mean_interval < 0.1:
        return "4/4"

    return "4/4"  # Default to 4/4


def calculate_danceability(onset_env, bpm) -> float:
    """
    Calculate a danceability score based on onset strength and tempo.

    Returns:
        Danceability score from 0 to 1
    """
    import numpy as np

    # Danceability factors:
    # 1. Tempo in danceable range (100-130 BPM is most danceable)
    tempo_score = 1 - min(abs(bpm - 115) / 50, 1)

    # 2. Onset regularity (consistent beats = more danceable)
    onset_std = np.std(onset_env)
    onset_mean = np.mean(onset_env)
    regularity = 1 - min(onset_std / (onset_mean + 0.001), 1)

    # 3. Beat strength (stronger onsets = more danceable)
    strength = min(onset_mean * 10, 1)

    # Combine factors
    danceability = (tempo_score * 0.3 + regularity * 0.4 + strength * 0.3)

    return float(np.clip(danceability, 0, 1))


def analyze_sections(y, sr, beat_frames) -> list:
    """
    Analyze song sections using structural analysis.

    Returns:
        List of section dictionaries
    """
    import librosa
    import numpy as np

    # Use librosa's segment analysis
    try:
        # Compute self-similarity matrix
        chroma = librosa.feature.chroma_cqt(y=y, sr=sr)
        mfcc = librosa.feature.mfcc(y=y, sr=sr, n_mfcc=13)

        # Recurrence matrix
        R = librosa.segment.recurrence_matrix(chroma, mode='affinity')

        # Find segment boundaries
        bounds = librosa.segment.agglomerative(chroma, 8)
        bound_times = librosa.frames_to_time(bounds, sr=sr)

        # Label sections based on position and characteristics
        sections = []
        labels = ['intro', 'verse', 'chorus', 'verse', 'chorus', 'bridge', 'chorus', 'outro']

        for i, (start, end) in enumerate(zip(bound_times[:-1], bound_times[1:])):
            label = labels[i] if i < len(labels) else f'section_{i}'

            # Calculate section energy
            start_sample = int(start * sr)
            end_sample = int(end * sr)
            section_y = y[start_sample:end_sample]
            rms = librosa.feature.rms(y=section_y)
            energy = float(np.mean(rms))

            sections.append({
                "start": round(float(start), 2),
                "end": round(float(end), 2),
                "label": label,
                "energy": round(energy, 3)
            })

        return sections

    except Exception:
        # Return simple sections if analysis fails
        duration = librosa.get_duration(y=y, sr=sr)
        return [
            {"start": 0, "end": duration, "label": "main", "energy": 0.5}
        ]


def main():
    parser = argparse.ArgumentParser(description="Analyze audio file")
    parser.add_argument("--input", "-i", required=True, help="Input audio file")
    parser.add_argument(
        "--detailed", "-d",
        action="store_true",
        help="Include detailed section analysis"
    )

    args = parser.parse_args()

    result = analyze_audio(args.input, args.detailed)

    # Output JSON result
    print(json.dumps(result, indent=2))

    # Exit with error code if failed
    if "error" in result:
        sys.exit(1)


if __name__ == "__main__":
    main()
