package models

import "time"

// Alert represents a tactical alert
type Alert struct {
	ID          string    `json:"id"`
	Severity    string    `json:"severity"`
	AlertType   string    `json:"alert_type"`
	Message     string    `json:"message"`
	Timestamp   time.Time `json:"timestamp"`
	MetricValue float64   `json:"metric_value"`
	Threshold   float64   `json:"threshold"`
	PlayerIDs   []int     `json:"player_ids,omitempty"`
}

// TacticalStyle defines expected tactical behavior
type TacticalStyle struct {
	Name                 string  `json:"name"`
	VerticalityThreshold float64 `json:"verticality_threshold"`
	PressingHeight       float64 `json:"pressing_height"`
	WidthPreference      float64 `json:"width_preference"`
	DirectnessIndex      float64 `json:"directness_index"`
}

// OptaEvent represents an Opta F24 event
type OptaEvent struct {
	EventID   string    `json:"event_id"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	PlayerID  string    `json:"player_id"`
	X         float64   `json:"x"`
	Y         float64   `json:"y"`
	EndX      *float64  `json:"end_x,omitempty"`
	EndY      *float64  `json:"end_y,omitempty"`
	Outcome   string    `json:"outcome"`
}

// ProcessorStats contains tactical processor statistics
type ProcessorStats struct {
	EventsProcessed  int     `json:"events_processed"`
	AlertsGenerated  int     `json:"alerts_generated"`
	WindowEvents     int     `json:"window_events"`
	DirectnessRatio  float64 `json:"directness_ratio"`
}
