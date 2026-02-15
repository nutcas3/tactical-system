package datasources

import "time"

// DataSource represents available data sources
type DataSource string

const (
	DataSourceStatsBomb DataSource = "statsbomb"
	DataSourceDataHub   DataSource = "datahub"
	DataSourceFBref     DataSource = "fbref"
	DataSourceOpta      DataSource = "opta"
)

// Event represents a football match event
type Event struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	PlayerID  string    `json:"player_id"`
	TeamID    string    `json:"team_id"`
	X         float64   `json:"x"`
	Y         float64   `json:"y"`
	EndX      *float64  `json:"end_x,omitempty"`
	EndY      *float64  `json:"end_y,omitempty"`
	Outcome   string    `json:"outcome"`
	Metadata  Metadata  `json:"metadata,omitempty"`
}

// Metadata contains additional event information
type Metadata map[string]interface{}

// Match represents a football match
type Match struct {
	ID            string    `json:"id"`
	HomeTeam      string    `json:"home_team"`
	AwayTeam      string    `json:"away_team"`
	Competition   string    `json:"competition"`
	Season        string    `json:"season"`
	Date          time.Time `json:"date"`
	HomeScore     int       `json:"home_score"`
	AwayScore     int       `json:"away_score"`
	DataSource    string    `json:"data_source"`
}

// Competition represents a football competition
type Competition struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Country     string `json:"country"`
	Season      string `json:"season"`
	DataSource  string `json:"data_source"`
}

// PlayerStats represents player statistics
type PlayerStats struct {
	PlayerID    string  `json:"player_id"`
	PlayerName  string  `json:"player_name"`
	Team        string  `json:"team"`
	Passes      int     `json:"passes"`
	Shots       int     `json:"shots"`
	Goals       int     `json:"goals"`
	Assists     int     `json:"assists"`
	Tackles     int     `json:"tackles"`
	XG          float64 `json:"xg,omitempty"`
	XA          float64 `json:"xa,omitempty"`
}

// TeamStats represents team statistics
type TeamStats struct {
	Team            string  `json:"team"`
	MatchesPlayed   int     `json:"matches_played"`
	Wins            int     `json:"wins"`
	Draws           int     `json:"draws"`
	Losses          int     `json:"losses"`
	GoalsFor        int     `json:"goals_for"`
	GoalsAgainst    int     `json:"goals_against"`
	GoalDifference  int     `json:"goal_difference"`
	Points          int     `json:"points"`
	WinRate         float64 `json:"win_rate"`
}

// DataSourceInfo contains information about a data source
type DataSourceInfo struct {
	Source      string   `json:"source"`
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Coverage    string   `json:"coverage"`
	Features    []string `json:"features"`
	Cost        string   `json:"cost"`
	Quality     string   `json:"quality"`
	Available   bool     `json:"available"`
}

// DataAdapter is the interface for data source adapters
type DataAdapter interface {
	GetName() string
	GetEvents(matchID string) ([]Event, error)
	GetMatches(competitionID, seasonID string) ([]Match, error)
	GetCompetitions() ([]Competition, error)
	IsAvailable() bool
}
