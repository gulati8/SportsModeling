package sleeper

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	BaseURL       = "https://api.sleeper.app"
	MaxRetries    = 3
	RetryDelay    = time.Second
	RateLimitRPS  = 16 // Stay well under 1000/min limit (16*60 = 960)
	RequestTimeout = 30 * time.Second
)

// Client handles API requests to Sleeper with rate limiting and retries
type Client struct {
	httpClient  *http.Client
	rateLimiter *time.Ticker
	mu          sync.Mutex
}

// NewClient creates a Sleeper API client with rate limiting
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: RequestTimeout,
		},
		rateLimiter: time.NewTicker(time.Second / RateLimitRPS),
	}
}

// Close releases resources
func (c *Client) Close() {
	c.rateLimiter.Stop()
}

// get performs a rate-limited HTTP GET request with retries
func (c *Client) get(url string) ([]byte, error) {
	var lastErr error

	for attempt := 0; attempt <= MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(RetryDelay * time.Duration(attempt))
		}

		// Rate limiting
		<-c.rateLimiter.C

		resp, err := c.httpClient.Get(url)
		if err != nil {
			lastErr = fmt.Errorf("http request failed: %w", err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusTooManyRequests {
			lastErr = fmt.Errorf("rate limited")
			time.Sleep(5 * time.Second) // Back off more for rate limits
			continue
		}

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("unexpected status code: %d", resp.StatusCode)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = fmt.Errorf("failed to read response: %w", err)
			continue
		}

		return body, nil
	}

	return nil, fmt.Errorf("failed after %d attempts: %w", MaxRetries, lastErr)
}

// FetchAllPlayers fetches the complete NFL player directory
func (c *Client) FetchAllPlayers() (map[string]Player, error) {
	url := fmt.Sprintf("%s/v1/players/nfl", BaseURL)

	body, err := c.get(url)
	if err != nil {
		return nil, err
	}

	var players map[string]Player
	if err := json.Unmarshal(body, &players); err != nil {
		return nil, fmt.Errorf("failed to parse players: %w", err)
	}

	return players, nil
}

// FetchWeeklyStats fetches stats for a specific position, season, and week
func (c *Client) FetchWeeklyStats(season int, week int, position string) ([]PlayerWeekStats, error) {
	url := fmt.Sprintf("%s/stats/nfl/%d/%d?season_type=regular&position=%s",
		BaseURL, season, week, position)

	body, err := c.get(url)
	if err != nil {
		return nil, err
	}

	var stats []PlayerWeekStats
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, fmt.Errorf("failed to parse stats: %w", err)
	}

	return stats, nil
}

// FetchSeasonStats fetches aggregate season stats for a position
func (c *Client) FetchSeasonStats(season int, position string) ([]PlayerSeasonStats, error) {
	url := fmt.Sprintf("%s/stats/nfl/%d?season_type=regular&position=%s",
		BaseURL, season, position)

	body, err := c.get(url)
	if err != nil {
		return nil, err
	}

	var stats []PlayerSeasonStats
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, fmt.Errorf("failed to parse season stats: %w", err)
	}

	return stats, nil
}
