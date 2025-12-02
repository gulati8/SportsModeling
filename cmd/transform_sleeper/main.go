package main

import (
	"flag"
	"log"
	"os"

	"nfl-receiving-model/internal/sleeper"
)

func main() {
	// Command-line flags
	var (
		inputDir  = flag.String("input", "data/raw/sleeper", "Input directory with Sleeper JSON files")
		outputDir = flag.String("output", "data/raw", "Output directory for CSV files")
	)
	flag.Parse()

	logger := log.New(os.Stdout, "[transform-sleeper] ", log.LstdFlags)

	logger.Printf("Starting Sleeper data transformation")
	logger.Printf("  Input:  %s", *inputDir)
	logger.Printf("  Output: %s", *outputDir)

	transformer := sleeper.NewTransformer(*inputDir, *outputDir)

	if err := transformer.Transform(); err != nil {
		logger.Fatalf("Transformation failed: %v", err)
	}

	logger.Println("✓ Transformation complete!")
	logger.Printf("  Output: %s/player_stats.csv", *outputDir)
}
