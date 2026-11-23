package runner

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"nova-backups-agent/internal/archive"
	"nova-backups-agent/internal/client"
	"nova-backups-agent/internal/config"
	"nova-backups-agent/internal/gdrive"
	"nova-backups-agent/internal/scanner"
)

type Runner struct {
	cfg    config.Config
	client *client.Client
	log    *slog.Logger
}

func New(cfg config.Config, cli *client.Client, log *slog.Logger) *Runner {
	return &Runner{cfg: cfg, client: cli, log: log}
}

func (r *Runner) Run(ctx context.Context) error {
	hostname, _ := os.Hostname()
	r.sendHeartbeat(ctx, hostname, "online")

	hbTicker := time.NewTicker(r.cfg.HeartbeatInterval)
	pollTicker := time.NewTicker(r.cfg.PollInterval)
	defer hbTicker.Stop()
	defer pollTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.log.Info("graceful shutdown requested")
			return nil
		case <-hbTicker.C:
			r.sendHeartbeat(ctx, hostname, "online")
		case <-pollTicker.C:
			r.pollAndExecute(ctx, hostname)
		}
	}
}

func (r *Runner) sendHeartbeat(ctx context.Context, hostname, status string) {
	hbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := r.client.Heartbeat(hbCtx, client.HeartbeatRequest{
		Hostname:     hostname,
		AgentVersion: r.cfg.AgentVersion,
		Status:       status,
	}); err != nil {
		r.log.Warn("heartbeat failed", "error", err)
	}
}

func (r *Runner) pollAndExecute(ctx context.Context, hostname string) {
	task, err := r.client.ClaimTask(ctx)
	if err != nil {
		r.log.Warn("claim task failed", "error", err)
		return
	}
	if task == nil {
		return
	}

	r.log.Info("claimed task", "task_uid", task.UID, "profile", task.ProfileName, "attempt", task.Attempts)
	r.sendHeartbeat(ctx, hostname, "busy")
	defer r.sendHeartbeat(ctx, hostname, "online")

	if err := r.executeTask(ctx, task); err != nil {
		r.log.Error("task execution failed", "task_uid", task.UID, "error", err)
		if failErr := r.client.FailTask(context.Background(), task.UID, task.LeaseToken, err.Error()); failErr != nil {
			r.log.Error("failed to report task failure", "task_uid", task.UID, "error", failErr)
		}
	}
}

func (r *Runner) executeTask(ctx context.Context, task *client.ClaimedTask) error {
	if task.ProfileVersion == nil {
		return fmt.Errorf("task %s missing profile_version", task.UID)
	}

	_ = r.client.ReportEvent(ctx, task.UID, task.LeaseToken, "scan_started", "Scanning source paths.", nil)

	var allFiles []string
	for _, src := range task.Sources {
		var patterns []string
		for _, ex := range src.Exclusions {
			patterns = append(patterns, ex.Pattern)
		}
		files, err := scanner.CollectFiles(src.Path, patterns)
		if err != nil {
			return fmt.Errorf("scan source %s: %w", src.Path, err)
		}
		allFiles = append(allFiles, files...)
	}

	if len(allFiles) == 0 {
		return fmt.Errorf("no files matched for backup after exclusions")
	}

	_ = r.client.ReportEvent(ctx, task.UID, task.LeaseToken, "archive_started", fmt.Sprintf("Creating encrypted RAR archive from %d file(s).", len(allFiles)), map[string]any{"file_count": len(allFiles)})

	safeProfile := strings.ReplaceAll(strings.ToLower(task.ProfileName), " ", "-")
	filename := fmt.Sprintf("%s-%s.rar", safeProfile, time.Now().UTC().Format("20060102-150405"))
	outputPath := filepath.Join(r.cfg.WorkDir, task.BackupRunUID, filename)

	arcRes, err := archive.CreateRAR(ctx, archive.Options{
		RarBin:           r.cfg.RarBin,
		OutputPath:       outputPath,
		Files:            allFiles,
		CompressionLevel: task.ProfileVersion.CompressionLevel,
		EncryptArchive:   task.ProfileVersion.EncryptArchive,
		EncryptFileNames: task.ProfileVersion.EncryptFileNames,
		Password:         task.ProfileVersion.RarPassword,
	})
	if err != nil {
		return err
	}

	_ = r.client.ReportEvent(ctx, task.UID, task.LeaseToken, "archive_completed", "Encrypted RAR archive created.", map[string]any{
		"filename":        filename,
		"file_size":       arcRes.FileSize,
		"checksum_sha256": arcRes.ChecksumSHA256,
	})

	var uploads []client.UploadReport
	for _, dest := range task.Destinations {
		_ = r.client.ReportEvent(ctx, task.UID, task.LeaseToken, "upload_started", fmt.Sprintf("Uploading to %s (%s).", dest.Provider, dest.AccountEmail), nil)

		upRes, upErr := gdrive.UploadFile(ctx, dest.AccessToken, arcRes.OutputPath, dest.RemoteFolderID)
		if upErr != nil {
			uploads = append(uploads, client.UploadReport{
				StorageAccountUID: dest.StorageAccountUID,
				Status:            "failed",
				UploadedSize:      0,
				ErrorMessage:      upErr.Error(),
			})
			_ = r.client.ReportEvent(ctx, task.UID, task.LeaseToken, "upload_failed", upErr.Error(), nil)
			continue
		}

		uploads = append(uploads, client.UploadReport{
			StorageAccountUID: dest.StorageAccountUID,
			Status:            "completed",
			RemoteFileID:      upRes.FileID,
			RemoteFilename:    upRes.Name,
			UploadedSize:      upRes.Size,
		})
		_ = r.client.ReportEvent(ctx, task.UID, task.LeaseToken, "upload_completed", "Uploaded to Google Drive.", map[string]any{
			"remote_file_id": upRes.FileID,
		})
	}

	localStatus := "available"
	if !task.ProfileVersion.KeepLocalDefault {
		if rmErr := os.Remove(arcRes.OutputPath); rmErr == nil {
			_ = os.Remove(filepath.Dir(arcRes.OutputPath))
			localStatus = "deleted"
		}
	}

	return r.client.CompleteTask(ctx, task.UID, client.CompleteTaskRequest{
		LeaseToken: task.LeaseToken,
		Artifact: client.ArtifactReport{
			Filename:       filename,
			LocalPath:      arcRes.OutputPath,
			FileSize:       arcRes.FileSize,
			ChecksumSHA256: arcRes.ChecksumSHA256,
			KeepLocal:      task.ProfileVersion.KeepLocalDefault,
			LocalStatus:    localStatus,
		},
		Uploads: uploads,
	})
}
