package tests

import (
	"testing"
	"time"

	"nova-backups-agent/internal/config"
)

func TestLoadMissingAPIKeyReturnsError(t *testing.T) {
	t.Setenv("API_KEY", "")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected error when API_KEY is missing")
	}
}

func TestLoadUsesEnvAPIKeyAndHardcodedSettings(t *testing.T) {
	apiKey := requireAPIKey(t)

	t.Setenv("API_KEY", "  "+apiKey+"  ")
	t.Setenv("PANEL_URL", "http://ignored.local")
	t.Setenv("POLL_INTERVAL", "999s")
	t.Setenv("HEARTBEAT_INTERVAL", "999s")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.APIKey != apiKey {
		t.Fatalf("unexpected APIKey: got %q, want %q", cfg.APIKey, apiKey)
	}
	if cfg.APIEndpoint != "https://nova-backups.novaardiansyah.id/api" {
		t.Fatalf("unexpected APIEndpoint: %q", cfg.APIEndpoint)
	}
	if cfg.PollInterval != 10*time.Second {
		t.Fatalf("unexpected PollInterval: %v", cfg.PollInterval)
	}
	if cfg.HeartbeatInterval != 30*time.Second {
		t.Fatalf("unexpected HeartbeatInterval: %v", cfg.HeartbeatInterval)
	}
}
