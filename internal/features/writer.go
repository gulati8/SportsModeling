package features

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"nfl-receiving-model/internal/models"
)

// WriteFeaturesToCSV writes ModelFeatures to a CSV file suitable for ML training
// Output format matches what the Python training script expects
func WriteFeaturesToCSV(features []models.ModelFeatures, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header row
	header := []string{
		"player_id", "player_name", "position", "team", "opponent", "week", "game_id", "date", "home",
		"receiving_yards", // LABEL
		"targets", "receptions", "snap_percent", "air_yards",
		"spread", "total", "implied_team_total",
		"epa_pass_allowed", "pass_yds_allowed_per_game", "explosive_pass_rate",
		"target_share_last3", "air_yards_share_last3", "snap_pct_last3", "rolling_yards_avg",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Write data rows
	for _, f := range features {
		record := []string{
			f.PlayerID,
			f.PlayerName,
			f.Position,
			f.Team,
			f.Opponent,
			strconv.Itoa(f.Week),
			f.GameID,
			f.Date.Format("2006-01-02"),
			strconv.FormatBool(f.Home),
			// Label
			fmt.Sprintf("%.2f", f.ReceivingYards),
			// Basic stats
			strconv.Itoa(f.Targets),
			strconv.Itoa(f.Receptions),
			fmt.Sprintf("%.4f", f.SnapPercent),
			fmt.Sprintf("%.2f", f.AirYards),
			// Market context
			fmt.Sprintf("%.2f", f.Spread),
			fmt.Sprintf("%.2f", f.Total),
			fmt.Sprintf("%.2f", f.ImpliedTeamTotal),
			// Opponent defense
			fmt.Sprintf("%.4f", f.EPAPassAllowed),
			fmt.Sprintf("%.2f", f.PassYdsAllowedPerGame),
			fmt.Sprintf("%.4f", f.ExplosivePassRate),
			// Rolling features
			fmt.Sprintf("%.4f", f.TargetShareLast3),
			fmt.Sprintf("%.4f", f.AirYardsShareLast3),
			fmt.Sprintf("%.4f", f.SnapPctLast3),
			fmt.Sprintf("%.2f", f.RollingYardsAvg),
		}

		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	return nil
}
