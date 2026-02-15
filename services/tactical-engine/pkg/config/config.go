package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/tactical-intelligence/tactical-engine/pkg/alerts"
)

type Config struct {
	Style      alerts.StyleOfPlay
	WindowSize int
	NatsURL    string
	Port       string
	MatchID    string
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	RedisURL   string
}

func Load() (*Config, error) {
	cfg := &Config{
		WindowSize: 30,
		NatsURL:    getEnv("NATS_URL", "nats://localhost:4222"),
		Port:       getEnv("PORT", "8080"),
		MatchID:    getEnv("MATCH_ID", ""),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBName:     getEnv("DB_NAME", "tactical_intelligence"),
		DBUser:     getEnv("DB_USER", "coach"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		RedisURL:   getEnv("REDIS_URL", "localhost:6379"),
	}

	if ws := os.Getenv("WINDOW_SIZE"); ws != "" {
		if v, err := strconv.Atoi(ws); err == nil {
			cfg.WindowSize = v
		}
	}

	// Load style from config file or use default
	stylePath := getEnv("STYLE_CONFIG", "")
	if stylePath != "" {
		style, err := loadStyleFromFile(stylePath)
		if err != nil {
			return nil, fmt.Errorf("failed to load style config: %w", err)
		}
		cfg.Style = *style
	} else {
		styleName := getEnv("DEFAULT_STYLE", "gegenpressing")
		cfg.Style = getDefaultStyle(styleName)
	}

	return cfg, nil
}

func loadStyleFromFile(path string) (*alerts.StyleOfPlay, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading style file: %w", err)
	}

	var raw struct {
		Name                 string  `json:"name"`
		VerticalityThreshold float64 `json:"verticality_threshold"`
		PressingHeight       float64 `json:"pressing_height"`
		WidthPreference      float64 `json:"width_preference"`
		DirectnessIndex      float64 `json:"directness_index"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing style JSON: %w", err)
	}

	return &alerts.StyleOfPlay{
		Name:                 raw.Name,
		VerticalityThreshold: raw.VerticalityThreshold,
		PressingHeight:       raw.PressingHeight,
		WidthPreference:      raw.WidthPreference,
		DirectnessIndex:      raw.DirectnessIndex,
	}, nil
}

func getDefaultStyle(name string) alerts.StyleOfPlay {
	styles := map[string]alerts.StyleOfPlay{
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

	if style, ok := styles[name]; ok {
		return style
	}
	return styles["gegenpressing"]
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
