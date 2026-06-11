// Package cmd defines the wagtail-cli command tree. Commands here are intentionally
// thin: they parse flags, call into internal/client, and render via internal/output.
// All network and business logic lives under internal/.
package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/wagtail/wagtail-cli/internal/client"
	"github.com/wagtail/wagtail-cli/internal/config"
	"github.com/wagtail/wagtail-cli/internal/output"
	"github.com/wagtail/wagtail-cli/internal/version"
)

// Exit codes, mirroring wagapi's convention so agents can branch on failure class.
const (
	exitOK         = 0
	exitUsage      = 2 // bad flags/args (cobra default)
	exitAuth       = 3 // not authenticated / 401
	exitNotFound   = 4 // 404
	exitValidation = 5 // 422 validation error
	exitAPI        = 6 // other API error
	exitRuntime    = 7 // local/runtime error (config, network, decode)
)

// Persistent flag values, bound on the root command.
var (
	flagAPIURL  string
	flagProfile string
	flagJSON    bool
	flagHuman   bool
	flagVerbose bool
)

var rootCmd = &cobra.Command{
	Use:           "wagtail-cli",
	Short:         "Command-line client for the Wagtail CMS API v3",
	Version:       version.Version,
	SilenceUsage:  true, // we print usage ourselves only on usage errors
	SilenceErrors: true, // Execute() handles error rendering + exit codes
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&flagAPIURL, "api-url", "", "API base URL (overrides env/config), e.g. http://localhost:8000/api/v3")
	pf.StringVar(&flagProfile, "profile", "", "configuration profile to use (default \"default\")")
	pf.BoolVar(&flagJSON, "json", false, "force JSON output")
	pf.BoolVar(&flagHuman, "human", false, "force human-readable output")
	pf.BoolVarP(&flagVerbose, "verbose", "v", false, "log HTTP requests/responses to stderr (token redacted)")
	rootCmd.MarkFlagsMutuallyExclusive("json", "human")
}

// Execute runs the root command and translates errors into exit codes.
func Execute() {
	err := rootCmd.Execute()
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(exitCodeFor(err))
}

// exitCodeFor maps an error to a process exit code by inspecting *client.APIError.
func exitCodeFor(err error) int {
	if apiErr, ok := errors.AsType[*client.APIError](err); ok {
		switch apiErr.StatusCode {
		case 401:
			return exitAuth
		case 404:
			return exitNotFound
		case 422:
			return exitValidation
		default:
			return exitAPI
		}
	}
	return exitRuntime
}

// outputMode resolves the --json/--human flags into an output.Mode.
func outputMode() output.Mode {
	switch {
	case flagJSON:
		return output.ModeJSON
	case flagHuman:
		return output.ModeHuman
	default:
		return output.ModeAuto
	}
}

// newWriter builds an output writer honoring the output-mode flags.
func newWriter() *output.Writer { return output.New(outputMode()) }

// resolveConfig builds the effective config from flags + env + files.
func resolveConfig() (*config.Config, error) {
	return config.Resolve(config.Overrides{
		APIURL:  flagAPIURL,
		Profile: flagProfile,
	})
}

// newClient builds an authenticated API client, requiring both an API URL and token.
func newClient() (*client.Client, *config.Config, error) {
	cfg, err := resolveConfig()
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
	c, err := client.New(apiURL, token, client.WithVerbose(flagVerbose))
	if err != nil {
		return nil, nil, err
	}
	return c, cfg, nil
}
