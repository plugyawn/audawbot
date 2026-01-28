#!/usr/bin/env python3
"""
Freesound client for MogDAW.

Searches and downloads royalty-free samples from Freesound.org.
"""

import argparse
import json
import os
import sys
from pathlib import Path


def search_samples(
    query: str,
    api_key: str,
    max_results: int = 5,
    min_duration: float = None,
    max_duration: float = None,
    download: bool = False,
    download_path: str = None
) -> dict:
    """
    Search for samples on Freesound.

    Args:
        query: Search query
        api_key: Freesound API key
        max_results: Maximum number of results
        min_duration: Minimum duration in seconds
        max_duration: Maximum duration in seconds
        download: Whether to download the first result
        download_path: Path to save downloaded sample

    Returns:
        Dictionary with search results
    """
    try:
        import freesound
    except ImportError:
        return {
            "error": "freesound-python not installed. Run: pip install freesound-python"
        }

    if not api_key:
        return {"error": "Freesound API key not provided"}

    try:
        # Initialize client
        client = freesound.FreesoundClient()
        client.set_token(api_key, "token")

        # Build filter string
        filters = []
        if min_duration is not None:
            filters.append(f"duration:[{min_duration} TO *]")
        if max_duration is not None:
            filters.append(f"duration:[* TO {max_duration}]")

        filter_str = " ".join(filters) if filters else None

        # Search
        results = client.text_search(
            query=query,
            filter=filter_str,
            fields="id,name,duration,channels,samplerate,bitdepth,description,tags,previews,license,username",
            page_size=max_results
        )

        # Process results
        samples = []
        for sound in results:
            sample = {
                "id": sound.id,
                "name": sound.name,
                "duration": sound.duration,
                "channels": getattr(sound, 'channels', 2),
                "samplerate": getattr(sound, 'samplerate', 44100),
                "bitdepth": getattr(sound, 'bitdepth', 16),
                "description": getattr(sound, 'description', '')[:200],
                "tags": list(sound.tags)[:10] if hasattr(sound, 'tags') else [],
                "preview_url": sound.previews.preview_hq_mp3 if hasattr(sound, 'previews') else None,
                "license": getattr(sound, 'license', 'Unknown'),
                "username": getattr(sound, 'username', 'Unknown')
            }
            samples.append(sample)

        result = {
            "query": query,
            "count": len(samples),
            "samples": samples
        }

        # Download first result if requested
        if download and samples:
            if download_path is None:
                download_path = f"./{samples[0]['name']}.mp3"

            downloaded = download_sample(
                samples[0]['id'],
                download_path,
                client
            )
            if downloaded:
                result["downloaded_to"] = download_path

        return result

    except Exception as e:
        return {"error": f"Search failed: {str(e)}"}


def download_sample(sound_id: int, path: str, client) -> bool:
    """
    Download a sample from Freesound.

    Args:
        sound_id: Freesound sound ID
        path: Path to save the file
        client: Freesound client instance

    Returns:
        True if successful, False otherwise
    """
    try:
        sound = client.get_sound(sound_id)
        sound.retrieve_preview(".", path)
        return True
    except Exception:
        return False


def main():
    parser = argparse.ArgumentParser(description="Search Freesound for samples")
    parser.add_argument("--query", "-q", required=True, help="Search query")
    parser.add_argument("--api-key", "-k", default=os.environ.get("FREESOUND_API_KEY"), help="Freesound API key")
    parser.add_argument("--max-results", "-n", type=int, default=5, help="Maximum results")
    parser.add_argument("--min-duration", type=float, help="Minimum duration in seconds")
    parser.add_argument("--max-duration", type=float, help="Maximum duration in seconds")
    parser.add_argument("--download", "-d", action="store_true", help="Download first result")
    parser.add_argument("--download-path", "-p", help="Path to save downloaded sample")

    args = parser.parse_args()

    result = search_samples(
        query=args.query,
        api_key=args.api_key,
        max_results=args.max_results,
        min_duration=args.min_duration,
        max_duration=args.max_duration,
        download=args.download,
        download_path=args.download_path
    )

    # Output JSON result
    print(json.dumps(result, indent=2))

    # Exit with error code if failed
    if "error" in result:
        sys.exit(1)


if __name__ == "__main__":
    main()
