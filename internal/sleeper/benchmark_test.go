package sleeper

import (
	"testing"
)

// BenchmarkSnapPercentage tests performance of snap percentage calculation
func BenchmarkSnapPercentage(b *testing.B) {
	p := &PlayerWeekStats{
		Stats: map[string]float64{
			"off_snp":    55.0,
			"tm_off_snp": 70.0,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = p.SnapPercentage()
	}
}

// BenchmarkStatAccessors tests performance of stat accessor methods
func BenchmarkStatAccessors(b *testing.B) {
	p := &PlayerWeekStats{
		Stats: map[string]float64{
			"rec_tgt":     8.0,
			"rec":         6.0,
			"rec_yd":      75.5,
			"rec_air_yd":  68.0,
			"off_snp":     55.0,
			"tm_off_snp":  70.0,
			"gp":          1.0,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = p.Targets()
		_ = p.Receptions()
		_ = p.ReceivingYards()
		_ = p.AirYards()
		_ = p.OffensiveSnaps()
		_ = p.TeamOffensiveSnaps()
		_ = p.GamesPlayed()
	}
}

// BenchmarkConstructGameID tests performance of game ID construction
func BenchmarkConstructGameID(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = constructGameID("2023", 1, "KC", "DET")
	}
}

// BenchmarkFullName tests performance of name concatenation
func BenchmarkFullName(b *testing.B) {
	p := &PlayerWeekStats{
		Player: PlayerInfo{
			FirstName: "Travis",
			LastName:  "Kelce",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = p.FullName()
	}
}
