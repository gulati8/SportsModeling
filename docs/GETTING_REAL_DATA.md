# Getting Real NFL Data - Quick Start Guide

## Overview

We've created two data fetchers that will download all the data you need:

1. **Sleeper API** → Player receiving stats (targets, receptions, yards, air yards, snaps)
2. **nflfastR** → Team stats, defense stats, EPA metrics, game schedules

## Step 1: Install Python Dependencies

```bash
cd python
pip install -r requirements.txt
```

This installs:
- `pandas` - Data manipulation
- `requests` - HTTP requests for Sleeper API
- `nfl-data-py` - Python wrapper for nflfastR
- `pyarrow` - For efficient parquet file storage
- Plus ML libraries (xgboost, scikit-learn, flask)

## Step 2: Fetch Sleeper Data

The Sleeper API provides player-level receiving stats with no authentication required!

### Fetch a Single Season (Fast Test)

```bash
python python/ingest/sleeper_fetcher.py --seasons 2023 --weeks 1 2 3
```

This downloads:
- 2023 season, weeks 1-3
- All WR, TE, and RB receiving stats
- Saves to `data/raw/sleeper/2023/week_*.json`

### Fetch Multiple Seasons (Full Historical Data)

```bash
python python/ingest/sleeper_fetcher.py --seasons 2019 2020 2021 2022 2023 2024
```

This gets you **6 years of data** (2019-2024). Each season takes about 30 seconds.

**What you'll get:**
```
data/raw/sleeper/
├── players_cache.json          # All NFL players (cached)
├── 2019/
│   ├── week_01.json
│   ├── week_02.json
│   ├── ...
│   ├── week_18.json
│   └── season_totals.json
├── 2020/
│   └── ...
└── 2024/
    └── ...
```

### What's in the Data?

Each `week_*.json` contains:
```json
{
  "season": 2023,
  "week": 1,
  "positions": {
    "WR": [
      {
        "player_id": "...",
        "stats": {
          "rec_tgt": 8,         // targets
          "rec": 6,             // receptions
          "rec_yd": 75.5,       // receiving yards
          "rec_air_yd": 68.0,   // air yards
          "off_snp": 55,        // offensive snaps
          "tm_off_snp": 64,     // team offensive snaps
          "rec_td": 1,
          ...
        }
      },
      ...
    ],
    "TE": [...],
    "RB": [...]
  }
}
```

## Step 3: Fetch nflfastR Data

nflfastR provides play-by-play data that we'll aggregate into team and defense stats.

### Fetch Data for Your Seasons

```bash
python python/ingest/nflfastr_fetcher.py --seasons 2023 2024
```

**What happens:**
1. Downloads play-by-play data (~50MB per season)
2. Aggregates to team-level game stats
3. Aggregates to defensive stats by week
4. Downloads game schedules (for game IDs, dates, home/away)

**Output:**
```
data/raw/nflfastr/
├── schedules.parquet           # Game info (dates, teams, home/away)
├── play_by_play.parquet        # Raw PBP data (optional, can delete)
├── team_game_stats.parquet     # Team offensive stats per game
└── defense_stats.parquet       # Defense stats per week
```

### What's in the Data?

**schedules.parquet:**
```
game_id, season, week, gameday, home_team, away_team, roof, surface, temp, wind, ...
```

**team_game_stats.parquet:**
```
game_id, week, team, pass_attempts, rush_attempts, total_plays, epa_per_pass, epa_per_play
```

**defense_stats.parquet:**
```
season, week, team, pass_yds_allowed_per_game, epa_pass_allowed, explosive_pass_rate_allowed
```

## Step 4: Verify Your Data

Let's make sure everything downloaded correctly:

```bash
# Check Sleeper data
ls -lh data/raw/sleeper/2023/

# Should see week_01.json through week_18.json

# Check nflfastR data
python -c "import pandas as pd; print(pd.read_parquet('data/raw/nflfastr/schedules.parquet').head())"
```

## Step 5: What's Next?

Now you have the raw data! But it's in different formats (JSON, Parquet) and needs to be combined.

**Next step:** Create `combine_sources.py` that:
1. Reads Sleeper JSON files
2. Reads nflfastR parquet files
3. Joins them together using game schedules
4. Outputs our standard CSVs (player_stats.csv, team_game_stats.csv, etc.)

## Data Volume Estimates

| Source | Seasons | Size | Time to Download |
|--------|---------|------|------------------|
| Sleeper (1 season) | 18 weeks | ~5MB | 30 seconds |
| Sleeper (6 seasons) | 108 weeks | ~30MB | 3 minutes |
| nflfastR (1 season) | Play-by-play | ~50MB | 2 minutes |
| nflfastR (6 seasons) | Play-by-play | ~300MB | 10 minutes |

**Total for 6 years:** ~330MB, ~15 minutes

## Rate Limits & Best Practices

### Sleeper API
- **Limit:** 1,000 requests/minute
- **Our usage:** ~60 requests per season (3 positions × 18 weeks + metadata)
- **Recommendation:** Be respectful, add `time.sleep(0.1)` between requests (already done!)

### nflfastR
- **Limit:** None (data is hosted on GitHub)
- **Our usage:** Heavy on first download, then cached locally
- **Recommendation:** Cache the play-by-play data, only re-download weekly during season

## Using Your Sleeper User ID

You mentioned you have a Sleeper user ID with historical data. While the current fetcher uses the public stats API, you could also:

1. **Fetch your league data:**
```python
import requests
user_id = "YOUR_USER_ID"
leagues = requests.get(f"https://api.sleeper.app/v1/user/{user_id}/leagues/nfl/2023").json()
```

2. **Get roster/matchup data:**
This could help validate stats or provide additional context (who you played against, etc.)

3. **Historical leagues:**
```python
for season in range(2019, 2024):
    leagues = requests.get(f"https://api.sleeper.app/v1/user/{user_id}/leagues/nfl/{season}").json()
```

## Troubleshooting

### "nfl_data_py not found"
```bash
pip install nfl-data-py
```

### "requests module not found"
```bash
pip install requests
```

### "No data returned from Sleeper"
- Check your internet connection
- Verify the season/week exists (2024 Week 18 might not exist yet)
- Try with known good values: `--seasons 2023 --weeks 1`

### "nflfastR download is slow"
- This is normal! Play-by-play data is large
- First download caches locally
- Subsequent runs use cache
- You can delete `play_by_play.parquet` after aggregating if you want to save space

## Next Steps

1. **Run both fetchers** for your desired seasons
2. **Verify the data** looks correct
3. **Create combine_sources.py** to merge Sleeper + nflfastR into our CSV format
4. **Run the Go feature builder** on the real data
5. **Train the model** on real NFL stats!

---

**Ready to fetch data?** Start with a small test:

```bash
# Quick test - get one week of data
python python/ingest/sleeper_fetcher.py --seasons 2023 --weeks 1
python python/ingest/nflfastr_fetcher.py --seasons 2023

# Then check what you got
ls -R data/raw/
```

Then scale up to full historical data once you verify it works!
