package models

import (
	"github.com/tactical-intelligence/tactical-engine/internal/models"
)

// Alert types
type (
	Alert            = models.Alert
	TacticalStyle    = models.TacticalStyle
	OptaEvent        = models.OptaEvent
	ProcessorStats   = models.ProcessorStats
	DataSource       = models.DataSource
	Event            = models.Event
	Metadata         = models.Metadata
	Match            = models.Match
	Competition      = models.Competition
	PlayerStats      = models.PlayerStats
	TeamStats        = models.TeamStats
	DataSourceInfo   = models.DataSourceInfo
)

// DataSource constants
const (
	DataSourceStatsBomb = models.DataSourceStatsBomb
	DataSourceDataHub   = models.DataSourceDataHub
	DataSourceFBref     = models.DataSourceFBref
	DataSourceOpta      = models.DataSourceOpta
)
