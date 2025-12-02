# Next Steps - NFL Receiving Model

## ✅ Completed

- [x] Project scaffolding and Go modules
- [x] Core data models
- [x] CSV ingestion logic (original version)
- [x] Feature engineering with rolling stats
- [x] Build features CLI
- [x] Docker infrastructure (dev, train, serve)
- [x] Python training script (XGBoost)
- [x] Python model server (Flask)
- [x] **Go Sleeper fetcher with parallelization**
- [x] **Go Sleeper transformer (JSON → CSV)**
- [x] **Comprehensive test suite with 15 tests**
- [x] **Benchmarks for performance testing**
- [x] Sample data (17 player-games, 2 seasons)
- [x] **Real data downloaded (45,632 player-games, 5 seasons)**

---

## 🎯 Immediate Priorities (This Week)

### 1. Test the Full Pipeline with Real Data

- [ ] **Run the new Go fetcher on a small test** (1 week of 2023)
  ```bash
  go run cmd/fetch_sleeper/main.go --seasons 2023 --weeks 1 --workers 5
  ```

- [ ] **Run the transformer** on fetched data
  ```bash
  go run cmd/transform_sleeper/main.go
  ```

- [ ] **Verify CSV output** matches expected format
  ```bash
  head -n 5 data/raw/player_stats.csv
  wc -l data/raw/player_stats.csv
  ```

- [ ] **Run feature builder** on transformed CSV
  ```bash
  go run cmd/build_features/main.go
  ```

- [ ] **Verify training data** is generated correctly
  ```bash
  head -n 5 data/processed/training_data.csv
  ```

### 2. Add Missing Data Sources

#### A. nflfastR Data (Team Stats, Defense, Schedules)

**Option 1:** Create Go fetcher (recommended)
- [ ] Create `cmd/fetch_nflfastr`
- [ ] Implement HTTP client for nflfastR GitHub releases
- [ ] Download and cache play-by-play parquet files
- [ ] Aggregate to team/defense stats in Go
- [ ] Write tests for nflfastR integration

**Option 2:** Manual download (quick start)
- [ ] Download from https://github.com/nflverse/nflverse-data/releases
- [ ] Place files in `data/raw/nflfastr/`
- [ ] Create Go parser for parquet files (use arrow library)

#### B. Betting Lines

**Option 1:** The Odds API (free tier, 500 req/month)
- [ ] Sign up at https://the-odds-api.com/
- [ ] Create `cmd/fetch_odds`
- [ ] Fetch historical odds (spread, total)
- [ ] Transform to `market_lines.csv`

**Option 2:** Manual CSVs (quick start)
- [ ] Scrape from Pro Football Reference or ESPN
- [ ] Create `market_lines.csv` manually for key games
- [ ] Automate later

### 3. Create Integration Between Data Sources

- [ ] **Update feature builder** to handle Sleeper CSV format
- [ ] **Join Sleeper player stats** with nflfastR team/defense data
- [ ] **Add game schedules** for proper home/away and dates
- [ ] **Validate joins** - ensure no data loss
- [ ] **Add tests** for integrated pipeline

### 4. Train Model on Real Data

- [ ] **Generate training data** with real 5-year dataset
  ```bash
  go run cmd/build_features/main.go
  ```

- [ ] **Verify data quality**
  - Check for null values
  - Verify rolling features are correct
  - Ensure no data leakage (week N only uses weeks < N)

- [ ] **Train XGBoost model**
  ```bash
  source venv/bin/activate
  python python/train_xgb.py
  ```

- [ ] **Evaluate performance**
  - Check MAE and RMSE
  - Compare to baseline (mean prediction)
  - Analyze feature importance

- [ ] **Validate model** on 2023 data
  - Train on 2019-2022
  - Test on 2023
  - Check for overfitting

---

## 📅 Short Term (Next 2 Weeks)

### 5. Performance Optimization

- [ ] **Profile the fetcher**
  ```bash
  go test -cpuprofile=cpu.prof -bench=BenchmarkFetcher
  go tool pprof cpu.prof
  ```

- [ ] **Optimize worker pool** (currently 10 workers, test 5-20)
- [ ] **Add caching** for repeated fetches
- [ ] **Measure end-to-end time** for full pipeline
- [ ] **Target:** Process 5 years of data in < 5 minutes

### 6. Add More Tests

- [ ] **Client tests** with mock HTTP server
- [ ] **Fetcher tests** with test fixtures
- [ ] **Integration tests** for full pipeline
- [ ] **Add test coverage reporting** to CI
- [ ] **Target:** 80%+ code coverage

### 7. Error Handling & Logging

- [ ] **Structured logging** (use `log/slog` in Go 1.21+)
- [ ] **Error propagation** with proper context
- [ ] **Retry logic** for transient failures
- [ ] **Graceful degradation** when data is missing
- [ ] **Progress indicators** for long-running operations

### 8. Documentation

- [ ] **README updates** with new Go commands
- [ ] **API documentation** (godoc comments)
- [ ] **Usage examples** for each CLI command
- [ ] **Troubleshooting guide** for common errors
- [ ] **Architecture diagram** showing data flow

---

## 🚀 Medium Term (Next Month)

### 9. Model Serving

- [ ] **Complete `cmd/serve_model`** (Go HTTP API)
- [ ] **Load XGBoost model** in Go (use XGBoost C API or call Python)
- [ ] **Create REST endpoints**:
  - `POST /predict` - Single game prediction
  - `POST /predict/batch` - Multiple games
  - `GET /health` - Health check
  - `GET /metrics` - Prometheus metrics

- [ ] **Add authentication** (API keys)
- [ ] **Rate limiting** to prevent abuse
- [ ] **Caching** for repeated predictions

### 10. Betting Integration

- [ ] **Add Over/Under probabilities** using model predictions
- [ ] **Calculate edge** vs. sportsbook lines
- [ ] **Expected value (EV)** computation
- [ ] **Generate bet slips** with confidence scores
- [ ] **Backtest** against historical lines

### 11. Real-Time Updates

- [ ] **Automated weekly fetching** (cron job or Lambda)
- [ ] **Incremental updates** (only fetch new weeks)
- [ ] **Model retraining** schedule (weekly? monthly?)
- [ ] **Performance monitoring** (track prediction accuracy)

### 12. Advanced Features

- [ ] **Player correlation** (target share vs team pass attempts)
- [ ] **Weather data** (wind, temperature, dome vs outdoor)
- [ ] **Injury impact** (how does WR1 injury affect WR2?)
- [ ] **Vegas vs model** (when does model disagree with lines?)
- [ ] **Opponent-specific matchups** (WR vs specific DBs)

---

## 🌟 Long Term (Next 3 Months)

### 13. Production Deployment

#### AWS
- [ ] **Push Docker images to ECR**
- [ ] **Deploy fetcher** as ECS Task or Lambda
- [ ] **Deploy trainer** as AWS Batch job
- [ ] **Deploy server** as ECS Service with ALB
- [ ] **Set up S3** for data storage
- [ ] **Set up RDS/DynamoDB** for metadata
- [ ] **CloudWatch** logging and monitoring

#### Databricks
- [ ] **Create notebooks** for exploration
- [ ] **Scheduled jobs** for training
- [ ] **Model registry** for versioning
- [ ] **MLflow** for experiment tracking

### 14. Model Improvements

- [ ] **Hyperparameter tuning** (Optuna, Ray Tune)
- [ ] **Feature engineering experiments**
  - Lag features (2-week, 4-week averages)
  - Team strength metrics
  - Rest days between games
- [ ] **Ensemble models** (XGBoost + LightGBM + CatBoost)
- [ ] **Confidence intervals** on predictions
- [ ] **Calibration** (are 60% predictions actually 60%?)

### 15. Web Interface

- [ ] **Dashboard** for viewing predictions
- [ ] **Player comparison** tool
- [ ] **Historical performance** charts
- [ ] **Betting recommendations** page
- [ ] **Admin panel** for managing data

### 16. Other Sports

- [ ] **NBA** (points, assists, rebounds)
- [ ] **MLB** (home runs, RBIs, strikeouts)
- [ ] **NHL** (goals, assists, points)
- [ ] **Reuse pipeline** for different sports

---

## 📊 Success Metrics

### Data Pipeline
- ✅ Fetch 5 years of data in < 10 minutes
- ✅ Zero data loss in transformations
- ✅ 100% test coverage for critical paths
- ✅ Handle API rate limits gracefully

### Model Performance
- Target MAE: < 15 yards
- Target RMSE: < 25 yards
- Beat baseline (mean prediction) by > 20%
- Calibration error < 5%

### Production Readiness
- 99.9% uptime
- < 100ms prediction latency
- Handle 1000 requests/minute
- Automated monitoring and alerts

---

## 🛠️ Tools to Add

### Development
- [ ] **golangci-lint** - Go linter
- [ ] **pre-commit hooks** - Auto-run tests
- [ ] **Makefile** - Common tasks
- [ ] **Docker Compose** - Local dev environment

### Monitoring
- [ ] **Prometheus** - Metrics collection
- [ ] **Grafana** - Dashboards
- [ ] **Sentry** - Error tracking
- [ ] **DataDog** - APM

### CI/CD
- [ ] **GitHub Actions** - Automated testing
- [ ] **Dependabot** - Dependency updates
- [ ] **CodeCov** - Coverage reporting
- [ ] **Terraform** - Infrastructure as code

---

## 📝 Decision Log

### Why Go for Data Fetching?
- **Performance:** 10-50x faster than Python
- **Concurrency:** Goroutines make parallel fetching trivial
- **Type Safety:** Catch errors at compile time
- **Deployment:** Single binary, no dependency hell

### Why Python for ML?
- **Libraries:** XGBoost, scikit-learn, SHAP are Python-native
- **Ecosystem:** Most ML research is in Python
- **Flexibility:** Easy experimentation and prototyping

### Why Not Just Python?
- Data processing in Python is slow
- Pandas doesn't scale well
- Go is better for production services
- Go has better concurrency primitives

### Why Not Just Go?
- ML libraries in Go are immature
- XGBoost Go bindings are incomplete
- Python has better data science tools

---

## 🎯 This Week's Checklist

1. [x] Create Go Sleeper fetcher
2. [x] Create Go Sleeper transformer
3. [x] Write comprehensive test suite
4. [x] Run all tests and verify they pass
5. [ ] Test fetcher on small dataset (2023 Week 1)
6. [ ] Test transformer on fetched data
7. [ ] Verify CSV output format
8. [ ] Test feature builder with new CSV
9. [ ] Document any issues found
10. [ ] Plan next week's work

---

## 📞 Need Help?

- **Go questions:** https://go.dev/doc/
- **Testing:** https://go.dev/blog/table-driven-tests
- **XGBoost:** https://xgboost.readthedocs.io/
- **nflfastR:** https://www.nflfastr.com/
- **Sleeper API:** https://docs.sleeper.com/

---

**Last Updated:** 2024-12-02
**Next Review:** 2024-12-09
