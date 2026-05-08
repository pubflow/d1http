package d1http

import (
	"context"
	"fmt"
)

type Client struct {
	cfg Config
}

func New(cfg Config) *Client {
	cfg = cfg.withDefaults()
	return &Client{cfg: cfg}
}

func (c *Client) Config() Config {
	return c.cfg
}

func (c *Client) databaseID(id string) (string, error) {
	if id != "" {
		return id, nil
	}
	if c.cfg.DatabaseID != "" {
		return c.cfg.DatabaseID, nil
	}
	return "", fmt.Errorf("d1http: database id is required")
}

func (c *Client) Ping(ctx context.Context) error {
	_, err := c.VerifyUserToken(ctx)
	return err
}
