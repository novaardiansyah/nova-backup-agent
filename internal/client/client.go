package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

type HeartbeatRequest struct {
	Hostname     string         `json:"hostname"`
	AgentVersion string         `json:"agent_version"`
	Status       string         `json:"status"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

type ExclusionRule struct {
	Pattern     string `json:"pattern"`
	PatternType string `json:"pattern_type"`
}

type SourceSpec struct {
	UID        string          `json:"uid"`
	Name       string          `json:"name"`
	Path       string          `json:"path"`
	Exclusions []ExclusionRule `json:"exclusions"`
}

type DestinationSpec struct {
	StorageAccountUID string `json:"storage_account_uid"`
	Provider          string `json:"provider"`
	AccountEmail      string `json:"account_email"`
	RemoteFolderID    string `json:"remote_folder_id"`
	IsRequired        bool   `json:"is_required"`
	AccessToken       string `json:"access_token"`
}

type ProfileVersionSpec struct {
	Version          int    `json:"version"`
	ArchiveFormat    string `json:"archive_format"`
	EncryptArchive   bool   `json:"encrypt_archive"`
	EncryptFileNames bool   `json:"encrypt_file_names"`
	RarPassword      string `json:"rar_password"`
	CompressionLevel int    `json:"compression_level"`
	KeepLocalDefault bool   `json:"keep_local_default"`
}

type ClaimedTask struct {
	UID            string              `json:"uid"`
	LeaseToken     string              `json:"lease_token"`
	TaskType       string              `json:"task_type"`
	Attempts       int                 `json:"attempts"`
	MaxAttempts    int                 `json:"max_attempts"`
	BackupRunUID   string              `json:"backup_run_uid"`
	ProfileName    string              `json:"profile_name"`
	ProfileVersion *ProfileVersionSpec `json:"profile_version"`
	Sources        []SourceSpec        `json:"sources"`
	Destinations   []DestinationSpec   `json:"destinations"`
}

type claimResponse struct {
	OK   bool         `json:"ok"`
	Task *ClaimedTask `json:"task"`
}

type ArtifactReport struct {
	Filename       string `json:"filename"`
	LocalPath      string `json:"local_path"`
	FileSize       int64  `json:"file_size"`
	ChecksumSHA256 string `json:"checksum_sha256"`
	KeepLocal      bool   `json:"keep_local"`
	LocalStatus    string `json:"local_status"`
}

type UploadReport struct {
	StorageAccountUID string `json:"storage_account_uid"`
	Status            string `json:"status"`
	RemoteFileID      string `json:"remote_file_id,omitempty"`
	RemoteFilename    string `json:"remote_filename,omitempty"`
	UploadedSize      int64  `json:"uploaded_size"`
	ErrorMessage      string `json:"error_message,omitempty"`
}

type CompleteTaskRequest struct {
	LeaseToken string         `json:"lease_token"`
	Artifact   ArtifactReport `json:"artifact"`
	Uploads    []UploadReport `json:"uploads"`
}

func (c *Client) Heartbeat(ctx context.Context, req HeartbeatRequest) error {
	return c.postJSON(ctx, "/v1/agent/heartbeat", req, nil)
}

func (c *Client) ClaimTask(ctx context.Context) (*ClaimedTask, error) {
	var resp claimResponse
	if err := c.postJSON(ctx, "/v1/agent/tasks/claim", map[string]any{}, &resp); err != nil {
		return nil, err
	}
	return resp.Task, nil
}

func (c *Client) ReportEvent(ctx context.Context, taskUID, leaseToken, eventType, message string, metadata map[string]any) error {
	payload := map[string]any{
		"lease_token": leaseToken,
		"event_type":  eventType,
		"message":     message,
		"metadata":    metadata,
	}
	return c.postJSON(ctx, fmt.Sprintf("/v1/agent/tasks/%s/events", taskUID), payload, nil)
}

func (c *Client) CompleteTask(ctx context.Context, taskUID string, req CompleteTaskRequest) error {
	return c.postJSON(ctx, fmt.Sprintf("/v1/agent/tasks/%s/complete", taskUID), req, nil)
}

func (c *Client) FailTask(ctx context.Context, taskUID, leaseToken, errMsg string) error {
	payload := map[string]any{
		"lease_token":   leaseToken,
		"error_message": errMsg,
	}
	return c.postJSON(ctx, fmt.Sprintf("/v1/agent/tasks/%s/fail", taskUID), payload, nil)
}

func (c *Client) postJSON(ctx context.Context, path string, body any, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil {
		return err
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("panel API %s returned %d: %s", path, res.StatusCode, string(respBytes))
	}

	if out != nil {
		if err := json.Unmarshal(respBytes, out); err != nil {
			return fmt.Errorf("decode %s response: %w", path, err)
		}
	}

	return nil
}
