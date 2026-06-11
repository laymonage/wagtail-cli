// Package cmdutil holds the shared dependencies and helpers passed to every command,
// so command packages depend on this rather than on each other or on package globals.
//
// The Factory is constructed once in main, populated from the root command's persistent
// flags, and threaded down to each command group (NewCmdX(f *cmdutil.Factory)). This
// mirrors the GitHub CLI's factory pattern, scaled to this project's size.
package cmdutil

import (
	"github.com/wagtail/wagtail-cli/internal/client"
	"github.com/wagtail/wagtail-cli/internal/config"
	"github.com/wagtail/wagtail-cli/internal/output"
)

// Factory carries the global options (set from the root command's persistent flags) and
// builds the per-invocation dependencies commands need: resolved config, an
// authenticated API client, and an output writer.
type Factory struct {
	// Global flag values, bound by the root command.
	APIURL  string
	Profile string
	JSON    bool
	Human   bool
	Verbose bool
}

// New returns an empty Factory. The root command fills in the flag fields.
func New() *Factory { return &Factory{} }

// OutputMode resolves the --json/--human flags into an output.Mode.
func (f *Factory) OutputMode() output.Mode {
	switch {
	case f.JSON:
		return output.ModeJSON
	case f.Human:
		return output.ModeHuman
	default:
		return output.ModeAuto
	}
}

// Writer builds an output writer honoring the output-mode flags.
func (f *Factory) Writer() *output.Writer { return output.New(f.OutputMode()) }

// Config resolves the effective configuration from flags + env + files.
func (f *Factory) Config() (*config.Config, error) {
	return config.Resolve(config.Overrides{
		APIURL:  f.APIURL,
		Profile: f.Profile,
	})
}

// Client builds an authenticated API client, requiring both an API URL and a token.
// It returns the resolved config too, since commands often need the active profile.
func (f *Factory) Client() (*client.Client, *config.Config, error) {
	cfg, err := f.Config()
	if err != nil {
		return nil, nil, err
	}
	apiURL, err := cfg.RequireAPIURL()
	if err != nil {
		return nil, nil, err
	}
	token, err := cfg.RequireToken()
	if err != nil {
		return nil, nil, err
	}
	c, err := client.New(apiURL, token, client.WithVerbose(f.Verbose))
	if err != nil {
		return nil, nil, err
	}
	return c, cfg, nil
}
