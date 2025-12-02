package sleeper

import (
	"fmt"
	"log"
	"sync"
)

const (
	// Positions we care about for receiving stats
	PositionWR = "WR"
	PositionTE = "TE"
	PositionRB = "RB"

	RegularSeasonWeeks = 18
)

var ReceivingPositions = []string{PositionWR, PositionTE, PositionRB}

// FetchJob represents a single fetch task
type FetchJob struct {
	Season   int
	Week     int
	Position string
}

// FetchResult contains the result of a fetch operation
type FetchResult struct {
	Job    FetchJob
	Stats  []PlayerWeekStats
	Error  error
}

// Fetcher coordinates parallel data fetching from Sleeper API
type Fetcher struct {
	client     *Client
	numWorkers int
	logger     *log.Logger
}

// NewFetcher creates a new parallelized fetcher
func NewFetcher(numWorkers int, logger *log.Logger) *Fetcher {
	if numWorkers <= 0 {
		numWorkers = 5 // Default to 5 workers
	}
	return &Fetcher{
		client:     NewClient(),
		numWorkers: numWorkers,
		logger:     logger,
	}
}

// Close releases resources
func (f *Fetcher) Close() {
	f.client.Close()
}

// FetchSeasons fetches data for multiple seasons in parallel
// Returns a map of season -> week -> position -> stats
func (f *Fetcher) FetchSeasons(seasons []int, weeks []int) (map[int]map[int]map[string][]PlayerWeekStats, error) {
	// Default to all weeks if not specified
	if len(weeks) == 0 {
		weeks = make([]int, RegularSeasonWeeks)
		for i := 0; i < RegularSeasonWeeks; i++ {
			weeks[i] = i + 1
		}
	}

	// Generate all jobs
	jobs := make([]FetchJob, 0, len(seasons)*len(weeks)*len(ReceivingPositions))
	for _, season := range seasons {
		for _, week := range weeks {
			for _, position := range ReceivingPositions {
				jobs = append(jobs, FetchJob{
					Season:   season,
					Week:     week,
					Position: position,
				})
			}
		}
	}

	f.logger.Printf("Fetching %d jobs using %d workers", len(jobs), f.numWorkers)

	// Create channels
	jobChan := make(chan FetchJob, len(jobs))
	resultChan := make(chan FetchResult, len(jobs))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < f.numWorkers; i++ {
		wg.Add(1)
		go f.worker(i, jobChan, resultChan, &wg)
	}

	// Send jobs
	for _, job := range jobs {
		jobChan <- job
	}
	close(jobChan)

	// Wait for workers to finish
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	results := make(map[int]map[int]map[string][]PlayerWeekStats)
	completed := 0
	errors := 0

	for result := range resultChan {
		completed++

		if result.Error != nil {
			f.logger.Printf("ERROR: %d Week %d %s: %v",
				result.Job.Season, result.Job.Week, result.Job.Position, result.Error)
			errors++
			continue
		}

		// Initialize nested maps if needed
		if results[result.Job.Season] == nil {
			results[result.Job.Season] = make(map[int]map[string][]PlayerWeekStats)
		}
		if results[result.Job.Season][result.Job.Week] == nil {
			results[result.Job.Season][result.Job.Week] = make(map[string][]PlayerWeekStats)
		}

		results[result.Job.Season][result.Job.Week][result.Job.Position] = result.Stats

		if completed%10 == 0 || completed == len(jobs) {
			f.logger.Printf("Progress: %d/%d jobs completed (%d errors)",
				completed, len(jobs), errors)
		}
	}

	if errors > 0 {
		return results, fmt.Errorf("completed with %d errors out of %d jobs", errors, len(jobs))
	}

	return results, nil
}

// worker processes fetch jobs from the job channel
func (f *Fetcher) worker(id int, jobs <-chan FetchJob, results chan<- FetchResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		stats, err := f.client.FetchWeeklyStats(job.Season, job.Week, job.Position)

		result := FetchResult{
			Job:   job,
			Stats: stats,
			Error: err,
		}

		results <- result

		if err == nil {
			f.logger.Printf("Worker %d: Fetched %d Week %d %s (%d players)",
				id, job.Season, job.Week, job.Position, len(stats))
		}
	}
}

// FetchPlayerDirectory fetches the complete player directory
func (f *Fetcher) FetchPlayerDirectory() (map[string]Player, error) {
	f.logger.Println("Fetching NFL player directory...")
	players, err := f.client.FetchAllPlayers()
	if err != nil {
		return nil, err
	}
	f.logger.Printf("Fetched %d players", len(players))
	return players, nil
}
