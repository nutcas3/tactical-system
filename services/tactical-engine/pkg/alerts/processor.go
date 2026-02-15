package alerts

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

// TacticalProcessor is the core analysis engine that evaluates events against a style of play
type TacticalProcessor struct {
	Style        StyleOfPlay
	WindowSize   int // Rolling window in seconds
	AlertChannel chan TacticalAlert

	mu          sync.RWMutex
	eventWindow []ProcessedEvent

	eventsProcessed atomic.Int64
	alertsGenerated atomic.Int64
}

// NewTacticalProcessor creates a processor configured for a specific tactical style
func NewTacticalProcessor(style StyleOfPlay, windowSeconds int) *TacticalProcessor {
	return &TacticalProcessor{
		Style:        style,
		WindowSize:   windowSeconds,
		eventWindow:  make([]ProcessedEvent, 0, 256),
		AlertChannel: make(chan TacticalAlert, 100),
	}
}

// ProcessOptaEvent is the main transformation pipeline for incoming events
func (tp *TacticalProcessor) ProcessOptaEvent(event OptaEvent) {
	tp.eventsProcessed.Add(1)

	// Normalize Opta coordinates (0-100 scale) to meters (105m x 68m pitch)
	xMeters := event.X * 1.05
	yMeters := event.Y * 0.68

	eventType := DecodeOptaEventType(event.TypeID)

	// Skip non-tactical events
	if eventType == "UNKNOWN" || eventType == "CARD" {
		return
	}

	processed := ProcessedEvent{
		Type:      eventType,
		PlayerID:  event.PlayerID,
		TeamID:    event.TeamID,
		Timestamp: ParseOptaTimestamp(event.Timestamp),
	}

	switch eventType {
	case "PASS":
		endX, endY := ExtractPassDestination(event.Qualifiers)
		processed.Distance = calculateDistance(xMeters, yMeters, endX, endY)
		processed.Angle = calculateForwardAngle(xMeters, yMeters, endX, endY)
		processed.IsProgressive = (endX - xMeters) > tp.Style.VerticalityThreshold
		processed.IsVertical = processed.Angle < 45.0

		// Alert: Sideways passing when verticality expected
		if !processed.IsVertical && tp.Style.DirectnessIndex > 0.6 {
			tp.generateAlert(TacticalAlert{
				Severity:   "MEDIUM",
				AlertType:  "VERTICALITY_DROP",
				Message:    fmt.Sprintf("Player #%d passing laterally (%.1f°) - System requires vertical play", event.PlayerID, processed.Angle),
				PlayerID:   event.PlayerID,
				Metric:     processed.Angle,
				Threshold:  45.0,
				ActionCode: "HIGHLIGHT_PLAYER",
			})
		}

	case "TACKLE", "INTERCEPTION", "BALL_RECOVERY":
		// Check if defensive action is too deep (pressing failure)
		if yMeters < 35.0 && tp.Style.PressingHeight > 55.0 {
			tp.generateAlert(TacticalAlert{
				Severity:   "HIGH",
				AlertType:  "PRESSING_BREAKDOWN",
				Message:    fmt.Sprintf("Defensive action at %.1fm - Press should engage at %.1fm", yMeters, tp.Style.PressingHeight),
				PlayerID:   event.PlayerID,
				Metric:     yMeters,
				Threshold:  tp.Style.PressingHeight,
				ActionCode: "TACTICAL_ADJUSTMENT",
			})
		}

	case "GOAL":
		tp.generateAlert(TacticalAlert{
			Severity:   "LOW",
			AlertType:  "GOAL_EVENT",
			Message:    fmt.Sprintf("Goal scored by Player #%d at (%.1f, %.1f)", event.PlayerID, xMeters, yMeters),
			PlayerID:   event.PlayerID,
			Metric:     0,
			Threshold:  0,
			ActionCode: "HIGHLIGHT_PLAYER",
		})

	case "SHOT_MISS", "SHOT_POST", "SHOT_SAVED":
		// Track shot quality for xG comparison
		tp.generateAlert(TacticalAlert{
			Severity:   "LOW",
			AlertType:  "SHOT_ATTEMPT",
			Message:    fmt.Sprintf("Shot by Player #%d from (%.1f, %.1f) - %s", event.PlayerID, xMeters, yMeters, eventType),
			PlayerID:   event.PlayerID,
			Metric:     xMeters,
			Threshold:  0,
			ActionCode: "HIGHLIGHT_PLAYER",
		})
	}

	// Add to rolling window (thread-safe)
	tp.mu.Lock()
	tp.eventWindow = append(tp.eventWindow, processed)
	tp.mu.Unlock()

	// Analyze patterns
	tp.analyzeWindowPatterns()
}

// analyzeWindowPatterns detects emergent tactical drift over the rolling window
func (tp *TacticalProcessor) analyzeWindowPatterns() {
	tp.mu.Lock()
	defer tp.mu.Unlock()

	// Prune events outside the time window
	cutoff := time.Now().Add(-time.Duration(tp.WindowSize) * time.Second)
	validEvents := tp.eventWindow[:0] // reuse backing array
	for _, evt := range tp.eventWindow {
		if evt.Timestamp.After(cutoff) {
			validEvents = append(validEvents, evt)
		}
	}
	tp.eventWindow = validEvents

	// Calculate directness ratio (forward vs total passes)
	var forwardPasses, totalPasses int
	for _, evt := range validEvents {
		if evt.Type == "PASS" {
			totalPasses++
			if evt.IsVertical {
				forwardPasses++
			}
		}
	}

	if totalPasses > 10 { // Need statistical significance
		actualDirectness := float64(forwardPasses) / float64(totalPasses)
		expectedDirectness := tp.Style.DirectnessIndex
		drift := math.Abs(actualDirectness - expectedDirectness)

		if drift > 0.2 {
			severity := "MEDIUM"
			if actualDirectness < expectedDirectness-0.3 {
				severity = "CRITICAL"
			}

			tp.generateAlertUnlocked(TacticalAlert{
				Severity:   severity,
				AlertType:  "SYSTEM_DRIFT",
				Message:    fmt.Sprintf("Directness index: %.0f%% (Target: %.0f%%) - Revert to vertical play", actualDirectness*100, expectedDirectness*100),
				Metric:     actualDirectness * 100,
				Threshold:  expectedDirectness * 100,
				ActionCode: "TRIGGER_TIMEOUT",
			})
		}
	}
}

func (tp *TacticalProcessor) generateAlert(alert TacticalAlert) {
	alert.Timestamp = time.Now()
	tp.alertsGenerated.Add(1)

	// Non-blocking send to avoid backpressure stalling the processor
	select {
	case tp.AlertChannel <- alert:
	default:
		// Channel full - drop oldest by reading one then writing
		select {
		case <-tp.AlertChannel:
		default:
		}
		tp.AlertChannel <- alert
	}
}

// generateAlertUnlocked is used when the caller already holds tp.mu
func (tp *TacticalProcessor) generateAlertUnlocked(alert TacticalAlert) {
	alert.Timestamp = time.Now()
	tp.alertsGenerated.Add(1)

	select {
	case tp.AlertChannel <- alert:
	default:
		select {
		case <-tp.AlertChannel:
		default:
		}
		tp.AlertChannel <- alert
	}
}

// GetStats returns current processor metrics
func (tp *TacticalProcessor) GetStats() ProcessorStats {
	tp.mu.RLock()
	defer tp.mu.RUnlock()

	var forwardPasses, totalPasses int
	for _, evt := range tp.eventWindow {
		if evt.Type == "PASS" {
			totalPasses++
			if evt.IsVertical {
				forwardPasses++
			}
		}
	}

	directness := 0.0
	if totalPasses > 0 {
		directness = float64(forwardPasses) / float64(totalPasses)
	}

	return ProcessorStats{
		EventsProcessed: tp.eventsProcessed.Load(),
		AlertsGenerated: tp.alertsGenerated.Load(),
		WindowEvents:    len(tp.eventWindow),
		DirectnessRatio: directness,
	}
}

// --- Utility functions ---

func calculateDistance(x1, y1, x2, y2 float64) float64 {
	return math.Sqrt((x2-x1)*(x2-x1) + (y2-y1)*(y2-y1))
}

// calculateForwardAngle returns the angle from the forward direction (0° = directly forward along X-axis).
// Returns 0-90 range where lower = more forward.
func calculateForwardAngle(x1, y1, x2, y2 float64) float64 {
	dx := x2 - x1
	dy := y2 - y1

	if dx == 0 && dy == 0 {
		return 90.0 // No movement = fully lateral
	}

	// Angle from the positive X-axis (forward direction)
	angleRad := math.Atan2(math.Abs(dy), dx)
	angleDeg := angleRad * 180.0 / math.Pi

	// Clamp: backward passes get 90° (fully non-vertical)
	if angleDeg < 0 {
		angleDeg = 90.0
	}
	if angleDeg > 90 {
		angleDeg = 90.0
	}

	return angleDeg
}
