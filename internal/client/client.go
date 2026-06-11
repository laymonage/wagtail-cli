// Package client is the only package that talks to the Wagtail API v3 over the
// network. It wraps the generated low-level client (internal/api) with friendly
// methods, injects the bearer token, parses django-ninja error bodies into APIError,
// and (when verbose) dumps requests/responses to stderr with the token redacted.
//
// Read methods return raw JSON (json.RawMessage / decoded map[string]any) rather than
// fully-typed structs, because the API's response bodies are currently untyped
// (additionalProperties:true) and we must not drop fields we don't model.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/wagtail/wagtail-cli/internal/api"
)

// Client is the high-level API client used by commands.
type Client struct {
	gen     *api.Client
	http    *http.Client
	origin  string
	token   string
	verbose bool
}

// Option configures a Client.
type Option func(*Client)

// WithVerbose enables request/response logging to stderr (token redacted).
func WithVerbose(v bool) Option {
	return func(c *Client) { c.verbose = v }
}

// New constructs a Client for the given API base URL and bearer token. The token may
// be empty for the one unauthenticated endpoint (ObtainToken); all other calls will
// fail with 401 if it is missing.
//
// The Wagtail spec declares no `servers` and every operation path is absolute from the
// origin (e.g. /api/v3/pages/). The generated client resolves operation paths against
// the server URL, so we must pass it the scheme+host origin only. Users naturally
// configure the full API base (".../api/v3"); originOf reduces either form to the
// origin so both work and we never double the /api/v3 prefix.
func New(baseURL, token string, opts ...Option) (*Client, error) {
	c := &Client{token: token}
	for _, opt := range opts {
		opt(c)
	}
	origin, err := originOf(baseURL)
	if err != nil {
		return nil, err
	}
	gen, err := api.NewClient(origin, api.WithRequestEditorFn(c.authEditor))
	if err != nil {
		return nil, err
	}
	c.gen = gen
	c.origin = origin
	c.http = http.DefaultClient
	return c, nil
}

// originOf returns the scheme://host[:port] origin of a URL, discarding any path. It
// requires an absolute URL with a scheme and host.
func originOf(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid API URL %q: %w", raw, err)
	}
	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("invalid API URL %q: expected an absolute URL like http://host:port/api/v3", raw)
	}
	return u.Scheme + "://" + u.Host, nil
}

// authEditor injects the Authorization header on every request that has a token.
func (c *Client) authEditor(_ context.Context, req *http.Request) error {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	return nil
}

// do executes a generated-client call, optionally logging it, then reads the body and
// converts any non-2xx into an *APIError. It returns the raw body bytes on success.
func (c *Client) do(call func() (*http.Response, error)) ([]byte, error) {
	resp, err := call()
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if c.verbose {
		c.dump(resp)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if !isSuccess(resp.StatusCode) {
		return nil, parseAPIError(resp.StatusCode, body)
	}
	return body, nil
}

// doJSON sends a request with an optional JSON body to origin+path and returns the
// response body on success. It exists because the create/update operations have no
// requestBody in the OpenAPI spec, so the generated client offers no body-accepting
// method; we construct the request ourselves while reusing the same auth, logging, and
// error handling as do(). path must be absolute (e.g. "/api/v3/pages/").
func (c *Client) doJSON(ctx context.Context, method, path string, body any) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encoding request body: %w", err)
		}
		reader = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.origin+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if err := c.authEditor(ctx, req); err != nil {
		return nil, err
	}
	return c.do(func() (*http.Response, error) { return c.http.Do(req) })
}

// dump writes the request line and response to stderr for debugging, redacting the
// bearer token in the Authorization header.
func (c *Client) dump(resp *http.Response) {
	if resp.Request != nil {
		reqDump, err := httputil.DumpRequestOut(redactAuth(resp.Request), false)
		if err == nil {
			fmt.Fprintf(os.Stderr, "> %s", reqDump)
		}
	}
	fmt.Fprintf(os.Stderr, "< %s %s\n", resp.Proto, resp.Status)
}

// redactAuth returns a shallow copy of req with the Authorization header masked, so
// dumping never leaks the token.
func redactAuth(req *http.Request) *http.Request {
	clone := req.Clone(req.Context())
	if clone.Header.Get("Authorization") != "" {
		clone.Header.Set("Authorization", "Bearer [REDACTED]")
	}
	return clone
}
