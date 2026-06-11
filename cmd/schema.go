package cmd

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/wagtail/wagtail-cli/internal/output"
)

var schemaCmd = &cobra.Command{
	Use:   "schema [type]",
	Short: "List page types, or show the field schema for one type",
	Long: "With no argument, lists available page types.\n" +
		"With a type (e.g. blog.BlogPage), shows that type's full field schema.",
	Args: cobra.MaximumNArgs(1),
	RunE: runSchema,
}

func init() {
	apiCmd.AddCommand(schemaCmd)
}

func runSchema(_ *cobra.Command, args []string) error {
	c, _, err := newClient()
	if err != nil {
		return err
	}
	ctx := context.Background()
	w := newWriter()

	if len(args) == 1 {
		raw, err := c.GetPageTypeSchema(ctx, args[0])
		if err != nil {
			return err
		}
		// The per-type schema is rich/nested; always render as JSON.
		return w.JSON(raw)
	}

	types, err := c.ListPageTypes(ctx)
	if err != nil {
		return err
	}
	if w.IsJSON() {
		return w.JSON(types)
	}
	t := output.Table{Columns: []string{"TYPE", "NAME"}}
	for _, pt := range types {
		t.Rows = append(t.Rows, []string{pt.Type, pt.VerboseName})
	}
	return w.Table(t)
}
