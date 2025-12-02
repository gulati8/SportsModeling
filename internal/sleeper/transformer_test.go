package sleeper

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConstructGameID(t *testing.T) {
	tests := []struct {
		name   string
		season string
		week   int
		team1  string
		team2  string
		want   string
	}{
		{
			name:   "teams alphabetically sorted",
			season: "2023",
			week:   1,
			team1:  "KC",
			team2:  "DET",
			want:   "2023_01_DET_KC",
		},
		{
			name:   "teams reversed",
			season: "2023",
			week:   1,
			team1:  "DET",
			team2:  "KC",
			want:   "2023_01_DET_KC",
		},
		{
			name:   "week padding",
			season: "2023",
			week:   9,
			team1:  "SF",
			team2:  "LA",
			want:   "2023_09_LA_SF",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := constructGameID(tt.season, tt.week, tt.team1, tt.team2)
			if got != tt.want {
				t.Errorf("constructGameID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseDate(t *testing.T) {
	tests := []struct {
		name    string
		dateStr string
		wantErr bool
	}{
		{
			name:    "standard format",
			dateStr: "2023-09-07",
			wantErr: false,
		},
		{
			name:    "with time",
			dateStr: "2023-09-07T14:30:00",
			wantErr: false,
		},
		{
			name:    "with timezone",
			dateStr: "2023-09-07T14:30:00-04:00",
			wantErr: false,
		},
		{
			name:    "UTC format",
			dateStr: "2023-09-07T14:30:00Z",
			wantErr: false,
		},
		{
			name:    "invalid format",
			dateStr: "09/07/2023",
			wantErr: true,
		},
		{
			name:    "garbage",
			dateStr: "not a date",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseDate(tt.dateStr)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseDate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTransformer_Transform(t *testing.T) {
	// Create temp directories for test
	tempDir := t.TempDir()
	inputDir := filepath.Join(tempDir, "input")
	outputDir := filepath.Join(tempDir, "output")

	// Create input directory structure
	seasonDir := filepath.Join(inputDir, "2023")
	if err := os.MkdirAll(seasonDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Copy test fixture
	fixtureData, err := os.ReadFile("testdata/week_sample.json")
	if err != nil {
		t.Fatalf("Failed to read fixture: %v", err)
	}

	weekFile := filepath.Join(seasonDir, "week_01.json")
	if err := os.WriteFile(weekFile, fixtureData, 0644); err != nil {
		t.Fatal(err)
	}

	// Run transformer
	transformer := NewTransformer(inputDir, outputDir)
	if err := transformer.Transform(); err != nil {
		t.Fatalf("Transform() failed: %v", err)
	}

	// Verify output file exists
	csvPath := filepath.Join(outputDir, "player_stats.csv")
	if _, err := os.Stat(csvPath); os.IsNotExist(err) {
		t.Errorf("Output CSV not created: %s", csvPath)
	}

	// Read and validate CSV content
	data, err := os.ReadFile(csvPath)
	if err != nil {
		t.Fatalf("Failed to read output CSV: %v", err)
	}

	content := string(data)

	// Check for header
	if !containsString(content, "game_id,week,date,team,opponent") {
		t.Error("CSV missing expected header")
	}

	// Check for Travis Kelce data
	if !containsString(content, "Travis Kelce") {
		t.Error("CSV missing Travis Kelce data")
	}

	// Check for Tyreek Hill data
	if !containsString(content, "Tyreek Hill") {
		t.Error("CSV missing Tyreek Hill data")
	}

	// Verify stats are present
	if !containsString(content, "75.00") { // Kelce yards
		t.Error("CSV missing receiving yards data")
	}
}

func TestTransformer_EmptyDirectory(t *testing.T) {
	tempDir := t.TempDir()

	transformer := NewTransformer(tempDir, tempDir)
	err := transformer.Transform()

	if err == nil {
		t.Error("Expected error for empty directory, got nil")
	}
}

// Helper function
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
