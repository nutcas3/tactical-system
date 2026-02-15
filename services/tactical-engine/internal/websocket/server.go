package websocket

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
	"github.com/tactical-intelligence/tactical-engine/internal/models"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

// Server manages WebSocket connections
type Server struct {
	clients map[*websocket.Conn]bool
	mu      sync.RWMutex
}

// New creates a new WebSocket server
func New() *Server {
	return &Server{
		clients: make(map[*websocket.Conn]bool),
	}
}

// HandleWebSocket handles WebSocket connection requests
func (s *Server) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("Failed to upgrade WebSocket connection")
		return
	}

	s.mu.Lock()
	s.clients[conn] = true
	s.mu.Unlock()

	log.Info().Msg("New WebSocket client connected")

	// Keep connection alive and handle disconnection
	go func() {
		defer func() {
			s.mu.Lock()
			delete(s.clients, conn)
			s.mu.Unlock()
			conn.Close()
			log.Info().Msg("WebSocket client disconnected")
		}()

		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}()
}

// BroadcastAlert sends an alert to all connected clients
func (s *Server) BroadcastAlert(alert models.Alert, matchID string) {
	message := map[string]any{
		"match_id": matchID,
		"alert":    alert,
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal alert for WebSocket")
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	for client := range s.clients {
		if err := client.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Error().Err(err).Msg("Failed to send alert to WebSocket client")
		}
	}

	log.Debug().Int("clients", len(s.clients)).Msg("Alert broadcast to WebSocket clients")
}
