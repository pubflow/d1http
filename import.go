package d1http

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"io"
	"net/http"
	"time"
)

type ImportRequest struct {
	Action string `json:"action"`
	Etag   string `json:"etag,omitempty"`
}

type ImportResponse struct {
	AtBookmark string        `json:"at_bookmark,omitempty"`
	Error      string        `json:"error,omitempty"`
	Filename   string        `json:"filename,omitempty"`
	Messages   []string      `json:"messages,omitempty"`
	Result     *ImportResult `json:"result,omitempty"`
	Status     string        `json:"status,omitempty"`
	Success    bool          `json:"success,omitempty"`
	Type       string        `json:"type,omitempty"`
	UploadURL  string        `json:"upload_url,omitempty"`
}

type ImportResult struct {
	FinalBookmark string    `json:"final_bookmark,omitempty"`
	Meta          QueryMeta `json:"meta,omitempty"`
	NumQueries    float64   `json:"num_queries,omitempty"`
}

func (c *Client) InitImport(ctx context.Context, databaseID, etag string) (*ImportResponse, error) {
	return c.importAction(ctx, databaseID, ImportRequest{Action: "init", Etag: etag})
}

func (c *Client) IngestImport(ctx context.Context, databaseID, etag string) (*ImportResponse, error) {
	return c.importAction(ctx, databaseID, ImportRequest{Action: "ingest", Etag: etag})
}

func (c *Client) PollImport(ctx context.Context, databaseID, etag string) (*ImportResponse, error) {
	return c.importAction(ctx, databaseID, ImportRequest{Action: "poll", Etag: etag})
}

func (c *Client) importAction(ctx context.Context, databaseID string, req ImportRequest) (*ImportResponse, error) {
	id, err := c.databaseID(databaseID)
	if err != nil {
		return nil, err
	}
	var env envelope[ImportResponse]
	err = c.do(ctx, http.MethodPost, apiPath("accounts", c.cfg.AccountID, "d1/database", id, "import"), nil, req, &env)
	return &env.Result, err
}

func (c *Client) UploadImportSQL(ctx context.Context, uploadURL string, data []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/sql")
	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Body: string(body)}
	}
	return nil
}

func (c *Client) ImportSQL(ctx context.Context, databaseID string, data []byte, interval time.Duration) (*ImportResponse, error) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	etag := MD5Hex(data)
	initRes, err := c.InitImport(ctx, databaseID, etag)
	if err != nil {
		return nil, err
	}
	if initRes.UploadURL != "" {
		if err := c.UploadImportSQL(ctx, initRes.UploadURL, data); err != nil {
			return nil, err
		}
	}
	res, err := c.IngestImport(ctx, databaseID, etag)
	if err != nil {
		return nil, err
	}
	for res.Status != "complete" && res.Status != "error" {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
		res, err = c.PollImport(ctx, databaseID, etag)
		if err != nil {
			return nil, err
		}
	}
	return res, nil
}

func MD5Hex(data []byte) string {
	sum := md5.Sum(data)
	return hex.EncodeToString(sum[:])
}
