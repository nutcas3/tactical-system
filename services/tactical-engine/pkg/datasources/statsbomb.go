package datasources

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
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

// StatsBombCompetition represents a StatsBomb competition
type StatsBombCompetition struct {
	CompetitionID   int    `json:"competition_id"`
	CompetitionName string `json:"competition_name"`
	SeasonID        int    `json:"season_id"`
	SeasonName      string `json:"season_name"`
	CountryName     string `json:"country_name"`
}

// StatsBombMatch represents a StatsBomb match
type StatsBombMatch struct {
	MatchID       int       `json:"match_id"`
	MatchDate     string    `json:"match_date"`
	HomeTeam      TeamInfo  `json:"home_team"`
	AwayTeam      TeamInfo  `json:"away_team"`
	HomeScore     int       `json:"home_score"`
	AwayScore     int       `json:"away_score"`
	Competition   CompInfo  `json:"competition"`
	Season        SeasonInfo `json:"season"`
}

// TeamInfo represents team information
type TeamInfo struct {
	TeamID   int    `json:"home_team_id,omitempty"`
	TeamName string `json:"home_team_name,omitempty"`
}

// CompInfo represents competition information
type CompInfo struct {
	CompetitionID   int    `json:"competition_id"`
	CompetitionName string `json:"competition_name"`
}

// SeasonInfo represents season information
type SeasonInfo struct {
	SeasonID   int    `json:"season_id"`
	SeasonName string `json:"season_name"`
}

// StatsBombEvent represents a StatsBomb event
type StatsBombEvent struct {
	ID        string                 `json:"id"`
	Index     int                    `json:"index"`
	Period    int                    `json:"period"`
	Timestamp string                 `json:"timestamp"`
	Minute    int                    `json:"minute"`
	Second    int                    `json:"second"`
	Type      map[string]interface{} `json:"type"`
	Player    map[string]interface{} `json:"player,omitempty"`
	Team      map[string]interface{} `json:"team"`
	Location  []float64              `json:"location,omitempty"`
	Pass      map[string]interface{} `json:"pass,omitempty"`
	Shot      map[string]interface{} `json:"shot,omitempty"`
}

// GetCompetitions fetches all available competitions
func (c *StatsBombClient) GetCompetitions() ([]Competition, error) {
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

	var sbComps []StatsBombCompetition
	if err := json.Unmarshal(body, &sbComps); err != nil {
		return nil, fmt.Errorf("failed to parse competitions: %w", err)
	}

	competitions := make([]Competition, len(sbComps))
	for i, comp := range sbComps {
		competitions[i] = Competition{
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
func (c *StatsBombClient) GetMatches(competitionID, seasonID string) ([]Match, error) {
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

	var sbMatches []StatsBombMatch
	if err := json.Unmarshal(body, &sbMatches); err != nil {
		return nil, fmt.Errorf("failed to parse matches: %w", err)
	}

	matches := make([]Match, len(sbMatches))
	for i, m := range sbMatches {
		matchDate, _ := time.Parse("2006-01-02", m.MatchDate)
		
		matches[i] = Match{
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
func (c *StatsBombClient) GetEvents(matchID string) ([]Event, error) {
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

	var sbEvents []StatsBombEvent
	if err := json.Unmarshal(body, &sbEvents); err != nil {
		return nil, fmt.Errorf("failed to parse events: %w", err)
	}

	events := make([]Event, 0, len(sbEvents))
	for _, e := range sbEvents {
		event := c.convertEvent(e)
		events = append(events, event)
	}

	return events, nil
}

// convertEvent converts StatsBomb event to standard Event
func (c *StatsBombClient) convertEvent(sbEvent StatsBombEvent) Event {
	event := Event{
		ID:       sbEvent.ID,
		Metadata: make(Metadata),
	}

	// Extract type
	if eventType, ok := sbEvent.Type["name"].(string); ok {
		event.Type = eventType
	}

	// Extract player ID
	if sbEvent.Player != nil {
		if playerID, ok := sbEvent.Player["id"].(float64); ok {
			event.PlayerID = fmt.Sprintf("%.0f", playerID)
		}
	}

	// Extract team ID
	if teamID, ok := sbEvent.Team["id"].(float64); ok {
		event.TeamID = fmt.Sprintf("%.0f", teamID)
	}

	// Extract location (convert from 120x80 to 105x68)
	if len(sbEvent.Location) >= 2 {
		event.X = (sbEvent.Location[0] / 120.0) * 105.0
		event.Y = (sbEvent.Location[1] / 80.0) * 68.0
	}

	// Extract pass end location
	if sbEvent.Pass != nil {
		if endLoc, ok := sbEvent.Pass["end_location"].([]interface{}); ok && len(endLoc) >= 2 {
			if x, ok := endLoc[0].(float64); ok {
				endX := (x / 120.0) * 105.0
				event.EndX = &endX
			}
			if y, ok := endLoc[1].(float64); ok {
				endY := (y / 80.0) * 68.0
				event.EndY = &endY
			}
		}
		if outcome, ok := sbEvent.Pass["outcome"].(map[string]interface{}); ok {
			if name, ok := outcome["name"].(string); ok {
				event.Outcome = name
			}
		} else {
			event.Outcome = "successful"
		}
	}

	// Extract shot outcome
	if sbEvent.Shot != nil {
		if outcome, ok := sbEvent.Shot["outcome"].(map[string]interface{}); ok {
			if name, ok := outcome["name"].(string); ok {
				event.Outcome = name
			}
		}
		// Add xG if available
		if xg, ok := sbEvent.Shot["statsbomb_xg"].(float64); ok {
			event.Metadata["xg"] = xg
		}
	}

	// Parse timestamp
	timestamp := fmt.Sprintf("00:%s", sbEvent.Timestamp)
	if t, err := time.Parse("15:04:05.000", timestamp); err == nil {
		event.Timestamp = t
	}

	return event
}

// GetWorldCupMatches is a helper to quickly get World Cup matches
func (c *StatsBombClient) GetWorldCupMatches(year int) ([]Match, error) {
	competitions, err := c.GetCompetitions()
	if err != nil {
		return nil, err
	}

	// Find World Cup competition
	var competitionID, seasonID string
	for _, comp := range competitions {
		if comp.Name == "FIFA World Cup" {
			// Simple year matching in season name
			competitionID = comp.ID
			// You would need to match the season properly
			// This is simplified
			seasonID = comp.ID
			break
		}
	}

	if competitionID == "" {
		return nil, fmt.Errorf("World Cup %d not found", year)
	}

	return c.GetMatches(competitionID, seasonID)
}
