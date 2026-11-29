package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"nova-backups-agent/internal/client"
	"nova-backups-agent/internal/config"
	"nova-backups-agent/internal/runner"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		log.Error("invalid agent configuration", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cli := client.New(cfg.APIEndpoint, cfg.APIKey)
	r := runner.New(cfg, cli, log)

	log.Info("starting nova-backups-agent", "api_endpoint", cfg.APIEndpoint, "poll_interval", cfg.PollInterval.String())
	if err := r.Run(ctx); err != nil {
		log.Error("agent exited with error", "error", err)
		os.Exit(1)
	}
}
