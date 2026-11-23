package gdrive

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"time"
)

type UploadResult struct {
	FileID string
	Name   string
	Size   int64
}

func UploadFile(ctx context.Context, accessToken, localPath, folderID string) (UploadResult, error) {
	if accessToken == "" {
		return UploadResult{}, fmt.Errorf("missing Google Drive access token")
	}

	f, err := os.Open(localPath)
	if err != nil {
		return UploadResult{}, fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return UploadResult{}, fmt.Errorf("stat archive: %w", err)
	}

	filename := filepath.Base(localPath)
	metadata := map[string]any{
		"name": filename,
	}
	if folderID != "" && folderID != "root" {
		metadata["parents"] = []string{folderID}
	}
	metaBytes, err := json.Marshal(metadata)
	if err != nil {
		return UploadResult{}, err
	}

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)

	go func() {
		defer pw.Close()
		metaHeader := textproto.MIMEHeader{}
		metaHeader.Set("Content-Type", "application/json; charset=UTF-8")
		partMeta, err := mw.CreatePart(metaHeader)
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		if _, err := partMeta.Write(metaBytes); err != nil {
			_ = pw.CloseWithError(err)
			return
		}

		fileHeader := textproto.MIMEHeader{}
		fileHeader.Set("Content-Type", "application/vnd.rar")
		partFile, err := mw.CreatePart(fileHeader)
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		if _, err := io.Copy(partFile, f); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = mw.Close()
	}()

	url := "https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart&fields=id,name,size"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, pr)
	if err != nil {
		return UploadResult{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "multipart/related; boundary="+mw.Boundary())

	httpClient := &http.Client{Timeout: 30 * time.Minute}
	res, err := httpClient.Do(req)
	if err != nil {
		return UploadResult{}, fmt.Errorf("google drive upload request: %w", err)
	}
	defer res.Body.Close()

	var respBuf bytes.Buffer
	_, _ = io.Copy(&respBuf, io.LimitReader(res.Body, 1<<20))

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return UploadResult{}, fmt.Errorf("google drive API returned %d: %s", res.StatusCode, respBuf.String())
	}

	var parsed struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Size string `json:"size"`
	}
	if err := json.Unmarshal(respBuf.Bytes(), &parsed); err != nil {
		return UploadResult{}, fmt.Errorf("decode google drive response: %w", err)
	}

	return UploadResult{
		FileID: parsed.ID,
		Name:   parsed.Name,
		Size:   stat.Size(),
	}, nil
}
