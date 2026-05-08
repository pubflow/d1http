package d1http

import (
	"context"
	"net/http"
	"time"
)

type BookmarkResponse struct {
	Bookmark string `json:"bookmark,omitempty"`
}

type RestoreRequest struct {
	Bookmark  string     `json:"bookmark,omitempty"`
	Timestamp *time.Time `json:"timestamp,omitempty"`
}

type RestoreResponse struct {
	Bookmark string `json:"bookmark,omitempty"`
	Message  string `json:"message,omitempty"`
}

func (c *Client) GetBookmark(ctx context.Context, databaseID string) (*BookmarkResponse, error) {
	id, err := c.databaseID(databaseID)
	if err != nil {
		return nil, err
	}
	var env envelope[BookmarkResponse]
	err = c.do(ctx, http.MethodGet, apiPath("accounts", c.cfg.AccountID, "d1/database", id, "time_travel/bookmark"), nil, nil, &env)
	return &env.Result, err
}

func (c *Client) Restore(ctx context.Context, databaseID string, req RestoreRequest) (*RestoreResponse, error) {
	id, err := c.databaseID(databaseID)
	if err != nil {
		return nil, err
	}
	var env envelope[RestoreResponse]
	err = c.do(ctx, http.MethodPost, apiPath("accounts", c.cfg.AccountID, "d1/database", id, "time_travel/restore"), nil, req, &env)
	return &env.Result, err
}
