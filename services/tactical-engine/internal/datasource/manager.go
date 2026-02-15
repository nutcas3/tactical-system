package datasource

import (
	"fmt"
	"sync"

	"github.com/tactical-intelligence/tactical-engine/internal/models"
)

// Manager manages multiple data sources
type Manager struct {
	sources      map[models.DataSource]Adapter
	activeSource models.DataSource
	mu           sync.RWMutex
}

// NewManager creates a new data source manager
func NewManager() *Manager {
	m := &Manager{
		sources:      make(map[models.DataSource]Adapter),
		activeSource: models.DataSourceStatsBomb,
	}

	// Initialize StatsBomb by default (free and always available)
	m.sources[models.DataSourceStatsBomb] = NewStatsBombClient()

	return m
}

// RegisterSource registers a new data source
func (m *Manager) RegisterSource(source models.DataSource, adapter Adapter) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sources[source] = adapter
}

// SetActiveSource sets the active data source
func (m *Manager) SetActiveSource(source models.DataSource) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.sources[source]; !exists {
		return fmt.Errorf("data source %s not registered", source)
	}

	m.activeSource = source
	return nil
}

// GetActiveSource returns the currently active data source
func (m *Manager) GetActiveSource() models.DataSource {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeSource
}

// GetEvents fetches events from the active source
func (m *Manager) GetEvents(matchID string) ([]models.Event, error) {
	m.mu.RLock()
	adapter, exists := m.sources[m.activeSource]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("active source %s not available", m.activeSource)
	}

	return adapter.GetEvents(matchID)
}

// GetEventsFrom fetches events from a specific source
func (m *Manager) GetEventsFrom(source models.DataSource, matchID string) ([]models.Event, error) {
	m.mu.RLock()
	adapter, exists := m.sources[source]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("source %s not available", source)
	}

	return adapter.GetEvents(matchID)
}

// GetMatches fetches matches from the active source
func (m *Manager) GetMatches(competitionID, seasonID string) ([]models.Match, error) {
	m.mu.RLock()
	adapter, exists := m.sources[m.activeSource]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("active source %s not available", m.activeSource)
	}

	return adapter.GetMatches(competitionID, seasonID)
}

// GetCompetitions fetches competitions from the active source
func (m *Manager) GetCompetitions() ([]models.Competition, error) {
	m.mu.RLock()
	adapter, exists := m.sources[m.activeSource]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("active source %s not available", m.activeSource)
	}

	return adapter.GetCompetitions()
}

// GetAvailableSources returns all registered data sources
func (m *Manager) GetAvailableSources() []models.DataSource {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sources := make([]models.DataSource, 0, len(m.sources))
	for source := range m.sources {
		sources = append(sources, source)
	}
	return sources
}

// GetSourceInfo returns information about a data source
func (m *Manager) GetSourceInfo(source models.DataSource) models.DataSourceInfo {
	info := map[models.DataSource]models.DataSourceInfo{
		models.DataSourceStatsBomb: {
			Source:   string(models.DataSourceStatsBomb),
			Name:     "StatsBomb Open Data",
			Type:     "events",
			Coverage: "3,000+ matches",
			Features: []string{"events", "shots", "lineups", "360_data"},
			Cost:     "free",
			Quality:  "elite",
		},
		models.DataSourceDataHub: {
			Source:   string(models.DataSourceDataHub),
			Name:     "DataHub Football Collections",
			Type:     "results",
			Coverage: "1993-2025 (5 leagues)",
			Features: []string{"match_results", "league_tables", "team_stats"},
			Cost:     "free",
			Quality:  "good",
		},
		models.DataSourceFBref: {
			Source:   string(models.DataSourceFBref),
			Name:     "FBref via SoccerData",
			Type:     "stats",
			Coverage: "50+ leagues, current season",
			Features: []string{"player_stats", "team_stats", "xg", "shots", "advanced_metrics"},
			Cost:     "free",
			Quality:  "elite",
		},
		models.DataSourceOpta: {
			Source:   string(models.DataSourceOpta),
			Name:     "Opta F24",
			Type:     "events",
			Coverage: "all leagues, live",
			Features: []string{"events", "tracking", "real_time"},
			Cost:     "$100k+/year",
			Quality:  "elite",
		},
	}

	sourceInfo, exists := info[source]
	if !exists {
		return models.DataSourceInfo{
			Source:    string(source),
			Available: false,
		}
	}

	m.mu.RLock()
	adapter, registered := m.sources[source]
	m.mu.RUnlock()

	sourceInfo.Available = registered && (adapter == nil || adapter.IsAvailable())

	return sourceInfo
}

// GetAllSourcesInfo returns information about all known data sources
func (m *Manager) GetAllSourcesInfo() []models.DataSourceInfo {
	sources := []models.DataSource{
		models.DataSourceStatsBomb,
		models.DataSourceDataHub,
		models.DataSourceFBref,
		models.DataSourceOpta,
	}

	infos := make([]models.DataSourceInfo, len(sources))
	for i, source := range sources {
		infos[i] = m.GetSourceInfo(source)
	}

	return infos
}

// IsSourceAvailable checks if a data source is available
func (m *Manager) IsSourceAvailable(source models.DataSource) bool {
	m.mu.RLock()
	adapter, exists := m.sources[source]
	m.mu.RUnlock()

	if !exists {
		return false
	}

	return adapter.IsAvailable()
}
