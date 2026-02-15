package alerts

import (
	"time"
)

// StyleOfPlay defines a club's tactical philosophy with measurable thresholds
type StyleOfPlay struct {
	Name                 string  `json:"name"`
	VerticalityThreshold float64 `json:"verticality_threshold"` // Minimum forward distance for "progressive" passes (meters)
	PressingHeight       float64 `json:"pressing_height"`       // Defensive line Y-coordinate threshold (meters)
	WidthPreference      float64 `json:"width_preference"`      // Target pitch width usage (meters)
	DirectnessIndex      float64 `json:"directness_index"`      // Ratio of forward passes vs lateral (0.0-1.0)
}

// TacticalAlert represents a real-time alert sent to coaching staff
type TacticalAlert struct {
	Severity   string    `json:"severity"`    // LOW, MEDIUM, HIGH, CRITICAL
	AlertType  string    `json:"alert_type"`  // PRESSING_DRIFT, VERTICALITY_DROP, SYSTEM_DRIFT, etc.
	Message    string    `json:"message"`     // Human-readable for iPad display
	Timestamp  time.Time `json:"timestamp"`
	PlayerID   int       `json:"player_id"`
	Metric     float64   `json:"metric"`      // The violating stat
	Threshold  float64   `json:"threshold"`   // Expected value from style config
	ActionCode string    `json:"action_code"` // UI automation trigger
}

// ProcessedEvent is an enriched event after tactical analysis
type ProcessedEvent struct {
	Type          string
	IsProgressive bool
	IsVertical    bool
	Distance      float64
	Angle         float64
	PlayerID      int
	TeamID        int
	Timestamp     time.Time
}

// ProcessorStats exposes runtime metrics
type ProcessorStats struct {
	EventsProcessed int64
	AlertsGenerated int64
	WindowEvents    int
	DirectnessRatio float64
}
