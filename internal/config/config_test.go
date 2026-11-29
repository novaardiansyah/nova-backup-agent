package config

import (
	"testing"
	"time"
)

func TestLoadRequiresAPIKeyAndUsesHardcodedDefaults(t *testing.T) {
	t.Setenv("API_KEY", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when API_KEY is missing")
	}

	t.Setenv("API_KEY", "  NB2611291-01a226369d8470cbae5ab1d4a87a0614  ")
	t.Setenv("PANEL_URL", "http://evil.local")
	t.Setenv("POLL_INTERVAL", "999s")
	t.Setenv("HEARTBEAT_INTERVAL", "999s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.APIKey != "NB2611291-01a226369d8470cbae5ab1d4a87a0614" {
		t.Fatalf("unexpected APIKey: %q", cfg.APIKey)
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
