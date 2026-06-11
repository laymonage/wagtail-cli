// Package config resolves the CLI's effective settings — API base URL, active
// profile, and bearer token — from three layers with a strict precedence:
//
//	flag  >  environment variable  >  config/credentials file
//
// Non-secret settings live in config.toml; bearer tokens live in a 0600
// credentials.toml. Both are keyed by profile so users can switch between
// dev/staging/prod with --profile (or WAGTAIL_PROFILE).
package config

import (
	"fmt"
	"os"
	"strings"
)

// Environment variable names.
const (
	EnvAPIURL  = "WAGTAIL_API_URL"
	EnvToken   = "WAGTAIL_API_TOKEN"
	EnvProfile = "WAGTAIL_PROFILE"
)

// DefaultProfile is used when none is selected via flag, env, or config.
const DefaultProfile = "default"

// Overrides carries the values supplied on the command line. Empty strings mean
// "not set" and fall through to the next layer.
type Overrides struct {
	APIURL  string
	Token   string
	Profile string
}

// Config is the fully-resolved configuration for one invocation.
type Config struct {
	Profile string
	APIURL  string
	Token   string // may be empty (e.g. before `auth login`)
}

// Resolve combines flag overrides, environment variables, and the on-disk files
// into the effective Config. It does not require a token to be present — callers
// that need one should check and surface a "run auth login" message.
func Resolve(o Overrides) (*Config, error) {
	profile := firstNonEmpty(o.Profile, os.Getenv(EnvProfile), DefaultProfile)

	file, err := Load()
	if err != nil {
		return nil, err
	}
	creds, err := LoadCredentials()
	if err != nil {
		return nil, err
	}

	apiURL := firstNonEmpty(o.APIURL, os.Getenv(EnvAPIURL), file.profileAPIURL(profile))
	token := firstNonEmpty(o.Token, os.Getenv(EnvToken), creds.token(profile))

	return &Config{
		Profile: profile,
		APIURL:  normalizeURL(apiURL),
		Token:   token,
	}, nil
}

// RequireAPIURL returns the API URL or an actionable error if none is configured.
func (c *Config) RequireAPIURL() (string, error) {
	if c.APIURL == "" {
		return "", fmt.Errorf("no API URL configured: set %s, pass --api-url, or run `wagtail-cli api auth login`", EnvAPIURL)
	}
	return c.APIURL, nil
}

// RequireToken returns the token or an actionable error if none is present.
func (c *Config) RequireToken() (string, error) {
	if c.Token == "" {
		return "", fmt.Errorf("not authenticated for profile %q: run `wagtail-cli api auth login`", c.Profile)
	}
	return c.Token, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// normalizeURL trims trailing slashes so callers can join paths predictably.
func normalizeURL(u string) string {
	return strings.TrimRight(strings.TrimSpace(u), "/")
}
