// Package schema builds the `api schema` command: list page types, or show one type's
// field schema.
package schema

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/wagtail/wagtail-cli/internal/cmdutil"
	"github.com/wagtail/wagtail-cli/internal/output"
)

// NewCmdSchema builds the `schema` command.
func NewCmdSchema(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "schema [type]",
		Short: "List page types, or show the field schema for one type",
		Long: "With no argument, lists available page types.\n" +
			"With a type (e.g. blog.BlogPage), shows that type's full field schema.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			c, _, err := f.Client()
			if err != nil {
				return err
			}
			ctx := context.Background()
			w := f.Writer()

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
		},
	}
}
