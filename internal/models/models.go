package models

import "time"

// PlayerGame represents the basic context of a player in a specific game
type PlayerGame struct {
	PlayerID   string    `csv:"player_id"`
	PlayerName string    `csv:"player_name"`
	Position   string    `csv:"position"`
	Team       string    `csv:"team"`
	Opponent   string    `csv:"opponent"`
	Week       int       `csv:"week"`
	GameID     string    `csv:"game_id"`
	Date       time.Time `csv:"date"`
	Home       bool      `csv:"home"`
}

// ReceivingStats represents receiving performance metrics for a player in a game
type ReceivingStats struct {
	Targets        int     `csv:"targets"`
	Receptions     int     `csv:"receptions"`
	ReceivingYards float64 `csv:"receiving_yards"` // This is also our ML label
	AirYards       float64 `csv:"air_yards"`
	SnapPercent    float64 `csv:"snap_percent"`
}

// MarketContext represents betting market information for a game
type MarketContext struct {
	Spread           float64 `csv:"spread"`
	Total            float64 `csv:"total"`
	ImpliedTeamTotal float64 `csv:"implied_team_total"`
}

// OpponentDefense represents defensive metrics for the opposing team
type OpponentDefense struct {
	EPAPassAllowed        float64 `csv:"epa_pass_allowed"`
	PassYdsAllowedPerGame float64 `csv:"pass_yds_allowed_per_game"`
	ExplosivePassRate     float64 `csv:"explosive_pass_rate"`
}

// RollingFeatures represents player-specific rolling/lagged statistics
type RollingFeatures struct {
	TargetShareLast3   float64 `csv:"target_share_last3"`
	AirYardsShareLast3 float64 `csv:"air_yards_share_last3"`
	SnapPctLast3       float64 `csv:"snap_pct_last3"`
	RollingYardsAvg    float64 `csv:"rolling_yards_avg"`
}

// ModelFeatures is the complete ML row representation combining all feature groups
// This struct embeds all the component structs for a clean, composable design
type ModelFeatures struct {
	PlayerGame
	ReceivingStats
	MarketContext
	OpponentDefense
	RollingFeatures
}

// TeamGameStats represents team-level offensive metrics for a game
type TeamGameStats struct {
	GameID        string  `csv:"game_id"`
	Week          int     `csv:"week"`
	Team          string  `csv:"team"`
	Opponent      string  `csv:"opponent"`
	PassAttempts  int     `csv:"pass_attempts"`
	RushAttempts  int     `csv:"rush_attempts"`
	TotalPlays    int     `csv:"total_plays"`
	EPAPerPass    float64 `csv:"epa_per_pass"`
	EPAPerPlay    float64 `csv:"epa_per_play"`
}

// DefenseStats represents defensive metrics for a team in a given week
// Used to understand how good/bad the opposing defense is
type DefenseStats struct {
	Week                  int     `csv:"week"`
	Team                  string  `csv:"team"` // The defensive team
	PassYdsAllowedPerGame float64 `csv:"pass_yds_allowed_per_game"`
	EPAPassAllowed        float64 `csv:"epa_pass_allowed"`
	ExplosivePassRate     float64 `csv:"explosive_pass_rate_allowed"`
}

// MarketLines represents betting lines for a game
type MarketLines struct {
	GameID       string  `csv:"game_id"`
	Week         int     `csv:"week"`
	HomeTeam     string  `csv:"home_team"`
	AwayTeam     string  `csv:"away_team"`
	SpreadHome   float64 `csv:"spread_for_home_team"` // Positive means home favored
	TotalPoints  float64 `csv:"total_points"`
}
