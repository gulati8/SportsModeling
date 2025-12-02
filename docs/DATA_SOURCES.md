# NFL Receiving Model - Data Sources Strategy

## Overview

We'll use a **multi-source approach** combining free APIs to get all required data:

| Data Type | Source | Why |
|-----------|--------|-----|
| Player receiving stats | **Sleeper API** | ✅ Free, no auth, 5+ years history, comprehensive |
| Team offensive stats | **nflfastR** (nfl_data_py) | ✅ Free, EPA metrics, play-by-play aggregations |
| Defense stats | **nflfastR** (nfl_data_py) | ✅ Free, advanced metrics, team aggregations |
| Betting lines | **The Odds API** or ESPN | ⚠️ Limited free tier, may need fallback |

---

## 1. Sleeper API (Player Stats)

### What We Get
✅ **Perfect for our needs:**
- `rec_tgt` → targets
- `rec` → receptions
- `rec_yd` → receiving_yards (our label!)
- `rec_air_yd` → air_yards
- `off_snp` → snap count
- `tm_off_snp` → team offensive snaps (for calculating snap %)
- `gp` → games played

### API Endpoints

**Weekly stats (what we need):**
```
GET https://api.sleeper.app/stats/nfl/{season}/{week}?season_type=regular&position={position}
```

**Example:**
```bash
curl "https://api.sleeper.app/stats/nfl/2023/1?season_type=regular&position=WR"
curl "https://api.sleeper.app/stats/nfl/2023/1?season_type=regular&position=TE"
```

**Season-long stats:**
```
GET https://api.sleeper.app/stats/nfl/{season}?season_type=regular&position={position}
```

**Player lookup:**
```
GET https://api.sleeper.app/v1/players/nfl
```
Returns ~5MB JSON with all NFL players (player_id, name, team, position)

### Rate Limits
- Stay under **1,000 requests/minute**
- No authentication required
- Should cache player directory locally

### Historical Data Available
- 2017-present (7+ seasons)
- Updated weekly during season
- Stable player IDs across seasons

### What's Missing
❌ Team-level aggregate stats (need to sum QBs)
❌ EPA metrics
❌ Defense stats
❌ Game context (home/away, weather)

---

## 2. nflfastR via nfl_data_py (Team & Defense Stats)

### What We Get
✅ **Comprehensive NFL analytics:**
- Play-by-play data (every play since 1999)
- Team-level aggregations
- EPA (Expected Points Added) per play/pass/rush
- Defense stats (yards allowed, EPA allowed, success rates)
- Game context (home/away, weather, roof type)
- Advanced metrics (CPOE, explosive play rates, etc.)

### Installation
```bash
pip install nfl_data_py
```

### Python Usage

**Load play-by-play data:**
```python
import nfl_data_py as nfl

# Get play-by-play for specific seasons
pbp = nfl.import_pbp_data(years=[2023, 2024])

# Get weekly data (pre-aggregated)
weekly = nfl.import_weekly_data(years=[2023, 2024])

# Get schedule (for game IDs, home/away)
schedule = nfl.import_schedules(years=[2023, 2024])
```

**Aggregate to team-level:**
```python
team_stats = pbp.groupby(['game_id', 'posteam']).agg({
    'pass_attempt': 'sum',
    'rush_attempt': 'sum',
    'play': 'count',
    'epa': 'mean',
    'qb_epa': 'mean',
}).reset_index()
```

**Defense stats:**
```python
defense_stats = pbp.groupby(['game_id', 'defteam']).agg({
    'pass_attempt': 'sum',
    'yards_gained': 'mean',
    'epa': 'mean',  # EPA allowed
    'explosive': 'mean',  # Explosive play rate
}).reset_index()
```

### What's Missing
❌ Individual player snap counts (Sleeper has this)
❌ Player-level air yards (Sleeper has this)

---

## 3. Betting Lines

### Option A: The Odds API (Recommended)

**Free Tier:**
- 500 requests/month
- Historical odds available
- Multiple sportsbooks

**Endpoint:**
```
GET https://api.the-odds-api.com/v4/sports/americanfootball_nfl/odds/
```

**Requires API key** (free signup at https://the-odds-api.com/)

### Option B: ESPN (Unofficial, Free)

ESPN has undocumented endpoints for betting lines:
```
GET http://sports.core.api.espn.com/v2/sports/football/leagues/nfl/events/{eventId}/competitions/{competitionId}/odds
```

**Pros:** Free, no auth, comprehensive
**Cons:** Unofficial, could break, requires scraping event IDs

### Option C: Manual CSV (Fallback)

Scrape from:
- Pro Football Reference
- ESPN betting page
- Covers.com

Or use historical datasets from Kaggle.

---

## 4. Additional Context Data

### Game Information (nflfastR)
From `import_schedules()`:
- `game_id`
- `home_team`, `away_team`
- `gameday` (date)
- `roof` (dome, outdoors, etc.)
- `surface` (grass, turf)
- `temp`, `wind`

### Injuries (Optional)
Could scrape from:
- NFL injury reports
- FantasyPros injury API
- Sleeper player status fields

---

## Recommended Data Pipeline Architecture

### Phase 1: Data Ingestion (Python)

**New structure:**
```
cmd/
└── ingest/  (existing, but we'll add Python option)

python/
├── ingest/
│   ├── sleeper_fetcher.py      # Fetch Sleeper API data
│   ├── nflfastr_fetcher.py     # Fetch nflfastR data
│   ├── odds_fetcher.py         # Fetch betting lines
│   └── combine_sources.py      # Merge all sources → raw CSVs
├── train_xgb.py                # (existing)
└── serve_model.py              # (existing)
```

**Workflow:**
```
1. sleeper_fetcher.py → data/raw/sleeper/player_stats_{season}_{week}.json
2. nflfastr_fetcher.py → data/raw/nflfastr/pbp_{season}.parquet
3. odds_fetcher.py → data/raw/odds/lines_{season}_{week}.json
4. combine_sources.py → data/raw/*.csv (in our existing format)
5. Go build_features → data/processed/training_data.csv
6. Python train_xgb.py → data/models/receiving_xgb.json
```

### Phase 2: Real-Time Updates

For live predictions during the season:
- **Cron job** or **AWS Lambda** runs ingestion daily
- Fetches new week's data
- Updates training set
- (Optional) Retrain model weekly

---

## Data Mapping: API → Our CSV Schema

### player_stats.csv (from Sleeper)

| Our Field | Sleeper API Field | Transformation |
|-----------|------------------|----------------|
| `game_id` | Construct from `player.team` + `opponent` + `week` | Need to join with schedule |
| `week` | URL parameter | Direct |
| `date` | Join with nflfastR schedule | Lookup |
| `team` | `player.team` | Direct |
| `opponent` | Join with schedule | Lookup |
| `player_id` | `player.player_id` | Direct |
| `player_name` | `player.first_name + last_name` | Concat |
| `position` | `player.position` | Direct |
| `targets` | `stats.rec_tgt` | Direct |
| `receptions` | `stats.rec` | Direct |
| `receiving_yards` | `stats.rec_yd` | Direct |
| `air_yards` | `stats.rec_air_yd` | Direct |
| `snap_percent` | `stats.off_snp / stats.tm_off_snp` | Calculate |
| `home` | Join with schedule | Lookup |

### team_game_stats.csv (from nflfastR)

Aggregate play-by-play by `game_id` and `posteam`:
- `pass_attempts` = count where `pass_attempt == 1`
- `rush_attempts` = count where `rush_attempt == 1`
- `total_plays` = count(*)
- `epa_per_pass` = mean(`epa`) where `pass_attempt == 1`
- `epa_per_play` = mean(`epa`)

### defense_stats.csv (from nflfastR)

Aggregate by week and `defteam`:
- `pass_yds_allowed_per_game` = sum(`yards_gained`) / games
- `epa_pass_allowed` = mean(`epa`) where `pass_attempt == 1`
- `explosive_pass_rate_allowed` = mean(`explosive`) where `pass_attempt == 1`

### market_lines.csv (from The Odds API or ESPN)

Map to:
- `game_id` = construct from teams + week
- `spread_for_home_team` = home team line
- `total_points` = over/under

---

## Implementation Priority

### Immediate (Week 1)
1. ✅ Create `python/ingest/sleeper_fetcher.py`
2. ✅ Create `python/ingest/nflfastr_fetcher.py`
3. ✅ Create `python/ingest/combine_sources.py`
4. Test with user's Sleeper user ID for historical data

### Short-term (Week 2)
5. Add betting lines integration (The Odds API)
6. Automate weekly updates
7. Add data validation and quality checks

### Long-term (Month 1+)
8. Add injury data
9. Add weather data
10. Add more advanced features (route participation, coverage metrics)

---

## Cost Analysis

| Source | Cost | Limits |
|--------|------|--------|
| Sleeper API | **FREE** | 1,000 req/min, unlimited |
| nflfastR | **FREE** | Unlimited, self-hosted |
| The Odds API | **FREE** | 500 req/month (enough for weekly updates) |
| **Total** | **$0/month** | More than sufficient for this project |

---

## Next Steps

1. **Create Python ingestion scripts** for Sleeper and nflfastR
2. **Test with your Sleeper user ID** to fetch historical data
3. **Map data to our existing CSV schemas**
4. **Run full pipeline** end-to-end with real data
5. **Train actual model** and evaluate performance

Let's start with Step 1!
