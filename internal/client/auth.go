package client

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/wagtail/wagtail-cli/internal/api"
)

// TokenResult is the decoded response from ObtainToken.
type TokenResult struct {
	Token    string `json:"token"`
	Username string `json:"username"`
}

// ObtainToken exchanges a username/password for a bearer token. This is the only
// endpoint that does not require an existing token.
func (c *Client) ObtainToken(ctx context.Context, username, password string) (*TokenResult, error) {
	body, err := c.do(func() (*http.Response, error) {
		return c.gen.WagtailWriteApiEndpointsAuthObtainToken(ctx, api.TokenRequest{
			Username: username,
			Password: password,
		})
	})
	if err != nil {
		return nil, err
	}
	var out TokenResult
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
