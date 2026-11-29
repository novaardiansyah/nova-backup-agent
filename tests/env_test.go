package tests

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadDotEnv(t *testing.T) {
	t.Helper()

	if strings.TrimSpace(os.Getenv("API_KEY")) != "" {
		return
	}

	envPath := filepath.Join("..", ".env")
	file, err := os.Open(envPath)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" && os.Getenv(key) == "" {
			t.Setenv(key, val)
		}
	}
}

func requireAPIKey(t *testing.T) string {
	t.Helper()
	loadDotEnv(t)

	apiKey := strings.TrimSpace(os.Getenv("API_KEY"))
	if apiKey == "" {
		t.Skip("API_KEY is not set in .env")
	}

	return apiKey
}
