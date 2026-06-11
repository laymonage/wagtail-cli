package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// File is the on-disk, non-secret config. Profiles map a profile name to its
// settings; DefaultProfileName selects which one is used when none is requested.
type File struct {
	DefaultProfileName string                   `toml:"default_profile,omitempty"`
	Profiles           map[string]ProfileConfig `toml:"profiles"`
}

// ProfileConfig holds the non-secret settings for one profile.
type ProfileConfig struct {
	APIURL string `toml:"api_url,omitempty"`
}

func (f *File) profileAPIURL(profile string) string {
	if f == nil {
		return ""
	}
	return f.Profiles[profile].APIURL
}

// Credentials is the on-disk secret store (mode 0600), keyed by profile.
type Credentials struct {
	Profiles map[string]Credential `toml:"profiles"`
}

// Credential holds the bearer token and the username it was issued to.
type Credential struct {
	Token    string `toml:"token"`
	Username string `toml:"username,omitempty"`
}

func (c *Credentials) token(profile string) string {
	if c == nil {
		return ""
	}
	return c.Profiles[profile].Token
}

// Load reads config.toml. A missing file is not an error — it returns an empty File.
func Load() (*File, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	f := &File{Profiles: map[string]ProfileConfig{}}
	if _, err := toml.DecodeFile(path, f); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return f, nil
		}
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if f.Profiles == nil {
		f.Profiles = map[string]ProfileConfig{}
	}
	return f, nil
}

// LoadCredentials reads credentials.toml. A missing file returns empty Credentials.
// If the file exists with permissions looser than 0600, it warns on stderr but still
// reads it (the file is the bearer of the account; we don't want to hard-fail a
// scripted flow, but we do want the user to know).
func LoadCredentials() (*Credentials, error) {
	path, err := CredentialsPath()
	if err != nil {
		return nil, err
	}
	if info, statErr := os.Stat(path); statErr == nil {
		if perm := info.Mode().Perm(); perm&0o077 != 0 {
			fmt.Fprintf(os.Stderr, "warning: %s is group/world-accessible (%#o); tighten with `chmod 600 %s`\n", path, perm, path)
		}
	}
	c := &Credentials{Profiles: map[string]Credential{}}
	if _, err := toml.DecodeFile(path, c); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return c, nil
		}
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if c.Profiles == nil {
		c.Profiles = map[string]Credential{}
	}
	return c, nil
}

// SaveProfileAPIURL persists the API URL for a profile to config.toml, creating the
// file and config directory if needed.
func SaveProfileAPIURL(profile, apiURL string) error {
	f, err := Load()
	if err != nil {
		return err
	}
	pc := f.Profiles[profile]
	pc.APIURL = normalizeURL(apiURL)
	f.Profiles[profile] = pc
	if f.DefaultProfileName == "" {
		f.DefaultProfileName = profile
	}
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	return writeTOML(path, 0o644, f)
}

// SaveCredential persists a bearer token for a profile to credentials.toml (0600).
func SaveCredential(profile string, cred Credential) error {
	c, err := LoadCredentials()
	if err != nil {
		return err
	}
	c.Profiles[profile] = cred
	path, err := CredentialsPath()
	if err != nil {
		return err
	}
	return writeTOML(path, 0o600, c)
}

// DeleteCredential removes a profile's stored token. Removing a profile that isn't
// present is a no-op.
func DeleteCredential(profile string) error {
	c, err := LoadCredentials()
	if err != nil {
		return err
	}
	if _, ok := c.Profiles[profile]; !ok {
		return nil
	}
	delete(c.Profiles, profile)
	path, err := CredentialsPath()
	if err != nil {
		return err
	}
	return writeTOML(path, 0o600, c)
}

// writeTOML encodes v to path with the given file mode, creating the parent
// directory (0700) if necessary. It writes the file with the requested mode even
// if it already existed with looser permissions.
func writeTOML(path string, mode fs.FileMode, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	// Ensure mode is applied even when the file pre-existed.
	if err := f.Chmod(mode); err != nil {
		_ = f.Close()
		return err
	}
	if err := toml.NewEncoder(f).Encode(v); err != nil {
		_ = f.Close()
		return err
	}
	// Check Close: for a file we wrote, it can report a deferred flush error.
	return f.Close()
}
