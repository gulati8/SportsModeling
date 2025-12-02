#!/usr/bin/env python3
"""
Sleeper API Data Fetcher

Fetches NFL player receiving stats from Sleeper API for specified seasons and weeks.
Outputs JSON files that can be processed into our CSV format.

Usage:
    python sleeper_fetcher.py --seasons 2023 2024 --output data/raw/sleeper/

API Documentation: https://docs.sleeper.com/
Rate limit: 1000 requests/minute
"""

import argparse
import json
import os
import time
from pathlib import Path
from typing import List, Dict, Any
import requests
from datetime import datetime

# Sleeper API base URL
SLEEPER_API_BASE = "https://api.sleeper.app"

# Positions we care about for receiving stats
RECEIVING_POSITIONS = ["WR", "TE", "RB"]  # RBs can also have receiving stats

# Number of weeks in NFL regular season
REGULAR_SEASON_WEEKS = 18


class SleeperFetcher:
    """Fetches data from Sleeper API"""

    def __init__(self, output_dir: str = "data/raw/sleeper"):
        self.output_dir = Path(output_dir)
        self.output_dir.mkdir(parents=True, exist_ok=True)
        self.players_cache = None
        self.session = requests.Session()

    def fetch_all_players(self, force_refresh: bool = False) -> Dict[str, Any]:
        """
        Fetch all NFL players from Sleeper API.
        This is a ~5MB response, so we cache it locally.

        Returns:
            Dict mapping player_id to player info
        """
        cache_file = self.output_dir / "players_cache.json"

        # Check if cache exists and is recent (< 7 days old)
        if not force_refresh and cache_file.exists():
            cache_age = time.time() - cache_file.stat().st_mtime
            if cache_age < 7 * 24 * 3600:  # 7 days
                print(f"Loading players from cache (age: {cache_age / 3600:.1f} hours)")
                with open(cache_file, 'r') as f:
                    return json.load(f)

        print("Fetching all NFL players from Sleeper API...")
        url = f"{SLEEPER_API_BASE}/v1/players/nfl"

        try:
            response = self.session.get(url, timeout=30)
            response.raise_for_status()
            players = response.json()

            # Cache the response
            with open(cache_file, 'w') as f:
                json.dump(players, f, indent=2)

            print(f"Fetched {len(players)} players")
            return players

        except requests.RequestException as e:
            print(f"Error fetching players: {e}")
            # Try to load from cache even if old
            if cache_file.exists():
                print("Loading from stale cache...")
                with open(cache_file, 'r') as f:
                    return json.load(f)
            raise

    def fetch_weekly_stats(self, season: int, week: int, position: str) -> List[Dict[str, Any]]:
        """
        Fetch weekly stats for a specific position.

        Args:
            season: NFL season year (e.g., 2023)
            week: Week number (1-18)
            position: Position code (WR, TE, RB)

        Returns:
            List of player stat dictionaries
        """
        url = f"{SLEEPER_API_BASE}/stats/nfl/{season}/{week}"
        params = {
            "season_type": "regular",
            "position": position
        }

        print(f"Fetching {season} Week {week} {position} stats...")

        try:
            response = self.session.get(url, params=params, timeout=30)
            response.raise_for_status()
            stats = response.json()

            # Rate limiting: sleep briefly between requests
            time.sleep(0.1)

            return stats if isinstance(stats, list) else []

        except requests.RequestException as e:
            print(f"Error fetching stats for {season} Week {week} {position}: {e}")
            return []

    def fetch_season_stats(self, season: int, position: str) -> List[Dict[str, Any]]:
        """
        Fetch season-long aggregated stats for a position.
        Useful for validation against weekly data.

        Args:
            season: NFL season year
            position: Position code

        Returns:
            List of player stat dictionaries
        """
        url = f"{SLEEPER_API_BASE}/stats/nfl/{season}"
        params = {
            "season_type": "regular",
            "position": position
        }

        print(f"Fetching {season} {position} season stats...")

        try:
            response = self.session.get(url, params=params, timeout=30)
            response.raise_for_status()
            return response.json()

        except requests.RequestException as e:
            print(f"Error fetching season stats: {e}")
            return []

    def download_season_data(self, season: int, weeks: List[int] = None):
        """
        Download all data for a given season.

        Args:
            season: NFL season year
            weeks: List of weeks to fetch (default: all 18 weeks)
        """
        if weeks is None:
            weeks = list(range(1, REGULAR_SEASON_WEEKS + 1))

        season_dir = self.output_dir / str(season)
        season_dir.mkdir(exist_ok=True)

        print(f"\n{'='*60}")
        print(f"Downloading {season} season data")
        print(f"{'='*60}\n")

        # Download weekly stats for each position and week
        for week in weeks:
            week_data = {
                "season": season,
                "week": week,
                "positions": {}
            }

            for position in RECEIVING_POSITIONS:
                stats = self.fetch_weekly_stats(season, week, position)
                week_data["positions"][position] = stats
                print(f"  {position}: {len(stats)} players")

            # Save weekly data
            output_file = season_dir / f"week_{week:02d}.json"
            with open(output_file, 'w') as f:
                json.dump(week_data, f, indent=2)

            print(f"  Saved to {output_file}\n")

        # Also download season aggregates for validation
        season_data = {
            "season": season,
            "positions": {}
        }

        for position in RECEIVING_POSITIONS:
            stats = self.fetch_season_stats(season, position)
            season_data["positions"][position] = stats

        output_file = season_dir / "season_totals.json"
        with open(output_file, 'w') as f:
            json.dump(season_data, f, indent=2)

        print(f"Season totals saved to {output_file}")

    def download_multiple_seasons(self, seasons: List[int], weeks: List[int] = None):
        """
        Download data for multiple seasons.

        Args:
            seasons: List of season years
            weeks: List of weeks to fetch per season
        """
        # First, get the player directory
        self.players_cache = self.fetch_all_players()

        # Then download each season
        for season in seasons:
            self.download_season_data(season, weeks)
            print(f"\nCompleted {season} season\n")

        print(f"\n{'='*60}")
        print("Download complete!")
        print(f"{'='*60}")
        print(f"Data saved to: {self.output_dir}")


def main():
    parser = argparse.ArgumentParser(description="Fetch NFL player stats from Sleeper API")
    parser.add_argument(
        "--seasons",
        type=int,
        nargs="+",
        default=[2023],
        help="Seasons to fetch (e.g., 2023 2024)"
    )
    parser.add_argument(
        "--weeks",
        type=int,
        nargs="+",
        help="Specific weeks to fetch (default: all 18 weeks)"
    )
    parser.add_argument(
        "--output",
        type=str,
        default="data/raw/sleeper",
        help="Output directory for downloaded data"
    )

    args = parser.parse_args()

    fetcher = SleeperFetcher(output_dir=args.output)
    fetcher.download_multiple_seasons(seasons=args.seasons, weeks=args.weeks)


if __name__ == "__main__":
    main()
