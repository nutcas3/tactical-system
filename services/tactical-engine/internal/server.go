package internal


import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/tactical-intelligence/tactical-engine/internal/config"
	"github.com/tactical-intelligence/tactical-engine/internal/datasource"
	"github.com/tactical-intelligence/tactical-engine/internal/ingestor"
	"github.com/tactical-intelligence/tactical-engine/internal/natsbridge"
	"github.com/tactical-intelligence/tactical-engine/internal/processor"
	"github.com/tactical-intelligence/tactical-engine/internal/websocket"
)

// Server represents the tactical engine HTTP server
type Server struct {
	cfg               *config.Config
	processor         *processor.TacticalProcessor
	publisher         *natsbridge.Publisher
	wsServer          *websocket.Server
	dataSourceManager *datasource.Manager
	dataSourceHandler *datasource.Handler
	ingestor          *ingestor.Ingestor
	httpServer        *http.Server
}

// New creates a new tactical engine server
func New(cfg *config.Config) (*Server, error) {
	s := &Server{
		cfg: cfg,
	}

	// Initialize tactical processor
	s.processor = processor.NewTacticalProcessor(cfg.Style, cfg.WindowSize)
	log.Info().Int("window_seconds", cfg.WindowSize).Msg("Tactical processor initialized")

	// Initialize NATS publisher (optional - degrades gracefully)
	if cfg.NatsURL != "" {
		publisher, err := natsbridge.NewPublisher(cfg.NatsURL)
		if err != nil {
			log.Warn().Err(err).Msg("NATS unavailable - alerts will only go to WebSocket clients")
		} else {
			s.publisher = publisher
			log.Info().Str("url", cfg.NatsURL).Msg("Connected to NATS")
		}
	}

	// Initialize WebSocket server
	s.wsServer = websocket.New()

	// Initialize data source manager
	s.dataSourceManager = datasource.NewManager()
	s.dataSourceHandler = datasource.NewHandler(s.dataSourceManager)
	log.Info().Msg("Data source manager initialized with StatsBomb")

	// Initialize Opta ingestor
	s.ingestor = ingestor.New(s.processor)

	// Setup HTTP server
	s.setupHTTPServer()

	return s, nil
}

// setupHTTPServer configures the HTTP server and routes
func (s *Server) setupHTTPServer() {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", s.handleHealth)

	// Opta event ingestion endpoints
	mux.HandleFunc("/api/v1/events", s.ingestor.HandleEventPost)
	mux.HandleFunc("/api/v1/feed/f24", s.ingestor.HandleF24Feed)

	// WebSocket endpoint for live alerts
	mux.HandleFunc("/match/", s.wsServer.HandleWebSocket)

	// Processor stats
	mux.HandleFunc("/api/v1/stats", s.handleStats)

	// Data source endpoints
	mux.HandleFunc("/api/v1/data/sources", s.dataSourceHandler.HandleListSources)
	mux.HandleFunc("/api/v1/data/sources/info", s.dataSourceHandler.HandleSourceInfo)
	mux.HandleFunc("/api/v1/data/sources/active", s.dataSourceHandler.HandleSetActiveSource)
	mux.HandleFunc("/api/v1/data/competitions", s.dataSourceHandler.HandleGetCompetitions)
	mux.HandleFunc("/api/v1/data/matches", s.dataSourceHandler.HandleGetMatches)
	mux.HandleFunc("/api/v1/data/events", s.dataSourceHandler.HandleGetEvents)
	mux.HandleFunc("/api/v1/data/health", s.dataSourceHandler.HandleHealthCheck)

	addr := fmt.Sprintf(":%s", s.cfg.Port)
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      corsMiddleware(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

// Start starts the server and alert processing
func (s *Server) Start(ctx context.Context) error {
	// Start alert consumer goroutine
	go s.processAlerts(ctx)

	// Start HTTP server
	go func() {
		log.Info().Str("addr", s.httpServer.Addr).Msg("HTTP server listening")
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server failed")
		}
	}()

	return nil
}

// processAlerts handles incoming tactical alerts
func (s *Server) processAlerts(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case alert := <-s.processor.AlertChannel:
			log.Info().
				Str("severity", alert.Severity).
				Str("type", alert.AlertType).
				Str("message", alert.Message).
				Msg("Tactical alert generated")

			// Broadcast to WebSocket clients
			s.wsServer.BroadcastAlert(alert, s.cfg.MatchID)

			// Publish to NATS if available
			if s.publisher != nil {
				if err := s.publisher.PublishAlert(alert, s.cfg.MatchID); err != nil {
					log.Error().Err(err).Msg("Failed to publish alert to NATS")
				}
			}
		}
	}
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	log.Info().Msg("Shutting down server...")

	// Shutdown HTTP server
	if err := s.httpServer.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("HTTP server shutdown error")
		return err
	}

	// Close NATS connection
	if s.publisher != nil {
		s.publisher.Close()
	}

	log.Info().Msg("Server shutdown complete")
	return nil
}

// handleHealth handles health check requests
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"ok","style":"%s"}`, s.cfg.Style.Name)
}

// handleStats handles processor statistics requests
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := s.processor.GetStats()
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"events_processed":%d,"alerts_generated":%d,"window_events":%d,"directness_ratio":%.3f}`,
		stats.EventsProcessed, stats.AlertsGenerated, stats.WindowEvents, stats.DirectnessRatio)
}

// corsMiddleware adds CORS headers to responses
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
