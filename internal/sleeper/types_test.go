package sleeper

import (
	"testing"
)

func TestPlayerWeekStats_GetStat(t *testing.T) {
	tests := []struct {
		name string
		stats map[string]float64
		key   string
		want  float64
	}{
		{
			name:  "existing stat",
			stats: map[string]float64{"rec_tgt": 8.0},
			key:   "rec_tgt",
			want:  8.0,
		},
		{
			name:  "missing stat returns zero",
			stats: map[string]float64{},
			key:   "rec_tgt",
			want:  0.0,
		},
		{
			name:  "nil stats map",
			stats: nil,
			key:   "rec_tgt",
			want:  0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &PlayerWeekStats{Stats: tt.stats}
			got := p.GetStat(tt.key)
			if got != tt.want {
				t.Errorf("GetStat() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPlayerWeekStats_StatAccessors(t *testing.T) {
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

	tests := []struct {
		name string
		got  float64
		want float64
	}{
		{"Targets", p.Targets(), 8.0},
		{"Receptions", p.Receptions(), 6.0},
		{"ReceivingYards", p.ReceivingYards(), 75.5},
		{"AirYards", p.AirYards(), 68.0},
		{"OffensiveSnaps", p.OffensiveSnaps(), 55.0},
		{"TeamOffensiveSnaps", p.TeamOffensiveSnaps(), 70.0},
		{"GamesPlayed", p.GamesPlayed(), 1.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.want)
			}
		})
	}
}

func TestPlayerWeekStats_SnapPercentage(t *testing.T) {
	tests := []struct {
		name       string
		offSnp     float64
		tmOffSnp   float64
		wantPct    float64
	}{
		{
			name:     "normal calculation",
			offSnp:   55.0,
			tmOffSnp: 70.0,
			wantPct:  0.7857142857142857,
		},
		{
			name:     "100 percent",
			offSnp:   70.0,
			tmOffSnp: 70.0,
			wantPct:  1.0,
		},
		{
			name:     "zero team snaps",
			offSnp:   55.0,
			tmOffSnp: 0.0,
			wantPct:  0.0,
		},
		{
			name:     "both zero",
			offSnp:   0.0,
			tmOffSnp: 0.0,
			wantPct:  0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &PlayerWeekStats{
				Stats: map[string]float64{
					"off_snp":    tt.offSnp,
					"tm_off_snp": tt.tmOffSnp,
				},
			}
			got := p.SnapPercentage()
			if got != tt.wantPct {
				t.Errorf("SnapPercentage() = %v, want %v", got, tt.wantPct)
			}
		})
	}
}

func TestPlayerWeekStats_FullName(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
		want      string
	}{
		{
			name:      "normal name",
			firstName: "Travis",
			lastName:  "Kelce",
			want:      "Travis Kelce",
		},
		{
			name:      "empty first name",
			firstName: "",
			lastName:  "Smith",
			want:      " Smith",
		},
		{
			name:      "empty last name",
			firstName: "John",
			lastName:  "",
			want:      "John ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &PlayerWeekStats{
				Player: PlayerInfo{
					FirstName: tt.firstName,
					LastName:  tt.lastName,
				},
			}
			got := p.FullName()
			if got != tt.want {
				t.Errorf("FullName() = %q, want %q", got, tt.want)
			}
		})
	}
}
