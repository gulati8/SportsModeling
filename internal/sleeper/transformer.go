package sleeper

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// WeekData represents the structure of a week JSON file
type WeekData struct {
	Season    int                         `json:"season"`
	Week      int                         `json:"week"`
	Positions map[string][]PlayerWeekStats `json:"positions"`
}

// TransformToCSV reads Sleeper JSON files and outputs player_stats.csv
type Transformer struct {
	inputDir  string
	outputDir string
}

// NewTransformer creates a new transformer
func NewTransformer(inputDir, outputDir string) *Transformer {
	return &Transformer{
		inputDir:  inputDir,
		outputDir: outputDir,
	}
}

// Transform reads all Sleeper JSON files and writes player_stats.csv
func (t *Transformer) Transform() error {
	// Find all week JSON files
	weekFiles, err := t.findWeekFiles()
	if err != nil {
		return fmt.Errorf("failed to find week files: %w", err)
	}

	if len(weekFiles) == 0 {
		return fmt.Errorf("no week files found in %s", t.inputDir)
	}

	// Collect all player stats
	var allStats []PlayerWeekStats
	for _, file := range weekFiles {
		stats, err := t.loadWeekFile(file)
		if err != nil {
			return fmt.Errorf("failed to load %s: %w", file, err)
		}
		allStats = append(allStats, stats...)
	}

	// Sort by season, week, player for consistency
	sort.Slice(allStats, func(i, j int) bool {
		if allStats[i].Season != allStats[j].Season {
			return allStats[i].Season < allStats[j].Season
		}
		if allStats[i].Week != allStats[j].Week {
			return allStats[i].Week < allStats[j].Week
		}
		return allStats[i].PlayerID < allStats[j].PlayerID
	})

	// Write CSV
	outputFile := filepath.Join(t.outputDir, "player_stats.csv")
	if err := t.writeCSV(outputFile, allStats); err != nil {
		return fmt.Errorf("failed to write CSV: %w", err)
	}

	return nil
}

// findWeekFiles recursively finds all week_*.json files
func (t *Transformer) findWeekFiles() ([]string, error) {
	var files []string

	err := filepath.Walk(t.inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasPrefix(filepath.Base(path), "week_") && strings.HasSuffix(path, ".json") {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}

// loadWeekFile loads a single week JSON file and returns all player stats
func (t *Transformer) loadWeekFile(filename string) ([]PlayerWeekStats, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var data WeekData
	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return nil, err
	}

	// Flatten positions map into single slice
	var stats []PlayerWeekStats
	for _, posStats := range data.Positions {
		stats = append(stats, posStats...)
	}

	return stats, nil
}

// writeCSV writes player stats to CSV in our standard format
func (t *Transformer) writeCSV(filename string, stats []PlayerWeekStats) error {
	// Create output directory
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return err
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"game_id", "week", "date", "team", "opponent",
		"player_id", "player_name", "position",
		"targets", "receptions", "receiving_yards", "air_yards", "snap_percent",
		"home",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data rows
	for _, stat := range stats {
		// Skip if no games played
		if stat.GamesPlayed() == 0 {
			continue
		}

		// Construct standardized game_id if Sleeper's is missing or non-standard
		gameID := stat.GameID
		if gameID == "" {
			gameID = constructGameID(stat.Season, stat.Week, stat.Team, stat.Opponent)
		}

		// Parse date
		date := stat.Date
		if date == "" {
			date = "1970-01-01" // Default if missing
		}

		// Determine home/away (heuristic: if no explicit data, mark as unknown)
		home := "false" // Default to away if unknown

		record := []string{
			gameID,
			strconv.Itoa(stat.Week),
			date,
			stat.Team,
			stat.Opponent,
			stat.PlayerID,
			stat.FullName(),
			stat.Player.Position,
			fmt.Sprintf("%.0f", stat.Targets()),
			fmt.Sprintf("%.0f", stat.Receptions()),
			fmt.Sprintf("%.2f", stat.ReceivingYards()),
			fmt.Sprintf("%.2f", stat.AirYards()),
			fmt.Sprintf("%.4f", stat.SnapPercentage()),
			home,
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

// constructGameID creates a standardized game ID
// Format: SEASON_WEEK_TEAM1_TEAM2 (alphabetically sorted for consistency)
func constructGameID(season string, week int, team1, team2 string) string {
	teams := []string{team1, team2}
	sort.Strings(teams)
	return fmt.Sprintf("%s_%02d_%s_%s", season, week, teams[0], teams[1])
}

// ParseDate attempts to parse various date formats
func ParseDate(dateStr string) (time.Time, error) {
	formats := []string{
		"2006-01-02",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05-07:00",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}
