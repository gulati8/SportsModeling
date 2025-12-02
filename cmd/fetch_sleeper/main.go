package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"nfl-receiving-model/internal/sleeper"
)

func main() {
	// Command-line flags
	var (
		seasonsStr  = flag.String("seasons", "2023", "Comma-separated list of seasons (e.g., '2022,2023')")
		weeksStr    = flag.String("weeks", "", "Comma-separated list of weeks (default: all 18 weeks)")
		outputDir   = flag.String("output", "data/raw/sleeper", "Output directory for JSON files")
		numWorkers  = flag.Int("workers", 10, "Number of parallel workers")
		fetchPlayers = flag.Bool("players", true, "Fetch player directory")
	)
	flag.Parse()

	logger := log.New(os.Stdout, "[fetch-sleeper] ", log.LstdFlags)

	// Parse seasons
	seasons, err := parseIntList(*seasonsStr)
	if err != nil {
		logger.Fatalf("Invalid seasons: %v", err)
	}

	// Parse weeks (optional)
	var weeks []int
	if *weeksStr != "" {
		weeks, err = parseIntList(*weeksStr)
		if err != nil {
			logger.Fatalf("Invalid weeks: %v", err)
		}
	}

	logger.Printf("Starting Sleeper data fetch")
	logger.Printf("  Seasons: %v", seasons)
	if len(weeks) > 0 {
		logger.Printf("  Weeks: %v", weeks)
	} else {
		logger.Printf("  Weeks: all (1-18)")
	}
	logger.Printf("  Workers: %d", *numWorkers)
	logger.Printf("  Output: %s", *outputDir)

	// Create fetcher
	fetcher := sleeper.NewFetcher(*numWorkers, logger)
	defer fetcher.Close()

	// Fetch player directory if requested
	if *fetchPlayers {
		players, err := fetcher.FetchPlayerDirectory()
		if err != nil {
			logger.Fatalf("Failed to fetch players: %v", err)
		}

		playersFile := filepath.Join(*outputDir, "players_cache.json")
		if err := saveJSON(playersFile, players); err != nil {
			logger.Fatalf("Failed to save players: %v", err)
		}
		logger.Printf("Saved player directory to %s", playersFile)
	}

	// Fetch stats
	results, err := fetcher.FetchSeasons(seasons, weeks)
	if err != nil {
		logger.Printf("WARNING: Fetch completed with errors: %v", err)
	}

	// Save results
	logger.Println("Saving results...")
	if err := saveResults(*outputDir, results); err != nil {
		logger.Fatalf("Failed to save results: %v", err)
	}

	logger.Println("✓ Fetch complete!")
}

// parseIntList parses a comma-separated list of integers
func parseIntList(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		num, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("invalid number '%s': %w", part, err)
		}
		result = append(result, num)
	}

	return result, nil
}

// saveResults saves fetched data to JSON files organized by season/week
func saveResults(baseDir string, results map[int]map[int]map[string][]sleeper.PlayerWeekStats) error {
	for season, weekData := range results {
		seasonDir := filepath.Join(baseDir, fmt.Sprintf("%d", season))
		if err := os.MkdirAll(seasonDir, 0755); err != nil {
			return fmt.Errorf("failed to create season dir: %w", err)
		}

		for week, positionData := range weekData {
			weekData := map[string]interface{}{
				"season":    season,
				"week":      week,
				"positions": positionData,
			}

			filename := filepath.Join(seasonDir, fmt.Sprintf("week_%02d.json", week))
			if err := saveJSON(filename, weekData); err != nil {
				return fmt.Errorf("failed to save week %d: %w", week, err)
			}
		}
	}

	return nil
}

// saveJSON saves data to a JSON file with pretty formatting
func saveJSON(filename string, data interface{}) error {
	// Create directory if needed
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}
