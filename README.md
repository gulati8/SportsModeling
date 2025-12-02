# NFL Receiving Yards Prediction Model

A production-ready, Dockerized ML pipeline for predicting NFL player receiving yards. Built with Go for data engineering and Python for ML training.

## Architecture Overview

```
┌─────────────────┐      ┌──────────────────┐      ┌─────────────────┐
│   Raw CSV Data  │ ───▶ │  Go Feature      │ ───▶ │  Training Data  │
│   (data/raw/)   │      │  Builder         │      │  CSV            │
└─────────────────┘      └──────────────────┘      └─────────────────┘
                                                             │
                                                             ▼
                                                    ┌─────────────────┐
                                                    │  Python XGBoost │
                                                    │  Training       │
                                                    └─────────────────┘
                                                             │
                                                             ▼
                                                    ┌─────────────────┐
                                                    │  Trained Model  │
                                                    │  (JSON)         │
                                                    └─────────────────┘
```

## Project Structure

```
nfl-receiving-model/
├── cmd/                      # Go executables
│   ├── build_features/       # Feature engineering CLI
│   ├── serve_model/          # HTTP prediction API (TODO)
│   └── predict_game/         # Batch prediction CLI (TODO)
│
├── internal/                 # Go internal packages
│   ├── models/              # Data structures
│   ├── ingest/              # CSV loading
│   ├── features/            # Feature engineering & rolling stats
│   ├── http/                # HTTP handlers (TODO)
│   ├── config/              # Configuration (TODO)
│   └── logging/             # Logging helpers (TODO)
│
├── python/                   # Python ML code
│   ├── train_xgb.py         # XGBoost training script
│   ├── serve_model.py       # Flask prediction API
│   └── requirements.txt     # Python dependencies
│
├── docker/                   # Docker configurations
│   ├── Dockerfile.dev       # Development image (Go + Python)
│   ├── Dockerfile.train     # Training image (Python only)
│   ├── Dockerfile.serve     # Production serving image (Go binary)
│   └── docker-compose.yml   # Local orchestration
│
├── data/                     # Data files (not in git)
│   ├── raw/                 # Input CSVs
│   ├── processed/           # Feature-engineered data
│   └── models/              # Trained models
│
├── go.mod                    # Go module definition
└── README.md                 # This file
```

## Features

### Data Engineering (Go)
- **Type-safe data models** for player stats, team stats, defense, and betting lines
- **Efficient CSV parsing** with O(1) lookups using hash maps
- **Rolling feature calculations** (last 3 games, target share, air yards share)
- **Data leakage prevention** - rolling stats only use past weeks
- **Market context** - implied team totals from betting lines

### Machine Learning (Python)
- **XGBoost regression** for receiving yards prediction
- **Time-based train/test split** (no random shuffling!)
- **Feature importance analysis**
- **Model persistence** in portable JSON format

### Production Ready
- **Multi-stage Docker builds** for minimal production images
- **Environment-based configuration** for different deployments
- **Health check endpoints** for orchestration
- **Stateless serving** for horizontal scaling

## Quick Start

### 1. Prepare Raw Data

Place your CSV files in `data/raw/`:

```bash
data/raw/
├── player_stats.csv         # Player receiving stats by game
├── team_game_stats.csv      # Team offensive metrics
├── defense_stats.csv        # Defensive metrics by week
└── market_lines.csv         # Betting lines (spread, total)
```

**CSV Schemas:**

`player_stats.csv`:
```csv
game_id,week,date,team,opponent,player_id,player_name,position,targets,receptions,receiving_yards,air_yards,snap_percent,home
2023_01_KC_DET,1,2023-09-07,KC,DET,player_001,Travis Kelce,TE,8,6,75.0,65.0,0.85,false
```

`team_game_stats.csv`:
```csv
game_id,week,team,opponent,pass_attempts,rush_attempts,total_plays,epa_per_pass,epa_per_play
2023_01_KC_DET,1,KC,DET,42,25,67,0.25,0.18
```

`defense_stats.csv`:
```csv
week,team,pass_yds_allowed_per_game,epa_pass_allowed,explosive_pass_rate_allowed
1,DET,265.5,0.15,0.22
```

`market_lines.csv`:
```csv
game_id,week,home_team,away_team,spread_for_home_team,total_points
2023_01_KC_DET,1,DET,KC,-3.0,52.5
```

### 2. Build Features

Using Docker (recommended):
```bash
cd docker
docker-compose build dev
docker-compose run dev go run cmd/build_features/main.go
```

Or locally (requires Go 1.22+):
```bash
go run cmd/build_features/main.go
```

This creates `data/processed/training_data.csv` with all features and labels.

### 3. Train the Model

Using Docker:
```bash
docker-compose build train
docker-compose run train
```

Or locally (requires Python 3.11+ and dependencies):
```bash
cd python
pip install -r requirements.txt
python train_xgb.py
```

This creates:
- `data/models/receiving_xgb.json` - trained XGBoost model
- `data/models/metrics.txt` - evaluation metrics

### 4. Serve Predictions (TODO)

Start the model server:
```bash
docker-compose up model-server
```

The API will be available at `http://localhost:5000`

Test prediction:
```bash
curl -X POST http://localhost:5000/predict \
  -H "Content-Type: application/json" \
  -d '{
    "features": [{
      "week": 5,
      "targets": 8,
      "receptions": 5,
      "snap_percent": 0.75,
      "air_yards": 70.0,
      "spread": -3.5,
      "total": 48.5,
      "implied_team_total": 26.0,
      "epa_pass_allowed": 0.15,
      "pass_yds_allowed_per_game": 240.0,
      "explosive_pass_rate": 0.18,
      "target_share_last3": 0.22,
      "air_yards_share_last3": 65.0,
      "snap_pct_last3": 0.78,
      "rolling_yards_avg": 68.5
    }]
  }'
```

## How It Works

### Feature Engineering Pipeline

1. **Data Loading**: CSV files are parsed into strongly-typed Go structs
2. **Sorting**: Player stats are sorted by player ID and week for temporal ordering
3. **Joining**: Market lines, team stats, and defense stats are joined via hash maps
4. **Rolling Calculations**: For each player-game, we compute:
   - Average receiving yards (last 3 games)
   - Target share (player targets / team pass attempts)
   - Air yards share
   - Snap percentage
   - **Critical**: Only uses data from weeks < current week (no leakage!)
5. **Output**: Single CSV with one row per player-game, all features + label

### Model Training

1. **Time-based split**: Train on weeks 1-14, validate on weeks 15+
2. **XGBoost training**: Regression with early stopping
3. **Evaluation**: MAE and RMSE on both train and validation sets
4. **Model export**: JSON format (loadable from any language)

### Why This Design?

- **Go for ETL**: 10x faster than Python for CSV processing, strong typing prevents bugs
- **Python for ML**: XGBoost, scikit-learn ecosystem, battle-tested
- **Docker everywhere**: Same image runs locally, on AWS, or Databricks
- **Time-based splits**: Prevents look-ahead bias common in sports modeling
- **Rolling features**: Capture recent trends (last 3 games) without leakage
- **Stateless serving**: Easy to scale horizontally in production

## Deployment

### AWS (ECS/Batch/EKS)

1. **Build images**:
   ```bash
   docker build -f docker/Dockerfile.train -t nfl-model-train .
   docker build -f docker/Dockerfile.serve -t nfl-model-serve .
   ```

2. **Push to ECR**:
   ```bash
   aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin <account>.dkr.ecr.us-east-1.amazonaws.com
   docker tag nfl-model-train:latest <account>.dkr.ecr.us-east-1.amazonaws.com/nfl-model-train:latest
   docker push <account>.dkr.ecr.us-east-1.amazonaws.com/nfl-model-train:latest
   ```

3. **Run training as ECS Task or Batch Job**:
   - Mount data from EFS or download from S3
   - Output model to S3
   - Environment: `DATA_ROOT=/mnt/efs`, `MODEL_OUTPUT_PATH=s3://bucket/models/`

4. **Deploy serving as ECS Service**:
   - Load model from S3 on startup
   - Expose port 8080
   - Auto-scaling based on CPU/memory

### Databricks

1. **Training**: Run as Databricks Job
   - Use the Docker image or install dependencies in cluster
   - Read data from DBFS/S3
   - Write model to DBFS/S3

2. **Serving**: Deploy via Databricks Model Serving or separate container

## Configuration

All configuration via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `DATA_ROOT` | `data` | Root directory for all data files |
| `MODEL_OUTPUT_PATH` | `data/models/receiving_xgb.json` | Where to save trained model |
| `METRICS_OUTPUT_PATH` | `data/models/metrics.txt` | Where to save metrics report |
| `PORT` | `8080` (Go), `5000` (Python) | HTTP server port |
| `PYTHON_SERVICE_URL` | `http://localhost:5000` | Python model server URL |

## Development

### Local Setup

```bash
# Install Go 1.22+
brew install go

# Install Python 3.11+
brew install python@3.11

# Install Python dependencies
cd python && pip install -r requirements.txt

# Run feature builder
go run cmd/build_features/main.go

# Train model
python python/train_xgb.py
```

### Using Dev Container

```bash
cd docker
docker-compose build dev
docker-compose run dev
# Inside container:
go run cmd/build_features/main.go
python python/train_xgb.py
```

## Roadmap

- [x] Go feature engineering pipeline
- [x] Python XGBoost training
- [x] Docker images (dev, train, serve)
- [x] Python model server (Flask)
- [ ] Go HTTP prediction service
- [ ] Batch prediction CLI
- [ ] Over/Under probability calculations
- [ ] Edge and EV computation
- [ ] Real-time data ingestion (APIs)
- [ ] Parquet support
- [ ] Model versioning and A/B testing
- [ ] Monitoring and observability

## License

MIT

## Contributing

Issues and PRs welcome! Please ensure:
- Go code is formatted with `gofmt`
- Python code follows PEP 8
- Tests pass (TODO: add tests)
- Docker builds succeed
