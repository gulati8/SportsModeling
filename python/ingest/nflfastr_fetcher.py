#!/usr/bin/env python3
"""
nflfastR Data Fetcher

Fetches NFL play-by-play and aggregated data using nfl_data_py (Python wrapper for nflfastR).
Provides team-level stats, defense stats, and game context.

Usage:
    python nflfastr_fetcher.py --seasons 2023 2024 --output data/raw/nflfastr/

Installation:
    pip install nfl_data_py

Documentation: https://github.com/nflverse/nfl_data_py
"""

import argparse
import os
from pathlib import Path
from typing import List
import pandas as pd

try:
    import nfl_data_py as nfl
except ImportError:
    print("ERROR: nfl_data_py not installed")
    print("Install with: pip install nfl_data_py")
    exit(1)


class NFLfastRFetcher:
    """Fetches data using nfl_data_py"""

    def __init__(self, output_dir: str = "data/raw/nflfastr"):
        self.output_dir = Path(output_dir)
        self.output_dir.mkdir(parents=True, exist_ok=True)

    def fetch_schedules(self, seasons: List[int]) -> pd.DataFrame:
        """
        Fetch game schedules for specified seasons.
        Provides game_id, teams, dates, home/away, and game context.

        Returns:
            DataFrame with columns: game_id, season, week, gameday, home_team, away_team, etc.
        """
        print(f"Fetching schedules for {seasons}...")
        schedules = nfl.import_schedules(years=seasons)

        output_file = self.output_dir / "schedules.parquet"
        schedules.to_parquet(output_file, index=False)
        print(f"Saved {len(schedules)} games to {output_file}")

        return schedules

    def fetch_play_by_play(self, seasons: List[int]) -> pd.DataFrame:
        """
        Fetch play-by-play data for specified seasons.
        This is the raw data we'll aggregate for team and defense stats.

        WARNING: This can be large (millions of rows). Each season is ~50MB.

        Returns:
            DataFrame with all plays
        """
        print(f"Fetching play-by-play for {seasons}...")
        print("This may take a few minutes for multiple seasons...")

        pbp = nfl.import_pbp_data(years=seasons, downcast=True)

        # Save as parquet for efficient storage
        output_file = self.output_dir / "play_by_play.parquet"
        pbp.to_parquet(output_file, index=False)
        print(f"Saved {len(pbp)} plays to {output_file}")

        return pbp

    def aggregate_team_stats(self, pbp: pd.DataFrame) -> pd.DataFrame:
        """
        Aggregate play-by-play to team-level game stats.

        Returns DataFrame with columns:
            game_id, week, team, opponent, pass_attempts, rush_attempts,
            total_plays, epa_per_pass, epa_per_play
        """
        print("Aggregating team-level stats...")

        # Filter to regular season
        pbp = pbp[pbp['season_type'] == 'REG'].copy()

        # Group by game and offensive team
        team_stats = pbp.groupby(['game_id', 'week', 'posteam']).agg({
            'pass_attempt': 'sum',
            'rush_attempt': 'sum',
            'play_id': 'count',  # Total plays
            'epa': 'mean',
            'qb_epa': 'mean',
        }).reset_index()

        # Rename columns to match our schema
        team_stats = team_stats.rename(columns={
            'posteam': 'team',
            'pass_attempt': 'pass_attempts',
            'rush_attempt': 'rush_attempts',
            'play_id': 'total_plays',
            'epa': 'epa_per_play',
            'qb_epa': 'epa_per_pass',
        })

        # Get opponent by joining with schedule
        # For now, we'll add opponent later in the combine step

        output_file = self.output_dir / "team_game_stats.parquet"
        team_stats.to_parquet(output_file, index=False)
        print(f"Saved {len(team_stats)} team-game records to {output_file}")

        return team_stats

    def aggregate_defense_stats(self, pbp: pd.DataFrame) -> pd.DataFrame:
        """
        Aggregate play-by-play to defensive stats by week.

        Returns DataFrame with columns:
            week, team (defensive team), pass_yds_allowed_per_game,
            epa_pass_allowed, explosive_pass_rate_allowed
        """
        print("Aggregating defensive stats...")

        # Filter to regular season and passing plays only
        pbp_pass = pbp[
            (pbp['season_type'] == 'REG') &
            (pbp['pass_attempt'] == 1)
        ].copy()

        # Group by week and defensive team
        defense_stats = pbp_pass.groupby(['season', 'week', 'defteam']).agg({
            'yards_gained': 'mean',  # Average yards per pass allowed
            'epa': 'mean',  # EPA allowed per pass
            'game_id': pd.Series.nunique,  # Games played
        }).reset_index()

        # Calculate per-game averages
        defense_stats['pass_yds_allowed_per_game'] = defense_stats['yards_gained']

        # Explosive pass rate (20+ yards)
        explosive = pbp_pass.groupby(['season', 'week', 'defteam']).apply(
            lambda x: (x['yards_gained'] >= 20).mean()
        ).reset_index(name='explosive_pass_rate_allowed')

        defense_stats = defense_stats.merge(explosive, on=['season', 'week', 'defteam'])

        # Rename and select columns
        defense_stats = defense_stats.rename(columns={
            'defteam': 'team',
            'epa': 'epa_pass_allowed',
        })

        defense_stats = defense_stats[[
            'season', 'week', 'team',
            'pass_yds_allowed_per_game',
            'epa_pass_allowed',
            'explosive_pass_rate_allowed'
        ]]

        output_file = self.output_dir / "defense_stats.parquet"
        defense_stats.to_parquet(output_file, index=False)
        print(f"Saved {len(defense_stats)} defense records to {output_file}")

        return defense_stats

    def fetch_all(self, seasons: List[int]):
        """
        Fetch all nflfastR data for specified seasons.

        Args:
            seasons: List of season years to fetch
        """
        print(f"\n{'='*60}")
        print(f"Fetching nflfastR data for {seasons}")
        print(f"{'='*60}\n")

        # Fetch schedules (small, fast)
        schedules = self.fetch_schedules(seasons)

        # Fetch play-by-play (large, slow)
        pbp = self.fetch_play_by_play(seasons)

        # Aggregate to team and defense stats
        team_stats = self.aggregate_team_stats(pbp)
        defense_stats = self.aggregate_defense_stats(pbp)

        print(f"\n{'='*60}")
        print("nflfastR data download complete!")
        print(f"{'='*60}")
        print(f"Data saved to: {self.output_dir}")
        print(f"\nFiles created:")
        print(f"  - schedules.parquet ({len(schedules)} games)")
        print(f"  - play_by_play.parquet ({len(pbp)} plays)")
        print(f"  - team_game_stats.parquet ({len(team_stats)} team-games)")
        print(f"  - defense_stats.parquet ({len(defense_stats)} team-weeks)")


def main():
    parser = argparse.ArgumentParser(description="Fetch NFL data from nflfastR")
    parser.add_argument(
        "--seasons",
        type=int,
        nargs="+",
        default=[2023],
        help="Seasons to fetch (e.g., 2023 2024)"
    )
    parser.add_argument(
        "--output",
        type=str,
        default="data/raw/nflfastr",
        help="Output directory"
    )

    args = parser.parse_args()

    fetcher = NFLfastRFetcher(output_dir=args.output)
    fetcher.fetch_all(seasons=args.seasons)


if __name__ == "__main__":
    main()