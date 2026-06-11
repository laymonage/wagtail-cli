package config

import (
	"os"
	"path/filepath"
)

// configDir returns the directory holding the CLI's config and credentials,
// following the XDG Base Directory spec on Unix: $XDG_CONFIG_HOME/wagtail, falling
// back to ~/.config/wagtail. We deliberately use ~/.config/wagtail on macOS too
// (rather than ~/Library/Application Support) because CLI users expect it there.
func configDir() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "wagtail"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "wagtail"), nil
}

// ConfigPath is the path to the non-secret config file (api_url, default profile).
func ConfigPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

// CredentialsPath is the path to the 0600 credentials file (bearer tokens).
func CredentialsPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "credentials.toml"), nil
}
