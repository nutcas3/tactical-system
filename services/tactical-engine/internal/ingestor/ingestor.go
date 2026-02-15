package ingestor

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/rs/zerolog/log"
	"github.com/tactical-intelligence/tactical-engine/internal/models"
	"github.com/tactical-intelligence/tactical-engine/internal/processor"
)

// Ingestor handles incoming Opta events
type Ingestor struct {
	processor *processor.TacticalProcessor
}

// New creates a new ingestor
func New(proc *processor.TacticalProcessor) *Ingestor {
	return &Ingestor{
		processor: proc,
	}
}

// HandleEventPost handles POST requests with single events
func (ing *Ingestor) HandleEventPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read request body")
		http.Error(w, "Failed to read request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var event models.OptaEvent
	if err := json.Unmarshal(body, &event); err != nil {
		log.Error().Err(err).Msg("Failed to parse event JSON")
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Process the event
	ing.processor.ProcessEvent(event)

	log.Debug().
		Str("type", event.Type).
		Str("player_id", event.PlayerID).
		Msg("Event ingested")

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte(`{"status":"accepted"}`))
}

// HandleF24Feed handles Opta F24 XML feed (placeholder)
func (ing *Ingestor) HandleF24Feed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Implement F24 XML parsing
	log.Warn().Msg("F24 XML parsing not yet implemented")
	
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"status":"not_implemented","message":"F24 XML parsing coming soon"}`))
}
