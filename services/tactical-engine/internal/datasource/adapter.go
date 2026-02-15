package datasource

import "github.com/tactical-intelligence/tactical-engine/internal/models"

// Adapter is the interface for data source adapters
type Adapter interface {
	GetName() string
	GetEvents(matchID string) ([]models.Event, error)
	GetMatches(competitionID, seasonID string) ([]models.Match, error)
	GetCompetitions() ([]models.Competition, error)
	IsAvailable() bool
}
