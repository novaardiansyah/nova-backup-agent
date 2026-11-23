package archive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type Options struct {
	RarBin           string
	OutputPath       string
	Files            []string
	CompressionLevel int
	EncryptArchive   bool
	EncryptFileNames bool
	Password         string
}

type Result struct {
	OutputPath     string
	FileSize       int64
	ChecksumSHA256 string
}

func CreateRAR(ctx context.Context, opts Options) (Result, error) {
	if len(opts.Files) == 0 {
		return Result{}, fmt.Errorf("no files to archive")
	}

	if err := os.MkdirAll(filepath.Dir(opts.OutputPath), 0o755); err != nil {
		return Result{}, fmt.Errorf("create output dir: %w", err)
	}

	listFile, err := os.CreateTemp("", "nova-rar-files-*.txt")
	if err != nil {
		return Result{}, fmt.Errorf("create file list: %w", err)
	}
	listPath := listFile.Name()
	defer os.Remove(listPath)

	for _, f := range opts.Files {
		if _, err := fmt.Fprintln(listFile, f); err != nil {
			listFile.Close()
			return Result{}, fmt.Errorf("write file list: %w", err)
		}
	}
	if err := listFile.Close(); err != nil {
		return Result{}, err
	}

	level := opts.CompressionLevel
	if level < 0 {
		level = 0
	}
	if level > 5 {
		level = 5
	}

	args := []string{"a", "-idq", "-ep1", "-m" + strconv.Itoa(level)}
	if opts.EncryptArchive && opts.Password != "" {
		if opts.EncryptFileNames {
			args = append(args, "-hp"+opts.Password)
		} else {
			args = append(args, "-p"+opts.Password)
		}
	}
	args = append(args, opts.OutputPath, "@"+listPath)

	cmd := exec.CommandContext(ctx, opts.RarBin, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Never include command args (which may contain password) in error output.
		return Result{}, fmt.Errorf("rar archive creation failed (%w): %s", err, strings.TrimSpace(string(output)))
	}

	info, err := os.Stat(opts.OutputPath)
	if err != nil {
		return Result{}, fmt.Errorf("stat archive: %w", err)
	}

	sum, err := FileSHA256(opts.OutputPath)
	if err != nil {
		return Result{}, fmt.Errorf("compute sha256: %w", err)
	}

	return Result{
		OutputPath:     opts.OutputPath,
		FileSize:       info.Size(),
		ChecksumSHA256: sum,
	}, nil
}

func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
