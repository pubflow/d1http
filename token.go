package d1http

import (
	"context"
	"net/http"
)

type TokenVerifyResult struct {
	ID        string `json:"id,omitempty"`
	Status    string `json:"status,omitempty"`
	NotBefore string `json:"not_before,omitempty"`
	ExpiresOn string `json:"expires_on,omitempty"`
	Policies  []any  `json:"policies,omitempty"`
}

func (c *Client) VerifyAccountToken(ctx context.Context) (*TokenVerifyResult, error) {
	var env envelope[TokenVerifyResult]
	err := c.do(ctx, http.MethodGet, apiPath("accounts", c.cfg.AccountID, "tokens/verify"), nil, nil, &env)
	return &env.Result, err
}

func (c *Client) VerifyUserToken(ctx context.Context) (*TokenVerifyResult, error) {
	var env envelope[TokenVerifyResult]
	err := c.do(ctx, http.MethodGet, apiPath("user/tokens/verify"), nil, nil, &env)
	return &env.Result, err
}
