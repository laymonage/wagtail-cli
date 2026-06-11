// Package api builds the `api` command group, which holds all Wagtail API v3 client
// commands. The `api` namespace is the seam between Wagtail core's own `wagtail`
// command and this CLI; a future delegation shim would dispatch `wagtail api ...` here.
package api

import (
	"github.com/spf13/cobra"

	"github.com/wagtail/wagtail-cli/cmd/api/auth"
	"github.com/wagtail/wagtail-cli/cmd/api/pages"
	"github.com/wagtail/wagtail-cli/cmd/api/schema"
	"github.com/wagtail/wagtail-cli/internal/cmdutil"
)

// NewCmdAPI builds the `api` parent command and wires in its subgroups.
func NewCmdAPI(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "api",
		Short: "Interact with the Wagtail API v3",
	}
	cmd.AddCommand(
		auth.NewCmdAuth(f),
		schema.NewCmdSchema(f),
		pages.NewCmdPages(f),
	)
	return cmd
}
