package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/tactical-intelligence/tactical-engine/internal/models"
)

// Client is a public API client for the Tactical Engine
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// New creates a new Tactical Engine client
func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Health checks the health of the tactical engine
func (c *Client) Health() (map[string]interface{}, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/health")
	if err != nil {
		return nil, fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result, nil
}

// IngestEvent sends a single event to the tactical engine
func (c *Client) IngestEvent(event models.OptaEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/v1/events",
		"application/json",
		bytes.NewReader(data),
	)
	if err != nil {
		return fmt.Errorf("failed to send event: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// GetStats retrieves processor statistics
func (c *Client) GetStats() (*models.ProcessorStats, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/v1/stats")
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}
	defer resp.Body.Close()

	var stats models.ProcessorStats
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return nil, fmt.Errorf("failed to decode stats: %w", err)
	}

	return &stats, nil
}

// ListDataSources lists available data sources
func (c *Client) ListDataSources() ([]string, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/v1/data/sources")
	if err != nil {
		return nil, fmt.Errorf("failed to list sources: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Sources []string `json:"sources"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Sources, nil
}

// GetCompetitions fetches available competitions
func (c *Client) GetCompetitions() ([]models.Competition, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/v1/data/competitions")
	if err != nil {
		return nil, fmt.Errorf("failed to get competitions: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Competitions []models.Competition `json:"competitions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Competitions, nil
}

// GetMatches fetches matches for a competition
func (c *Client) GetMatches(competitionID, seasonID string) ([]models.Match, error) {
	url := fmt.Sprintf("%s/api/v1/data/matches?competition_id=%s&season_id=%s",
		c.baseURL, competitionID, seasonID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get matches: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Matches []models.Match `json:"matches"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Matches, nil
}

// GetEvents fetches events for a match
func (c *Client) GetEvents(matchID string) ([]models.Event, error) {
	url := fmt.Sprintf("%s/api/v1/data/events?match_id=%s", c.baseURL, matchID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Events []models.Event `json:"events"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Events, nil
}
