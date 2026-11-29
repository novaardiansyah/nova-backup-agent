package tests

import (
	"os"
	"path/filepath"
	"testing"

	"nova-backups-agent/internal/scanner"
)

func TestIsExcluded(t *testing.T) {
	exclusions := []string{"node_modules/*", "*.log", ".git/*"}

	cases := []struct {
		path string
		want bool
	}{
		{"src/main.go", false},
		{"node_modules/pkg/index.js", true},
		{"storage/app.log", true},
		{".git/HEAD", true},
	}

	for _, tc := range cases {
		if got := scanner.IsExcluded(tc.path, exclusions); got != tc.want {
			t.Errorf("IsExcluded(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestCollectFiles(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "node_modules", "pkg"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "src"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "src", "app.txt"), []byte("ok"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "node_modules", "pkg", "bad.js"), []byte("skip"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "debug.log"), []byte("skip"), 0o644)

	files, err := scanner.CollectFiles(dir, []string{"node_modules/*", "*.log"})
	if err != nil {
		t.Fatalf("CollectFiles failed: %v", err)
	}

	if len(files) != 1 || filepath.Base(files[0]) != "app.txt" {
		t.Fatalf("unexpected collected files: %v", files)
	}
}
