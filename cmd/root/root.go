// Package root builds the top-level wagtail-cli command and wires in the command tree.
package root

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/wagtail/wagtail-cli/cmd/api"
	"github.com/wagtail/wagtail-cli/internal/cmdutil"
	"github.com/wagtail/wagtail-cli/internal/version"
)

// NewCmdRoot builds the root command. Persistent flags are bound directly onto the
// Factory's fields, so every command reads global options through f.
func NewCmdRoot(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "wagtail-cli",
		Short:         "Command-line client for the Wagtail CMS API v3",
		Version:       version.Version,
		SilenceUsage:  true, // usage is printed only on usage errors
		SilenceErrors: true, // Execute() renders errors + sets exit codes
	}

	pf := cmd.PersistentFlags()
	pf.StringVar(&f.APIURL, "api-url", "", "API base URL (overrides env/config), e.g. http://localhost:8000/api/v3")
	pf.StringVar(&f.Profile, "profile", "", "configuration profile to use (default \"default\")")
	pf.BoolVar(&f.JSON, "json", false, "force JSON output")
	pf.BoolVar(&f.Human, "human", false, "force human-readable output")
	pf.BoolVarP(&f.Verbose, "verbose", "v", false, "log HTTP requests/responses to stderr (token redacted)")
	cmd.MarkFlagsMutuallyExclusive("json", "human")

	cmd.AddCommand(api.NewCmdAPI(f))

	return cmd
}

// Execute builds the Factory and root command, runs it, and translates errors into
// exit codes.
func Execute() {
	f := cmdutil.New()
	if err := NewCmdRoot(f).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(cmdutil.ExitCodeFor(err))
	}
}
