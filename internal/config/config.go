package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	PanelURL          string
	AgentToken        string
	PollInterval      time.Duration
	HeartbeatInterval time.Duration
	WorkDir           string
	RarBin            string
	AgentVersion      string
}

func Load() (Config, error) {
	cfg := Config{
		PanelURL:          strings.TrimRight(os.Getenv("PANEL_URL"), "/"),
		AgentToken:        strings.TrimSpace(os.Getenv("AGENT_TOKEN")),
		PollInterval:      parseDuration("POLL_INTERVAL", 10*time.Second),
		HeartbeatInterval: parseDuration("HEARTBEAT_INTERVAL", 30*time.Second),
		WorkDir:           envOrDefault("WORK_DIR", "/tmp/nova-backups"),
		RarBin:            envOrDefault("RAR_BIN", "rar"),
		AgentVersion:      envOrDefault("AGENT_VERSION", "1.0.0"),
	}

	if cfg.PanelURL == "" {
		return Config{}, errors.New("PANEL_URL is required")
	}
	if cfg.AgentToken == "" {
		return Config{}, errors.New("AGENT_TOKEN is required")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func parseDuration(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if d, err := time.ParseDuration(raw); err == nil && d > 0 {
		return d
	}
	return fallback
}
