package features

import (
	"fmt"
	"sort"

	"nfl-receiving-model/internal/ingest"
	"nfl-receiving-model/internal/models"
)

// Builder orchestrates feature engineering by joining data sources and computing rolling features
type Builder struct {
	playerStats []ingest.PlayerStatsRow
	teamStats   map[string]models.TeamGameStats
	defStats    map[string]models.DefenseStats
	marketLines map[string]models.MarketLines
}

// NewBuilder creates a new feature builder with all necessary data sources loaded
func NewBuilder(
	playerStats []ingest.PlayerStatsRow,
	teamStats map[string]models.TeamGameStats,
	defStats map[string]models.DefenseStats,
	marketLines map[string]models.MarketLines,
) *Builder {
	return &Builder{
		playerStats: playerStats,
		teamStats:   teamStats,
		defStats:    defStats,
		marketLines: marketLines,
	}
}

// BuildFeatures generates the complete ModelFeatures dataset with all joins and rolling stats
// This is the main entry point for feature engineering
func (b *Builder) BuildFeatures() ([]models.ModelFeatures, error) {
	// First, sort player stats by player ID and week for proper rolling feature calculation
	sort.Slice(b.playerStats, func(i, j int) bool {
		if b.playerStats[i].PlayerID != b.playerStats[j].PlayerID {
			return b.playerStats[i].PlayerID < b.playerStats[j].PlayerID
		}
		return b.playerStats[i].Week < b.playerStats[j].Week
	})

	var features []models.ModelFeatures

	// Track player history for rolling calculations
	// Key: playerID, Value: slice of their games in chronological order
	playerHistory := make(map[string][]ingest.PlayerStatsRow)

	for _, pstat := range b.playerStats {
		// Build the base feature row by joining all data sources
		feature := models.ModelFeatures{
			PlayerGame:     pstat.PlayerGame,
			ReceivingStats: pstat.ReceivingStats,
		}

		// Join market context (spread, total, implied team total)
		if lines, ok := b.marketLines[pstat.GameID]; ok {
			feature.MarketContext = b.computeMarketContext(lines, pstat.Team, pstat.Home)
		}

		// Join opponent defense stats
		// Defense stats are keyed by week and the defensive team (which is the opponent)
		defKey := fmt.Sprintf("%d_%s", pstat.Week, pstat.Opponent)
		if def, ok := b.defStats[defKey]; ok {
			feature.OpponentDefense = models.OpponentDefense{
				EPAPassAllowed:        def.EPAPassAllowed,
				PassYdsAllowedPerGame: def.PassYdsAllowedPerGame,
				ExplosivePassRate:     def.ExplosivePassRate,
			}
		}

		// Compute rolling features based on player's historical games
		// CRITICAL: Only use games from weeks BEFORE the current week to avoid data leakage
		historicalGames := b.getHistoricalGames(playerHistory[pstat.PlayerID], pstat.Week, pstat.GameID)
		feature.RollingFeatures = b.computeRollingFeatures(historicalGames, pstat.Team, pstat.Week)

		features = append(features, feature)

		// Update player history for next iterations
		playerHistory[pstat.PlayerID] = append(playerHistory[pstat.PlayerID], pstat)
	}

	return features, nil
}

// computeMarketContext extracts market information and calculates implied team total
func (b *Builder) computeMarketContext(lines models.MarketLines, team string, isHome bool) models.MarketContext {
	// Determine the spread from the team's perspective
	// If home and spread is positive, home is favored
	// If away and spread is positive, away is underdog
	var teamSpread float64
	if isHome {
		teamSpread = lines.SpreadHome
	} else {
		teamSpread = -lines.SpreadHome // Flip for away team
	}

	// Compute implied team total using standard formula:
	// Implied Total = (Game Total + Spread) / 2  [for the favored team]
	// Implied Total = (Game Total - Spread) / 2  [for the underdog]
	impliedTotal := (lines.TotalPoints + teamSpread) / 2

	return models.MarketContext{
		Spread:           teamSpread,
		Total:            lines.TotalPoints,
		ImpliedTeamTotal: impliedTotal,
	}
}

// getHistoricalGames returns only games that occurred BEFORE the current week
// This prevents data leakage when computing rolling features
func (b *Builder) getHistoricalGames(allGames []ingest.PlayerStatsRow, currentWeek int, currentGameID string) []ingest.PlayerStatsRow {
	var historical []ingest.PlayerStatsRow
	for _, game := range allGames {
		// Only include games from earlier weeks (strict inequality to prevent leakage)
		if game.Week < currentWeek {
			historical = append(historical, game)
		}
	}
	return historical
}

// computeRollingFeatures calculates rolling/lagged statistics over the last 3 games
func (b *Builder) computeRollingFeatures(historicalGames []ingest.PlayerStatsRow, currentTeam string, currentWeek int) models.RollingFeatures {
	rolling := models.RollingFeatures{}

	if len(historicalGames) == 0 {
		return rolling // Return zeros for players with no history
	}

	// Take last 3 games (or fewer if player has less history)
	lookback := 3
	startIdx := len(historicalGames) - lookback
	if startIdx < 0 {
		startIdx = 0
	}
	recentGames := historicalGames[startIdx:]

	// Calculate simple rolling averages
	var totalTargets, totalYards, totalSnapPct, totalAirYards float64
	var teamPassAttempts float64
	gameCount := float64(len(recentGames))

	for _, game := range recentGames {
		totalTargets += float64(game.Targets)
		totalYards += game.ReceivingYards
		totalSnapPct += game.SnapPercent
		totalAirYards += game.AirYards

		// Get team pass attempts for target share calculation
		teamKey := game.GameID + "_" + game.Team
		if teamStat, ok := b.teamStats[teamKey]; ok {
			teamPassAttempts += float64(teamStat.PassAttempts)
		}
	}

	if gameCount > 0 {
		rolling.RollingYardsAvg = totalYards / gameCount
		rolling.SnapPctLast3 = totalSnapPct / gameCount

		// Target share = player targets / team pass attempts
		if teamPassAttempts > 0 {
			rolling.TargetShareLast3 = totalTargets / teamPassAttempts
		}

		// Air yards share (simplified - in reality you'd need team total air yards)
		// For now, we'll use player air yards as a proxy
		rolling.AirYardsShareLast3 = totalAirYards / gameCount
	}

	return rolling
}
