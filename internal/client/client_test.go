package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientAppendsV1AgentPathsToAPIEndpoint(t *testing.T) {
	var gotPath, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	cli := New(srv.URL+"/api/", "NB2611291-01a226369d8470cbae5ab1d4a87a0614")
	err := cli.Heartbeat(context.Background(), HeartbeatRequest{
		Hostname:     "srv-01",
		AgentVersion: "1.0.0",
		Status:       "online",
	})
	if err != nil {
		t.Fatalf("Heartbeat failed: %v", err)
	}

	if gotPath != "/api/v1/agent/heartbeat" {
		t.Fatalf("expected path /api/v1/agent/heartbeat, got %q", gotPath)
	}
	if gotAuth != "Bearer NB2611291-01a226369d8470cbae5ab1d4a87a0614" {
		t.Fatalf("unexpected Authorization header: %q", gotAuth)
	}
}
