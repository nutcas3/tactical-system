package ingestor

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"

	"github.com/rs/zerolog/log"
	"github.com/tactical-intelligence/tactical-engine/pkg/alerts"
)

// Ingestor handles incoming Opta F24 event data via HTTP
type Ingestor struct {
	processor *alerts.TacticalProcessor
}

// New creates an Ingestor wired to the given TacticalProcessor
func New(processor *alerts.TacticalProcessor) *Ingestor {
	return &Ingestor{processor: processor}
}

// HandleEventPost accepts a single Opta event as JSON via POST
func (ing *Ingestor) HandleEventPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1MB limit
	defer r.Body.Close()
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var event alerts.OptaEvent
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid JSON: %s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	log.Debug().
		Int("type_id", event.TypeID).
		Int("player_id", event.PlayerID).
		Float64("x", event.X).
		Float64("y", event.Y).
		Msg("Received event")

	ing.processor.ProcessOptaEvent(event)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	fmt.Fprintf(w, `{"status":"accepted","event_id":%d}`, event.ID)
}

// HandleF24Feed accepts a full Opta F24 XML feed via POST
func (ing *Ingestor) HandleF24Feed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20)) // 10MB limit for full feeds
	defer r.Body.Close()
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var feed alerts.OptaF24Feed
	if err := xml.Unmarshal(body, &feed); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid XML: %s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	processed := 0
	for _, game := range feed.Games {
		for _, event := range game.Events {
			ing.processor.ProcessOptaEvent(event)
			processed++
		}
	}

	log.Info().
		Int("games", len(feed.Games)).
		Int("events_processed", processed).
		Msg("F24 feed ingested")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	fmt.Fprintf(w, `{"status":"accepted","games":%d,"events_processed":%d}`, len(feed.Games), processed)
}

// HandleBatchEvents accepts an array of Opta events as JSON via POST
func (ing *Ingestor) HandleBatchEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 5<<20)) // 5MB limit
	defer r.Body.Close()
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var events []alerts.OptaEvent
	if err := json.Unmarshal(body, &events); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"invalid JSON: %s"}`, err.Error()), http.StatusBadRequest)
		return
	}

	for _, event := range events {
		ing.processor.ProcessOptaEvent(event)
	}

	log.Info().Int("count", len(events)).Msg("Batch events ingested")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	fmt.Fprintf(w, `{"status":"accepted","events_processed":%d}`, len(events))
}
