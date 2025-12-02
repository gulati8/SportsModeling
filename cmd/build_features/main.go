package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"nfl-receiving-model/internal/features"
	"nfl-receiving-model/internal/ingest"
)

func main() {
	log.Println("Starting NFL Receiving Yards feature builder...")

	// Set up data paths - can be overridden by environment variables
	dataRoot := os.Getenv("DATA_ROOT")
	if dataRoot == "" {
		dataRoot = "data"
	}

	rawPath := filepath.Join(dataRoot, "raw")
	processedPath := filepath.Join(dataRoot, "processed")

	// Ensure output directory exists
	if err := os.MkdirAll(processedPath, 0755); err != nil {
		log.Fatalf("Failed to create processed directory: %v", err)
	}

	// Define input file paths
	playerStatsPath := filepath.Join(rawPath, "player_stats.csv")
	teamStatsPath := filepath.Join(rawPath, "team_game_stats.csv")
	defStatsPath := filepath.Join(rawPath, "defense_stats.csv")
	marketLinesPath := filepath.Join(rawPath, "market_lines.csv")

	log.Println("Loading raw data files...")

	// Load all data sources
	log.Printf("  Loading player stats from %s", playerStatsPath)
	playerStats, err := ingest.LoadPlayerStats(playerStatsPath)
	if err != nil {
		log.Fatalf("Failed to load player stats: %v", err)
	}
	log.Printf("  Loaded %d player-game records", len(playerStats))

	log.Printf("  Loading team game stats from %s", teamStatsPath)
	teamStats, err := ingest.LoadTeamGameStats(teamStatsPath)
	if err != nil {
		log.Fatalf("Failed to load team stats: %v", err)
	}
	log.Printf("  Loaded %d team-game records", len(teamStats))

	log.Printf("  Loading defense stats from %s", defStatsPath)
	defStats, err := ingest.LoadDefenseStats(defStatsPath)
	if err != nil {
		log.Fatalf("Failed to load defense stats: %v", err)
	}
	log.Printf("  Loaded %d defense records", len(defStats))

	log.Printf("  Loading market lines from %s", marketLinesPath)
	marketLines, err := ingest.LoadMarketLines(marketLinesPath)
	if err != nil {
		log.Fatalf("Failed to load market lines: %v", err)
	}
	log.Printf("  Loaded %d market line records", len(marketLines))

	// Build features
	log.Println("\nBuilding features (joins + rolling stats)...")
	builder := features.NewBuilder(playerStats, teamStats, defStats, marketLines)
	modelFeatures, err := builder.BuildFeatures()
	if err != nil {
		log.Fatalf("Failed to build features: %v", err)
	}
	log.Printf("  Generated %d feature rows", len(modelFeatures))

	// Write output
	outputPath := filepath.Join(processedPath, "training_data.csv")
	log.Printf("\nWriting training data to %s", outputPath)
	if err := features.WriteFeaturesToCSV(modelFeatures, outputPath); err != nil {
		log.Fatalf("Failed to write features: %v", err)
	}

	log.Println("✓ Feature engineering complete!")
	fmt.Printf("\nTraining data ready at: %s\n", outputPath)
	fmt.Printf("Total rows: %d\n", len(modelFeatures))
}
