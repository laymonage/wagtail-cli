package cmd

import "github.com/spf13/cobra"

// apiCmd groups all API v3 client commands under `wagtail-cli api ...`. Keeping the
// `api` namespace leaves room for non-API commands later and mirrors the seam a future
// Wagtail-core delegation shim would dispatch on (`wagtail api ...` -> this binary).
var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Interact with the Wagtail API v3",
}

func init() {
	rootCmd.AddCommand(apiCmd)
}
