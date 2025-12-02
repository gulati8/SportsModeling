package sleeper

// Player represents NFL player information from Sleeper API
type Player struct {
	PlayerID         string   `json:"player_id"`
	FirstName        string   `json:"first_name"`
	LastName         string   `json:"last_name"`
	Position         string   `json:"position"`
	Team             string   `json:"team"`
	FantasyPositions []string `json:"fantasy_positions"`
	Active           bool     `json:"active"`
	YearsExp         int      `json:"years_exp"`
	College          string   `json:"college"`
	Age              int      `json:"age"`
}

// PlayerWeekStats represents a player's stats for a specific week
type PlayerWeekStats struct {
	PlayerID   string            `json:"player_id"`
	Season     string            `json:"season"`
	Week       int               `json:"week"`
	SeasonType string            `json:"season_type"`
	Sport      string            `json:"sport"`
	Team       string            `json:"team"`
	Opponent   string            `json:"opponent"`
	GameID     string            `json:"game_id"`
	Date       string            `json:"date"`
	Player     PlayerInfo        `json:"player"`
	Stats      map[string]float64 `json:"stats"`
	Category   string            `json:"category"`
}

// PlayerInfo contains nested player details in stats response
type PlayerInfo struct {
	FirstName        string   `json:"first_name"`
	LastName         string   `json:"last_name"`
	Position         string   `json:"position"`
	Team             string   `json:"team"`
	FantasyPositions []string `json:"fantasy_positions"`
	YearsExp         int      `json:"years_exp"`
}

// PlayerSeasonStats represents season-long aggregate stats
type PlayerSeasonStats struct {
	PlayerID   string             `json:"player_id"`
	Season     string             `json:"season"`
	SeasonType string             `json:"season_type"`
	Sport      string             `json:"sport"`
	Team       string             `json:"team"`
	Player     PlayerInfo         `json:"player"`
	Stats      map[string]float64 `json:"stats"`
}

// Stats helpers to safely extract stat values

// GetStat safely extracts a stat value, returning 0 if not present
func (p *PlayerWeekStats) GetStat(key string) float64 {
	if val, ok := p.Stats[key]; ok {
		return val
	}
	return 0
}

// Commonly used stat accessors
func (p *PlayerWeekStats) Targets() float64        { return p.GetStat("rec_tgt") }
func (p *PlayerWeekStats) Receptions() float64     { return p.GetStat("rec") }
func (p *PlayerWeekStats) ReceivingYards() float64 { return p.GetStat("rec_yd") }
func (p *PlayerWeekStats) AirYards() float64       { return p.GetStat("rec_air_yd") }
func (p *PlayerWeekStats) OffensiveSnaps() float64 { return p.GetStat("off_snp") }
func (p *PlayerWeekStats) TeamOffensiveSnaps() float64 { return p.GetStat("tm_off_snp") }
func (p *PlayerWeekStats) GamesPlayed() float64    { return p.GetStat("gp") }

// SnapPercentage calculates snap percentage
func (p *PlayerWeekStats) SnapPercentage() float64 {
	tmSnaps := p.TeamOffensiveSnaps()
	if tmSnaps == 0 {
		return 0
	}
	return p.OffensiveSnaps() / tmSnaps
}

// FullName returns the player's full name
func (p *PlayerWeekStats) FullName() string {
	return p.Player.FirstName + " " + p.Player.LastName
}
