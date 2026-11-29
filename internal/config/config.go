package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

const (
	APIEndpoint       = "https://nova-backups.novaardiansyah.id/api"
	PollInterval      = 10 * time.Second
	HeartbeatInterval = 30 * time.Second
	WorkDir           = "/tmp/nova-backups"
	RarBin            = "rar"
	AgentVersion      = "1.0.0"
)

type Config struct {
	APIEndpoint       string
	APIKey            string
	PollInterval      time.Duration
	HeartbeatInterval time.Duration
	WorkDir           string
	RarBin            string
	AgentVersion      string
}

func Load() (Config, error) {
	apiKey := strings.TrimSpace(os.Getenv("API_KEY"))
	if apiKey == "" {
		return Config{}, errors.New("API_KEY is required")
	}

	return Config{
		APIEndpoint:       APIEndpoint,
		APIKey:            apiKey,
		PollInterval:      PollInterval,
		HeartbeatInterval: HeartbeatInterval,
		WorkDir:           WorkDir,
		RarBin:            RarBin,
		AgentVersion:      AgentVersion,
	}, nil
}
