package d1http

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

const DefaultBaseURL = "https://api.cloudflare.com/client/v4"

type Config struct {
	AccountID  string
	DatabaseID string
	APIToken   string
	BaseURL    string
	HTTPClient *http.Client
	UserAgent  string
	Retry      RetryConfig
}

type RetryConfig struct {
	MaxRetries int
	MinBackoff time.Duration
	MaxBackoff time.Duration
}

func (c Config) withDefaults() Config {
	c.AccountID = strings.TrimSpace(c.AccountID)
	c.DatabaseID = strings.TrimSpace(c.DatabaseID)
	c.APIToken = strings.TrimSpace(c.APIToken)
	if c.BaseURL == "" {
		c.BaseURL = DefaultBaseURL
	}
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")
	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	if c.UserAgent == "" {
		c.UserAgent = "d1http/0.1"
	}
	if c.Retry.MinBackoff <= 0 {
		c.Retry.MinBackoff = 200 * time.Millisecond
	}
	if c.Retry.MaxBackoff <= 0 {
		c.Retry.MaxBackoff = 2 * time.Second
	}
	return c
}

func (c Config) validateBase() error {
	if c.AccountID == "" {
		return errors.New("d1http: AccountID is required")
	}
	if c.APIToken == "" {
		return errors.New("d1http: APIToken is required")
	}
	return nil
}
