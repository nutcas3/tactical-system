package datasource

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/tactical-intelligence/tactical-engine/internal/models"
)

// StatsBombClient handles StatsBomb API interactions
type StatsBombClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewStatsBombClient creates a new StatsBomb client
func NewStatsBombClient() *StatsBombClient {
	return &StatsBombClient{
		baseURL: "https://raw.githubusercontent.com/statsbomb/open-data/master/data",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetName returns the data source name
func (c *StatsBombClient) GetName() string {
	return "StatsBomb Open Data"
}

// IsAvailable checks if the data source is available
func (c *StatsBombClient) IsAvailable() bool {
	resp, err := c.httpClient.Get(c.baseURL + "/competitions.json")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

type statsBombCompetition struct {
	CompetitionID   int    `json:"competition_id"`
	CompetitionName string `json:"competition_name"`
	SeasonID        int    `json:"season_id"`
	SeasonName      string `json:"season_name"`
	CountryName     string `json:"country_name"`
}

type statsBombMatch struct {
	MatchID   int    `json:"match_id"`
	MatchDate string `json:"match_date"`
	HomeTeam  struct {
		TeamID   int    `json:"home_team_id"`
		TeamName string `json:"home_team_name"`
	} `json:"home_team"`
	AwayTeam struct {
		TeamID   int    `json:"away_team_id"`
		TeamName string `json:"away_team_name"`
	} `json:"away_team"`
	HomeScore   int `json:"home_score"`
	AwayScore   int `json:"away_score"`
	Competition struct {
		CompetitionID   int    `json:"competition_id"`
		CompetitionName string `json:"competition_name"`
	} `json:"competition"`
	Season struct {
		SeasonID   int    `json:"season_id"`
		SeasonName string `json:"season_name"`
	} `json:"season"`
}

type statsBombEvent struct {
	ID        string                 `json:"id"`
	Type      map[string]any `json:"type"`
	Player    map[string]any `json:"player,omitempty"`
	Team      map[string]any `json:"team"`
	Location  []float64              `json:"location,omitempty"`
	Pass      map[string]any `json:"pass,omitempty"`
	Shot      map[string]any `json:"shot,omitempty"`
	Timestamp string                 `json:"timestamp"`
}

// GetCompetitions fetches all available competitions
func (c *StatsBombClient) GetCompetitions() ([]models.Competition, error) {
	url := c.baseURL + "/competitions.json"
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch competitions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var sbComps []statsBombCompetition
	if err := json.Unmarshal(body, &sbComps); err != nil {
		return nil, fmt.Errorf("failed to parse competitions: %w", err)
	}

	competitions := make([]models.Competition, len(sbComps))
	for i, comp := range sbComps {
		competitions[i] = models.Competition{
			ID:         fmt.Sprintf("%d", comp.CompetitionID),
			Name:       comp.CompetitionName,
			Country:    comp.CountryName,
			Season:     comp.SeasonName,
			DataSource: "statsbomb",
		}
	}

	return competitions, nil
}

// GetMatches fetches matches for a competition and season
func (c *StatsBombClient) GetMatches(competitionID, seasonID string) ([]models.Match, error) {
	url := fmt.Sprintf("%s/matches/%s/%s.json", c.baseURL, competitionID, seasonID)
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch matches: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var sbMatches []statsBombMatch
	if err := json.Unmarshal(body, &sbMatches); err != nil {
		return nil, fmt.Errorf("failed to parse matches: %w", err)
	}

	matches := make([]models.Match, len(sbMatches))
	for i, m := range sbMatches {
		matchDate, _ := time.Parse("2006-01-02", m.MatchDate)
		
		matches[i] = models.Match{
			ID:          fmt.Sprintf("%d", m.MatchID),
			HomeTeam:    m.HomeTeam.TeamName,
			AwayTeam:    m.AwayTeam.TeamName,
			Competition: m.Competition.CompetitionName,
			Season:      m.Season.SeasonName,
			Date:        matchDate,
			HomeScore:   m.HomeScore,
			AwayScore:   m.AwayScore,
			DataSource:  "statsbomb",
		}
	}

	return matches, nil
}

// GetEvents fetches events for a specific match
func (c *StatsBombClient) GetEvents(matchID string) ([]models.Event, error) {
	url := fmt.Sprintf("%s/events/%s.json", c.baseURL, matchID)
	
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch events: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var sbEvents []statsBombEvent
	if err := json.Unmarshal(body, &sbEvents); err != nil {
		return nil, fmt.Errorf("failed to parse events: %w", err)
	}

	events := make([]models.Event, 0, len(sbEvents))
	for _, e := range sbEvents {
		event := c.convertEvent(e)
		events = append(events, event)
	}

	return events, nil
}

func (c *StatsBombClient) convertEvent(sbEvent statsBombEvent) models.Event {
	event := models.Event{
		ID:       sbEvent.ID,
		Metadata: make(models.Metadata),
	}

	if eventType, ok := sbEvent.Type["name"].(string); ok {
		event.Type = eventType
	}

	if sbEvent.Player != nil {
		if playerID, ok := sbEvent.Player["id"].(float64); ok {
			event.PlayerID = fmt.Sprintf("%.0f", playerID)
		}
	}

	if teamID, ok := sbEvent.Team["id"].(float64); ok {
		event.TeamID = fmt.Sprintf("%.0f", teamID)
	}

	if len(sbEvent.Location) >= 2 {
		event.X = (sbEvent.Location[0] / 120.0) * 105.0
		event.Y = (sbEvent.Location[1] / 80.0) * 68.0
	}

	if sbEvent.Pass != nil {
		if endLoc, ok := sbEvent.Pass["end_location"].([]any); ok && len(endLoc) >= 2 {
			if x, ok := endLoc[0].(float64); ok {
				endX := (x / 120.0) * 105.0
				event.EndX = &endX
			}
			if y, ok := endLoc[1].(float64); ok {
				endY := (y / 80.0) * 68.0
				event.EndY = &endY
			}
		}
		if outcome, ok := sbEvent.Pass["outcome"].(map[string]any); ok {
			if name, ok := outcome["name"].(string); ok {
				event.Outcome = name
			}
		} else {
			event.Outcome = "successful"
		}
	}

	if sbEvent.Shot != nil {
		if outcome, ok := sbEvent.Shot["outcome"].(map[string]any); ok {
			if name, ok := outcome["name"].(string); ok {
				event.Outcome = name
			}
		}
		if xg, ok := sbEvent.Shot["statsbomb_xg"].(float64); ok {
			event.Metadata["xg"] = xg
		}
	}

	timestamp := fmt.Sprintf("00:%s", sbEvent.Timestamp)
	if t, err := time.Parse("15:04:05.000", timestamp); err == nil {
		event.Timestamp = t
	}

	return event
}
