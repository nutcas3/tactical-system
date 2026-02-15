package datasource

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/rs/zerolog/log"
	"github.com/tactical-intelligence/tactical-engine/internal/models"
)

// Handler handles HTTP requests for data sources
type Handler struct {
	manager *Manager
}

// NewHandler creates a new data source handler
func NewHandler(manager *Manager) *Handler {
	return &Handler{
		manager: manager,
	}
}

// HandleListSources lists all available data sources
func (h *Handler) HandleListSources(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sources := h.manager.GetAvailableSources()
	
	response := map[string]interface{}{
		"sources":       sources,
		"active_source": h.manager.GetActiveSource(),
		"count":         len(sources),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HandleSourceInfo returns information about data sources
func (h *Handler) HandleSourceInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	infos := h.manager.GetAllSourcesInfo()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"sources": infos,
	})
}

// HandleSetActiveSource sets the active data source
func (h *Handler) HandleSetActiveSource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Source string `json:"source"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	source := models.DataSource(request.Source)
	if err := h.manager.SetActiveSource(source); err != nil {
		log.Error().Err(err).Str("source", request.Source).Msg("Failed to set active source")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Info().Str("source", request.Source).Msg("Active data source changed")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":        "success",
		"active_source": source,
	})
}

// HandleGetCompetitions fetches competitions from active source
func (h *Handler) HandleGetCompetitions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	competitions, err := h.manager.GetCompetitions()
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch competitions")
		http.Error(w, fmt.Sprintf("Failed to fetch competitions: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"source":       h.manager.GetActiveSource(),
		"competitions": competitions,
		"count":        len(competitions),
	})
}

// HandleGetMatches fetches matches for a competition
func (h *Handler) HandleGetMatches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	competitionID := r.URL.Query().Get("competition_id")
	seasonID := r.URL.Query().Get("season_id")

	if competitionID == "" || seasonID == "" {
		http.Error(w, "competition_id and season_id are required", http.StatusBadRequest)
		return
	}

	matches, err := h.manager.GetMatches(competitionID, seasonID)
	if err != nil {
		log.Error().Err(err).
			Str("competition_id", competitionID).
			Str("season_id", seasonID).
			Msg("Failed to fetch matches")
		http.Error(w, fmt.Sprintf("Failed to fetch matches: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"source":         h.manager.GetActiveSource(),
		"competition_id": competitionID,
		"season_id":      seasonID,
		"matches":        matches,
		"count":          len(matches),
	})
}

// HandleGetEvents fetches events for a match
func (h *Handler) HandleGetEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	matchID := r.URL.Query().Get("match_id")
	if matchID == "" {
		http.Error(w, "match_id is required", http.StatusBadRequest)
		return
	}

	sourceParam := r.URL.Query().Get("source")
	var events []models.Event
	var err error

	if sourceParam != "" {
		source := models.DataSource(sourceParam)
		events, err = h.manager.GetEventsFrom(source, matchID)
	} else {
		events, err = h.manager.GetEvents(matchID)
	}

	if err != nil {
		log.Error().Err(err).Str("match_id", matchID).Msg("Failed to fetch events")
		http.Error(w, fmt.Sprintf("Failed to fetch events: %v", err), http.StatusInternalServerError)
		return
	}

	maxEvents := 1000
	limited := false
	if len(events) > maxEvents {
		events = events[:maxEvents]
		limited = true
	}

	response := map[string]interface{}{
		"source":       h.manager.GetActiveSource(),
		"match_id":     matchID,
		"total_events": len(events),
		"events":       events,
	}

	if limited {
		response["note"] = fmt.Sprintf("Response limited to first %d events", maxEvents)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HandleHealthCheck checks data source health
func (h *Handler) HandleHealthCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sources := h.manager.GetAvailableSources()
	health := make(map[string]bool)

	for _, source := range sources {
		health[string(source)] = h.manager.IsSourceAvailable(source)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"active_source": h.manager.GetActiveSource(),
		"sources":       health,
		"status":        "ok",
	})
}
