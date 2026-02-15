package processor

import (
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tactical-intelligence/tactical-engine/internal/models"
)

// TacticalProcessor is the core analysis engine
type TacticalProcessor struct {
	Style        models.TacticalStyle
	WindowSize   int
	AlertChannel chan models.Alert

	mu          sync.RWMutex
	eventWindow []models.OptaEvent

	eventsProcessed atomic.Int64
	alertsGenerated atomic.Int64
}

// NewTacticalProcessor creates a processor configured for a specific tactical style
func NewTacticalProcessor(style models.TacticalStyle, windowSeconds int) *TacticalProcessor {
	return &TacticalProcessor{
		Style:        style,
		WindowSize:   windowSeconds,
		eventWindow:  make([]models.OptaEvent, 0, 256),
		AlertChannel: make(chan models.Alert, 100),
	}
}

// ProcessEvent processes an Opta event
func (tp *TacticalProcessor) ProcessEvent(event models.OptaEvent) {
	tp.eventsProcessed.Add(1)

	// Normalize coordinates to meters (105m x 68m pitch)
	xMeters := event.X * 1.05
	yMeters := event.Y * 0.68

	// Add to rolling window
	tp.mu.Lock()
	tp.eventWindow = append(tp.eventWindow, event)
	tp.cleanOldEvents()
	tp.mu.Unlock()

	// Analyze based on event type
	switch event.Type {
	case "pass":
		tp.analyzePass(event, xMeters, yMeters)
	case "tackle", "interception":
		tp.analyzeDefensiveAction(event, yMeters)
	}
}

func (tp *TacticalProcessor) analyzePass(event models.OptaEvent, x, y float64) {
	if event.EndX == nil || event.EndY == nil {
		return
	}

	endX := *event.EndX * 1.05
	endY := *event.EndY * 0.68

	distance := calculateDistance(x, y, endX, endY)
	angle := calculateForwardAngle(x, y, endX, endY)
	isProgressive := (endX - x) > tp.Style.VerticalityThreshold
	isVertical := angle < 45.0

	// Alert: Sideways passing when verticality expected
	if !isVertical && tp.Style.DirectnessIndex > 0.6 {
		tp.generateAlert(models.Alert{
			ID:          fmt.Sprintf("alert_%d", time.Now().UnixNano()),
			Severity:    "medium",
			AlertType:   "verticality_drop",
			Message:     fmt.Sprintf("Passing laterally (%.1f°) - System requires vertical play", angle),
			Timestamp:   time.Now(),
			MetricValue: angle,
			Threshold:   45.0,
		})
	}

	// Alert: Low directness
	if !isProgressive && tp.Style.DirectnessIndex > 0.7 {
		tp.generateAlert(models.Alert{
			ID:          fmt.Sprintf("alert_%d", time.Now().UnixNano()),
			Severity:    "low",
			AlertType:   "low_directness",
			Message:     fmt.Sprintf("Pass distance %.1fm below progressive threshold", distance),
			Timestamp:   time.Now(),
			MetricValue: distance,
			Threshold:   tp.Style.VerticalityThreshold,
		})
	}
}

func (tp *TacticalProcessor) analyzeDefensiveAction(event models.OptaEvent, y float64) {
	// Check if defensive action is too deep (pressing failure)
	if y < 35.0 && tp.Style.PressingHeight > 55.0 {
		tp.generateAlert(models.Alert{
			ID:          fmt.Sprintf("alert_%d", time.Now().UnixNano()),
			Severity:    "high",
			AlertType:   "low_pressing",
			Message:     fmt.Sprintf("Defensive action at %.1fm - pressing height target: %.1fm", y, tp.Style.PressingHeight),
			Timestamp:   time.Now(),
			MetricValue: y,
			Threshold:   tp.Style.PressingHeight,
		})
	}
}

func (tp *TacticalProcessor) generateAlert(alert models.Alert) {
	tp.alertsGenerated.Add(1)
	select {
	case tp.AlertChannel <- alert:
	default:
		// Channel full, drop alert
	}
}

func (tp *TacticalProcessor) cleanOldEvents() {
	cutoff := time.Now().Add(-time.Duration(tp.WindowSize) * time.Second)
	newWindow := make([]models.OptaEvent, 0, len(tp.eventWindow))

	for _, event := range tp.eventWindow {
		if event.Timestamp.After(cutoff) {
			newWindow = append(newWindow, event)
		}
	}

	tp.eventWindow = newWindow
}

// GetStats returns processor statistics
func (tp *TacticalProcessor) GetStats() models.ProcessorStats {
	tp.mu.RLock()
	windowEvents := len(tp.eventWindow)
	tp.mu.RUnlock()

	// Calculate directness ratio
	var directPasses, totalPasses int
	tp.mu.RLock()
	for _, event := range tp.eventWindow {
		if event.Type == "pass" && event.EndX != nil {
			totalPasses++
			if (*event.EndX-event.X) > tp.Style.VerticalityThreshold {
				directPasses++
			}
		}
	}
	tp.mu.RUnlock()

	directnessRatio := 0.0
	if totalPasses > 0 {
		directnessRatio = float64(directPasses) / float64(totalPasses)
	}

	return models.ProcessorStats{
		EventsProcessed: int(tp.eventsProcessed.Load()),
		AlertsGenerated: int(tp.alertsGenerated.Load()),
		WindowEvents:    windowEvents,
		DirectnessRatio: directnessRatio,
	}
}

func calculateDistance(x1, y1, x2, y2 float64) float64 {
	return math.Sqrt(math.Pow(x2-x1, 2) + math.Pow(y2-y1, 2))
}

func calculateForwardAngle(x1, y1, x2, y2 float64) float64 {
	dx := x2 - x1
	dy := y2 - y1
	angle := math.Atan2(dy, dx) * 180 / math.Pi
	return math.Abs(angle)
}
