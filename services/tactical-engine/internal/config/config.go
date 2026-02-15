package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/tactical-intelligence/tactical-engine/internal/models"
)

// Config holds application configuration
type Config struct {
	Port       string
	LogLevel   string
	NatsURL    string
	MatchID    string
	WindowSize int
	Style      models.TacticalStyle
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	RedisURL   string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{
		Port:       getEnv("PORT", "8080"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
		NatsURL:    getEnv("NATS_URL", "nats://localhost:4222"),
		MatchID:    getEnv("MATCH_ID", ""),
		WindowSize: getEnvInt("WINDOW_SIZE", 30),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBName:     getEnv("DB_NAME", "tactical_intelligence"),
		DBUser:     getEnv("DB_USER", "coach"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		RedisURL:   getEnv("REDIS_URL", "localhost:6379"),
	}

	// Load tactical style
	styleConfig := getEnv("STYLE_CONFIG", "")
	if styleConfig != "" {
		style, err := loadStyleFromFile(styleConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to load style config: %w", err)
		}
		cfg.Style = style
	} else {
		// Use default style
		defaultStyle := getEnv("DEFAULT_STYLE", "gegenpressing")
		cfg.Style = getDefaultStyle(defaultStyle)
	}

	return cfg, nil
}

func loadStyleFromFile(path string) (models.TacticalStyle, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return models.TacticalStyle{}, err
	}

	var style models.TacticalStyle
	if err := json.Unmarshal(data, &style); err != nil {
		return models.TacticalStyle{}, err
	}

	return style, nil
}

func getDefaultStyle(name string) models.TacticalStyle {
	styles := map[string]models.TacticalStyle{
		"gegenpressing": {
			Name:                 "Gegenpressing",
			VerticalityThreshold: 15.0,
			PressingHeight:       65.0,
			WidthPreference:      68.0,
			DirectnessIndex:      0.65,
		},
		"positional_play": {
			Name:                 "Positional Play",
			VerticalityThreshold: 8.0,
			PressingHeight:       58.0,
			WidthPreference:      70.0,
			DirectnessIndex:      0.45,
		},
		"counter_attack": {
			Name:                 "Counter Attack",
			VerticalityThreshold: 20.0,
			PressingHeight:       40.0,
			WidthPreference:      55.0,
			DirectnessIndex:      0.75,
		},
	}

	if style, exists := styles[name]; exists {
		return style
	}

	return styles["gegenpressing"]
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
