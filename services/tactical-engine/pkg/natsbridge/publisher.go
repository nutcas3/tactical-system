package natsbridge

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/rs/zerolog/log"
	"github.com/tactical-intelligence/tactical-engine/pkg/alerts"
)

// UIPayload is the JSON structure sent to React clients via NATS → WebSocket
type UIPayload struct {
	Alert     alerts.TacticalAlert `json:"alert"`
	MatchID   string               `json:"match_id"`
	UIAction  string               `json:"ui_action"`
	Priority  int                  `json:"priority"`
	Timestamp int64                `json:"timestamp"`
	Metadata  map[string]string    `json:"metadata"`
}

// Publisher handles NATS JetStream publishing
type Publisher struct {
	nc         *nats.Conn
	js         nats.JetStreamContext
	streamName string
}

// NewPublisher connects to NATS and initializes the JetStream stream
func NewPublisher(natsURL string) (*Publisher, error) {
	nc, err := nats.Connect(natsURL,
		nats.MaxReconnects(10),
		nats.ReconnectWait(2*time.Second),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			log.Warn().Err(err).Msg("NATS disconnected")
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Info().Str("url", nc.ConnectedUrl()).Msg("NATS reconnected")
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("jetstream context: %w", err)
	}

	p := &Publisher{
		nc:         nc,
		js:         js,
		streamName: "MATCH_ALERTS",
	}

	if err := p.initStream(); err != nil {
		nc.Close()
		return nil, err
	}

	return p, nil
}

func (p *Publisher) initStream() error {
	cfg := &nats.StreamConfig{
		Name:        p.streamName,
		Description: "Real-time tactical alerts for live matches",
		Subjects:    []string{"match.*.alert.*"},
		Retention:   nats.InterestPolicy,
		MaxAge:      24 * time.Hour,
		Storage:     nats.MemoryStorage,
		Replicas:    1,
	}

	_, err := p.js.AddStream(cfg)
	if err != nil {
		// Stream may already exist — try updating instead
		_, err = p.js.UpdateStream(cfg)
		if err != nil {
			return fmt.Errorf("init stream: %w", err)
		}
	}

	log.Info().Str("stream", p.streamName).Msg("NATS stream ready")
	return nil
}

// PublishAlert sends a tactical alert to NATS JetStream
func (p *Publisher) PublishAlert(alert alerts.TacticalAlert, matchID string) error {
	payload := UIPayload{
		Alert:     alert,
		MatchID:   matchID,
		UIAction:  mapAlertToUIAction(alert.ActionCode),
		Priority:  mapSeverityToPriority(alert.Severity),
		Timestamp: time.Now().UnixMilli(),
		Metadata: map[string]string{
			"source":  "tactical_engine",
			"version": "1.0",
		},
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal alert: %w", err)
	}

	subject := fmt.Sprintf("match.%s.alert.%s", matchID, alert.Severity)

	_, err = p.js.Publish(subject, data,
		nats.MsgId(fmt.Sprintf("alert-%d", time.Now().UnixNano())),
	)
	if err != nil {
		return fmt.Errorf("publish: %w", err)
	}

	log.Debug().Str("subject", subject).Str("severity", alert.Severity).Msg("Alert published to NATS")
	return nil
}

// Close cleanly disconnects from NATS
func (p *Publisher) Close() {
	if p.nc != nil {
		p.nc.Drain()
	}
}

func mapAlertToUIAction(actionCode string) string {
	actions := map[string]string{
		"HIGHLIGHT_PLAYER":    "PitchMap.highlightPlayer",
		"TACTICAL_ADJUSTMENT": "Dashboard.showTacticalModal",
		"TRIGGER_TIMEOUT":     "BenchView.flashTimeoutButton",
		"UPDATE_SUBSTITUTION": "SubPanel.updateRecommendation",
	}
	if action, ok := actions[actionCode]; ok {
		return action
	}
	return "Dashboard.showNotification"
}

func mapSeverityToPriority(severity string) int {
	priorities := map[string]int{
		"LOW":      1,
		"MEDIUM":   2,
		"HIGH":     3,
		"CRITICAL": 4,
	}
	if p, ok := priorities[severity]; ok {
		return p
	}
	return 1
}
