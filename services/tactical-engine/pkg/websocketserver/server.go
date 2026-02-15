package websocketserver

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
	"github.com/tactical-intelligence/tactical-engine/pkg/alerts"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development; restrict in production
	},
}

// UIPayload mirrors the NATS bridge payload for WebSocket clients
type UIPayload struct {
	Alert     alerts.TacticalAlert `json:"alert"`
	MatchID   string               `json:"match_id"`
	UIAction  string               `json:"ui_action"`
	Priority  int                  `json:"priority"`
	Timestamp int64                `json:"timestamp"`
}

// Client represents a connected WebSocket client
type Client struct {
	conn    *websocket.Conn
	matchID string
	send    chan []byte
}

// Server manages WebSocket connections and alert broadcasting
type Server struct {
	mu      sync.RWMutex
	clients map[*Client]bool
}

// New creates a new WebSocket server
func New() *Server {
	return &Server{
		clients: make(map[*Client]bool),
	}
}

// HandleWebSocket upgrades HTTP connections to WebSocket
// Expected path: /match/{match_id}/alerts
func (s *Server) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Extract match ID from path: /match/{match_id}/alerts
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	matchID := ""
	if len(parts) >= 2 {
		matchID = parts[1]
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("WebSocket upgrade failed")
		return
	}

	client := &Client{
		conn:    conn,
		matchID: matchID,
		send:    make(chan []byte, 64),
	}

	s.mu.Lock()
	s.clients[client] = true
	clientCount := len(s.clients)
	s.mu.Unlock()

	log.Info().
		Str("match_id", matchID).
		Int("total_clients", clientCount).
		Msg("WebSocket client connected")

	// Start write pump in goroutine
	go s.writePump(client)

	// Read pump (blocks until client disconnects)
	s.readPump(client)
}

// readPump reads messages from the client (mainly for keepalive/pong)
func (s *Server) readPump(client *Client) {
	defer func() {
		s.mu.Lock()
		delete(s.clients, client)
		s.mu.Unlock()
		close(client.send)
		client.conn.Close()
		log.Info().Str("match_id", client.matchID).Msg("WebSocket client disconnected")
	}()

	client.conn.SetReadLimit(512)
	client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.conn.SetPongHandler(func(string) error {
		client.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, _, err := client.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Warn().Err(err).Msg("WebSocket read error")
			}
			break
		}
	}
}

// writePump sends messages to the client
func (s *Server) writePump(client *Client) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case message, ok := <-client.send:
			if !ok {
				client.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Warn().Err(err).Msg("WebSocket write error")
				return
			}

		case <-ticker.C:
			client.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// BroadcastAlert sends a tactical alert to all connected clients for a given match
func (s *Server) BroadcastAlert(alert alerts.TacticalAlert, matchID string) {
	payload := UIPayload{
		Alert:     alert,
		MatchID:   matchID,
		UIAction:  mapActionCode(alert.ActionCode),
		Priority:  mapSeverity(alert.Severity),
		Timestamp: time.Now().UnixMilli(),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal alert for WebSocket")
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	sent := 0
	for client := range s.clients {
		// Send to clients watching this match, or all clients if matchID is empty
		if client.matchID == "" || client.matchID == matchID || matchID == "" {
			select {
			case client.send <- data:
				sent++
			default:
				// Client buffer full — skip to avoid blocking
				log.Warn().Str("match_id", client.matchID).Msg("Dropping alert for slow client")
			}
		}
	}

	if sent > 0 {
		log.Debug().Int("clients", sent).Str("severity", alert.Severity).Msg("Alert broadcast")
	}
}

func mapActionCode(code string) string {
	actions := map[string]string{
		"HIGHLIGHT_PLAYER":    "PitchMap.highlightPlayer",
		"TACTICAL_ADJUSTMENT": "Dashboard.showTacticalModal",
		"TRIGGER_TIMEOUT":     "BenchView.flashTimeoutButton",
		"UPDATE_SUBSTITUTION": "SubPanel.updateRecommendation",
	}
	if a, ok := actions[code]; ok {
		return a
	}
	return "Dashboard.showNotification"
}

func mapSeverity(severity string) int {
	m := map[string]int{"LOW": 1, "MEDIUM": 2, "HIGH": 3, "CRITICAL": 4}
	if p, ok := m[severity]; ok {
		return p
	}
	return 1
}
