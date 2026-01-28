#!/usr/bin/env python3
"""
Test suite for MogDAW Python scripts.
"""

import json
import os
import sys
import tempfile
from pathlib import Path
from unittest.mock import MagicMock, patch

import pytest

# Add scripts directory to path
sys.path.insert(0, str(Path(__file__).parent))


class TestAudioAnalyzer:
    """Tests for audio_analyzer.py"""

    def test_detect_key_major(self):
        """Test key detection for major key"""
        from audio_analyzer import detect_key
        import numpy as np

        # Create a simple C major chroma profile
        chroma = np.zeros((12, 100))
        chroma[0, :] = 1.0  # C
        chroma[4, :] = 0.8  # E
        chroma[7, :] = 0.6  # G

        key, mode = detect_key(chroma)

        assert key == 'C'
        assert mode == 'major'

    def test_detect_key_minor(self):
        """Test key detection for minor key"""
        from audio_analyzer import detect_key
        import numpy as np

        # Create a simple A minor chroma profile
        chroma = np.zeros((12, 100))
        chroma[9, :] = 1.0   # A
        chroma[0, :] = 0.8   # C
        chroma[4, :] = 0.6   # E

        key, mode = detect_key(chroma)

        # Should detect A minor or relative major
        assert key in ['A', 'C']

    def test_calculate_danceability(self):
        """Test danceability calculation"""
        from audio_analyzer import calculate_danceability
        import numpy as np

        # Create onset envelope
        onset_env = np.ones(1000) * 0.5

        # Ideal dance tempo
        danceability = calculate_danceability(onset_env, 120)

        assert 0 <= danceability <= 1

    def test_estimate_time_signature(self):
        """Test time signature estimation"""
        from audio_analyzer import estimate_time_signature
        import numpy as np

        # Regular beat frames at 44100 Hz, 120 BPM
        # 120 BPM = 2 beats per second = 22050 samples per beat
        beat_frames = np.arange(0, 220500, 22050)

        time_sig = estimate_time_signature(beat_frames, 44100)

        assert time_sig == "4/4"


class TestStemSeparator:
    """Tests for stem_separator.py"""

    @patch('stem_separator.demucs')
    def test_separate_stems_missing_file(self, mock_demucs):
        """Test error handling for missing input file"""
        from stem_separator import separate_stems

        result = separate_stems("/nonexistent/file.mp3", "/tmp/output")

        assert "error" in result
        assert "not found" in result["error"]

    def test_separate_stems_missing_demucs(self):
        """Test error handling when demucs is not installed"""
        # This test would require mocking the import
        pass


class TestMIDITranscriber:
    """Tests for midi_transcriber.py"""

    def test_transcribe_missing_file(self):
        """Test error handling for missing input file"""
        from midi_transcriber import transcribe_to_midi

        result = transcribe_to_midi("/nonexistent/file.mp3", "/tmp/output.json")

        assert "error" in result
        assert "not found" in result["error"]


class TestSpectrogram:
    """Tests for spectrogram.py"""

    def test_spectrogram_missing_file(self):
        """Test error handling for missing input file"""
        from spectrogram import generate_spectrogram

        result = generate_spectrogram("/nonexistent/file.mp3", "/tmp/output.png")

        assert "error" in result
        assert "not found" in result["error"]

    def test_spectrogram_invalid_type(self):
        """Test error handling for invalid spectrogram type"""
        with tempfile.NamedTemporaryFile(suffix=".wav") as f:
            from spectrogram import generate_spectrogram

            # This would require actual audio data to test properly
            pass


class TestFreesoundClient:
    """Tests for freesound_client.py"""

    def test_search_missing_api_key(self):
        """Test error handling for missing API key"""
        from freesound_client import search_samples

        result = search_samples("drum loop", api_key=None)

        assert "error" in result
        assert "API key" in result["error"]

    @patch('freesound_client.freesound')
    def test_search_success(self, mock_freesound):
        """Test successful search"""
        from freesound_client import search_samples

        # Mock the client
        mock_client = MagicMock()
        mock_freesound.FreesoundClient.return_value = mock_client

        # Mock search results
        mock_sound = MagicMock()
        mock_sound.id = 12345
        mock_sound.name = "Test Sound"
        mock_sound.duration = 2.5
        mock_sound.tags = ["drum", "loop"]
        mock_sound.previews = MagicMock()
        mock_sound.previews.preview_hq_mp3 = "http://example.com/preview.mp3"

        mock_results = [mock_sound]
        mock_client.text_search.return_value = mock_results

        result = search_samples("drum loop", api_key="test_key")

        assert "samples" in result
        assert result["count"] == 1


class TestIntegration:
    """Integration tests (require actual audio files)"""

    @pytest.mark.skipif(
        not os.environ.get("RUN_INTEGRATION_TESTS"),
        reason="Integration tests disabled"
    )
    def test_full_pipeline(self):
        """Test full audio processing pipeline"""
        # Would require actual test audio file
        pass


if __name__ == "__main__":
    pytest.main([__file__, "-v"])
