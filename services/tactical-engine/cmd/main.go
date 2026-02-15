package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/tactical-intelligence/tactical-engine/internal/config"
	"github.com/tactical-intelligence/tactical-engine/internal/datasource"
	"github.com/tactical-intelligence/tactical-engine/internal/ingestor"
	"github.com/tactical-intelligence/tactical-engine/internal/natsbridge"
	"github.com/tactical-intelligence/tactical-engine/internal/processor"
	"github.com/tactical-intelligence/tactical-engine/internal/websocket"
)

func main() {
	// Configure structured logging
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs
	logLevel := os.Getenv("LOG_LEVEL")
	switch logLevel {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "warn":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	log.Info().Msg("Starting Tactical Intelligence Engine")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}
	log.Info().Str("style", cfg.Style.Name).Msg("Loaded tactical style")

	// Create context with cancellation for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize tactical processor
	tacticalProcessor := processor.NewTacticalProcessor(cfg.Style, cfg.WindowSize)
	log.Info().Int("window_seconds", cfg.WindowSize).Msg("Tactical processor initialized")

	// Initialize NATS publisher (optional - degrades gracefully)
	var publisher *natsbridge.Publisher
	if cfg.NatsURL != "" {
		publisher, err = natsbridge.NewPublisher(cfg.NatsURL)
		if err != nil {
			log.Warn().Err(err).Msg("NATS unavailable - alerts will only go to WebSocket clients")
		} else {
			defer publisher.Close()
			log.Info().Str("url", cfg.NatsURL).Msg("Connected to NATS")
		}
	}

	// Initialize WebSocket server
	wsServer := websocket.New()

	// Initialize data source manager
	dataSourceManager := datasource.NewManager()
	dataSourceHandler := datasource.NewHandler(dataSourceManager)
	log.Info().Msg("Data source manager initialized with StatsBomb")

	// Start alert consumer goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case alert := <-tacticalProcessor.AlertChannel:
				log.Info().
					Str("severity", alert.Severity).
					Str("type", alert.AlertType).
					Str("message", alert.Message).
					Msg("Tactical alert generated")

				// Broadcast to WebSocket clients
				wsServer.BroadcastAlert(alert, cfg.MatchID)

				// Publish to NATS if available
				if publisher != nil {
					if err := publisher.PublishAlert(alert, cfg.MatchID); err != nil {
						log.Error().Err(err).Msg("Failed to publish alert to NATS")
					}
				}
			}
		}
	}()

	// Initialize Opta ingestor
	optaIngestor := ingestor.New(tacticalProcessor)

	// Set up HTTP routes
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ok","style":"%s","uptime":"%s"}`, cfg.Style.Name, time.Since(time.Now()).String())
	})

	// Opta event ingestion endpoint
	mux.HandleFunc("/api/v1/events", optaIngestor.HandleEventPost)

	// Opta F24 XML feed endpoint
	mux.HandleFunc("/api/v1/feed/f24", optaIngestor.HandleF24Feed)

	// WebSocket endpoint for live alerts
	mux.HandleFunc("/match/", wsServer.HandleWebSocket)

	// Processor stats
	mux.HandleFunc("/api/v1/stats", func(w http.ResponseWriter, r *http.Request) {
		stats := tacticalProcessor.GetStats()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"events_processed":%d,"alerts_generated":%d,"window_events":%d,"directness_ratio":%.3f}`,
			stats.EventsProcessed, stats.AlertsGenerated, stats.WindowEvents, stats.DirectnessRatio)
	})

	// Data source endpoints
	mux.HandleFunc("/api/v1/data/sources", dataSourceHandler.HandleListSources)
	mux.HandleFunc("/api/v1/data/sources/info", dataSourceHandler.HandleSourceInfo)
	mux.HandleFunc("/api/v1/data/sources/active", dataSourceHandler.HandleSetActiveSource)
	mux.HandleFunc("/api/v1/data/competitions", dataSourceHandler.HandleGetCompetitions)
	mux.HandleFunc("/api/v1/data/matches", dataSourceHandler.HandleGetMatches)
	mux.HandleFunc("/api/v1/data/events", dataSourceHandler.HandleGetEvents)
	mux.HandleFunc("/api/v1/data/health", dataSourceHandler.HandleHealthCheck)

	// Start HTTP server
	addr := fmt.Sprintf(":%s", cfg.Port)
	server := &http.Server{
		Addr:         addr,
		Handler:      corsMiddleware(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info().Str("addr", addr).Msg("HTTP server listening")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server failed")
		}
	}()

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigChan
	log.Info().Str("signal", sig.String()).Msg("Shutdown signal received")

	// Graceful shutdown
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("HTTP server shutdown error")
	}

	log.Info().Msg("Tactical engine stopped")
}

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
