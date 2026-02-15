package natsbridge

import (
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"
	"github.com/tactical-intelligence/tactical-engine/internal/models"
)

// Publisher publishes alerts to NATS
type Publisher struct {
	conn *nats.Conn
}

// NewPublisher creates a new NATS publisher
func NewPublisher(url string) (*Publisher, error) {
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	return &Publisher{conn: conn}, nil
}

// PublishAlert publishes an alert to NATS
func (p *Publisher) PublishAlert(alert models.Alert, matchID string) error {
	subject := fmt.Sprintf("tactical.alerts.%s", matchID)

	data, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("failed to marshal alert: %w", err)
	}

	if err := p.conn.Publish(subject, data); err != nil {
		return fmt.Errorf("failed to publish to NATS: %w", err)
	}

	return nil
}

// Close closes the NATS connection
func (p *Publisher) Close() {
	if p.conn != nil {
		p.conn.Close()
	}
}
