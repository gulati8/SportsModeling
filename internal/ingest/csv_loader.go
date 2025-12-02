package ingest

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"time"

	"nfl-receiving-model/internal/models"
)

// PlayerStatsRow combines player game context with receiving stats
// Used as intermediate structure when loading player_stats.csv
type PlayerStatsRow struct {
	models.PlayerGame
	models.ReceivingStats
}

// LoadPlayerStats reads player_stats.csv and returns a slice of PlayerStatsRow
// Expected CSV columns: game_id, week, date, team, opponent, player_id, player_name, position,
//                       targets, receptions, receiving_yards, air_yards, snap_percent, home
func LoadPlayerStats(filepath string) ([]PlayerStatsRow, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open player stats file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data rows")
	}

	// Skip header row
	records = records[1:]

	var playerStats []PlayerStatsRow
	for i, record := range records {
		if len(record) < 14 {
			return nil, fmt.Errorf("row %d: insufficient columns (expected 14, got %d)", i+2, len(record))
		}

		week, _ := strconv.Atoi(record[1])
		date, _ := time.Parse("2006-01-02", record[2])
		targets, _ := strconv.Atoi(record[8])
		receptions, _ := strconv.Atoi(record[9])
		recYards, _ := strconv.ParseFloat(record[10], 64)
		airYards, _ := strconv.ParseFloat(record[11], 64)
		snapPct, _ := strconv.ParseFloat(record[12], 64)
		home, _ := strconv.ParseBool(record[13])

		row := PlayerStatsRow{
			PlayerGame: models.PlayerGame{
				GameID:     record[0],
				Week:       week,
				Date:       date,
				Team:       record[3],
				Opponent:   record[4],
				PlayerID:   record[5],
				PlayerName: record[6],
				Position:   record[7],
				Home:       home,
			},
			ReceivingStats: models.ReceivingStats{
				Targets:        targets,
				Receptions:     receptions,
				ReceivingYards: recYards,
				AirYards:       airYards,
				SnapPercent:    snapPct,
			},
		}

		playerStats = append(playerStats, row)
	}

	return playerStats, nil
}

// LoadTeamGameStats reads team_game_stats.csv and returns a map keyed by "gameID_team"
// Expected CSV columns: game_id, week, team, opponent, pass_attempts, rush_attempts,
//                       total_plays, epa_per_pass, epa_per_play
func LoadTeamGameStats(filepath string) (map[string]models.TeamGameStats, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open team stats file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data rows")
	}

	records = records[1:] // Skip header
	teamStats := make(map[string]models.TeamGameStats)

	for i, record := range records {
		if len(record) < 9 {
			return nil, fmt.Errorf("row %d: insufficient columns", i+2)
		}

		week, _ := strconv.Atoi(record[1])
		passAtt, _ := strconv.Atoi(record[4])
		rushAtt, _ := strconv.Atoi(record[5])
		totalPlays, _ := strconv.Atoi(record[6])
		epaPass, _ := strconv.ParseFloat(record[7], 64)
		epaPlay, _ := strconv.ParseFloat(record[8], 64)

		stats := models.TeamGameStats{
			GameID:       record[0],
			Week:         week,
			Team:         record[2],
			Opponent:     record[3],
			PassAttempts: passAtt,
			RushAttempts: rushAtt,
			TotalPlays:   totalPlays,
			EPAPerPass:   epaPass,
			EPAPerPlay:   epaPlay,
		}

		// Key by "gameID_team" for O(1) lookup
		key := record[0] + "_" + record[2]
		teamStats[key] = stats
	}

	return teamStats, nil
}

// LoadDefenseStats reads defense_stats.csv and returns a map keyed by "week_team"
// Expected CSV columns: week, team, pass_yds_allowed_per_game, epa_pass_allowed,
//                       explosive_pass_rate_allowed
func LoadDefenseStats(filepath string) (map[string]models.DefenseStats, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open defense stats file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data rows")
	}

	records = records[1:] // Skip header
	defStats := make(map[string]models.DefenseStats)

	for i, record := range records {
		if len(record) < 5 {
			return nil, fmt.Errorf("row %d: insufficient columns", i+2)
		}

		week, _ := strconv.Atoi(record[0])
		passYdsAllowed, _ := strconv.ParseFloat(record[2], 64)
		epaPassAllowed, _ := strconv.ParseFloat(record[3], 64)
		explosiveRate, _ := strconv.ParseFloat(record[4], 64)

		stats := models.DefenseStats{
			Week:                  week,
			Team:                  record[1],
			PassYdsAllowedPerGame: passYdsAllowed,
			EPAPassAllowed:        epaPassAllowed,
			ExplosivePassRate:     explosiveRate,
		}

		// Key by "week_team" for O(1) lookup
		key := fmt.Sprintf("%d_%s", week, record[1])
		defStats[key] = stats
	}

	return defStats, nil
}

// LoadMarketLines reads market_lines.csv and returns a map keyed by game_id
// Expected CSV columns: game_id, week, home_team, away_team, spread_for_home_team, total_points
func LoadMarketLines(filepath string) (map[string]models.MarketLines, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open market lines file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data rows")
	}

	records = records[1:] // Skip header
	marketLines := make(map[string]models.MarketLines)

	for i, record := range records {
		if len(record) < 6 {
			return nil, fmt.Errorf("row %d: insufficient columns", i+2)
		}

		week, _ := strconv.Atoi(record[1])
		spread, _ := strconv.ParseFloat(record[4], 64)
		total, _ := strconv.ParseFloat(record[5], 64)

		lines := models.MarketLines{
			GameID:      record[0],
			Week:        week,
			HomeTeam:    record[2],
			AwayTeam:    record[3],
			SpreadHome:  spread,
			TotalPoints: total,
		}

		marketLines[record[0]] = lines
	}

	return marketLines, nil
}
