package datasources

import (
	"fmt"
	"sync"
)

// Manager manages multiple data sources
type Manager struct {
	sources       map[DataSource]DataAdapter
	activeSource  DataSource
	mu            sync.RWMutex
}

// NewManager creates a new data source manager
func NewManager() *Manager {
	m := &Manager{
		sources:      make(map[DataSource]DataAdapter),
		activeSource: DataSourceStatsBomb,
	}

	// Initialize StatsBomb by default (free and always available)
	m.sources[DataSourceStatsBomb] = NewStatsBombClient()

	return m
}

// RegisterSource registers a new data source
func (m *Manager) RegisterSource(source DataSource, adapter DataAdapter) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sources[source] = adapter
}

// SetActiveSource sets the active data source
func (m *Manager) SetActiveSource(source DataSource) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.sources[source]; !exists {
		return fmt.Errorf("data source %s not registered", source)
	}

	m.activeSource = source
	return nil
}

// GetActiveSource returns the currently active data source
func (m *Manager) GetActiveSource() DataSource {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeSource
}

// GetEvents fetches events from the active source
func (m *Manager) GetEvents(matchID string) ([]Event, error) {
	m.mu.RLock()
	adapter, exists := m.sources[m.activeSource]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("active source %s not available", m.activeSource)
	}

	return adapter.GetEvents(matchID)
}

// GetEventsFrom fetches events from a specific source
func (m *Manager) GetEventsFrom(source DataSource, matchID string) ([]Event, error) {
	m.mu.RLock()
	adapter, exists := m.sources[source]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("source %s not available", source)
	}

	return adapter.GetEvents(matchID)
}

// GetMatches fetches matches from the active source
func (m *Manager) GetMatches(competitionID, seasonID string) ([]Match, error) {
	m.mu.RLock()
	adapter, exists := m.sources[m.activeSource]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("active source %s not available", m.activeSource)
	}

	return adapter.GetMatches(competitionID, seasonID)
}

// GetCompetitions fetches competitions from the active source
func (m *Manager) GetCompetitions() ([]Competition, error) {
	m.mu.RLock()
	adapter, exists := m.sources[m.activeSource]
	m.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("active source %s not available", m.activeSource)
	}

	return adapter.GetCompetitions()
}

// GetAvailableSources returns all registered data sources
func (m *Manager) GetAvailableSources() []DataSource {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sources := make([]DataSource, 0, len(m.sources))
	for source := range m.sources {
		sources = append(sources, source)
	}
	return sources
}

// GetSourceInfo returns information about a data source
func (m *Manager) GetSourceInfo(source DataSource) DataSourceInfo {
	info := map[DataSource]DataSourceInfo{
		DataSourceStatsBomb: {
			Source:   string(DataSourceStatsBomb),
			Name:     "StatsBomb Open Data",
			Type:     "events",
			Coverage: "3,000+ matches",
			Features: []string{"events", "shots", "lineups", "360_data"},
			Cost:     "free",
			Quality:  "elite",
		},
		DataSourceDataHub: {
			Source:   string(DataSourceDataHub),
			Name:     "DataHub Football Collections",
			Type:     "results",
			Coverage: "1993-2025 (5 leagues)",
			Features: []string{"match_results", "league_tables", "team_stats"},
			Cost:     "free",
			Quality:  "good",
		},
		DataSourceFBref: {
			Source:   string(DataSourceFBref),
			Name:     "FBref via SoccerData",
			Type:     "stats",
			Coverage: "50+ leagues, current season",
			Features: []string{"player_stats", "team_stats", "xg", "shots", "advanced_metrics"},
			Cost:     "free",
			Quality:  "elite",
		},
		DataSourceOpta: {
			Source:   string(DataSourceOpta),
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
		return DataSourceInfo{
			Source:    string(source),
			Available: false,
		}
	}

	// Check if source is actually available
	m.mu.RLock()
	adapter, registered := m.sources[source]
	m.mu.RUnlock()

	sourceInfo.Available = registered && (adapter == nil || adapter.IsAvailable())

	return sourceInfo
}

// GetAllSourcesInfo returns information about all known data sources
func (m *Manager) GetAllSourcesInfo() []DataSourceInfo {
	sources := []DataSource{
		DataSourceStatsBomb,
		DataSourceDataHub,
		DataSourceFBref,
		DataSourceOpta,
	}

	infos := make([]DataSourceInfo, len(sources))
	for i, source := range sources {
		infos[i] = m.GetSourceInfo(source)
	}

	return infos
}

// IsSourceAvailable checks if a data source is available
func (m *Manager) IsSourceAvailable(source DataSource) bool {
	m.mu.RLock()
	adapter, exists := m.sources[source]
	m.mu.RUnlock()

	if !exists {
		return false
	}

	return adapter.IsAvailable()
}
