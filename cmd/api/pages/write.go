package pages

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/wagtail/wagtail-cli/internal/cmdutil"
	"github.com/wagtail/wagtail-cli/internal/schema"
)

func newCmdCreate(f *cmdutil.Factory) *cobra.Command {
	var (
		parent, title string
		fields        []string
		publish       bool
	)
	cmd := &cobra.Command{
		Use:   "create <type>",
		Short: "Create a page of the given type under a parent",
		Long: "Create a page, e.g.:\n" +
			"  wagtail-cli api pages create blog.BlogPage --parent /blog/ --title \"Hello\" --field introduction:\"Hi there\"\n\n" +
			"Field values are coerced to the type's primitive types (string/int/number/bool) using\n" +
			"the page-type schema. Composite fields (StreamField, relations) aren't authorable from\n" +
			"the CLI yet. Use --publish to publish immediately instead of creating a draft.",
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			pageType := args[0]
			if parent == "" {
				return fmt.Errorf("--parent is required")
			}

			c, _, err := f.Client()
			if err != nil {
				return err
			}
			ctx := context.Background()

			rawSchema, err := c.GetPageTypeSchema(ctx, pageType)
			if err != nil {
				return err
			}
			ts, err := schema.Parse(rawSchema, schema.Create)
			if err != nil {
				return err
			}

			built, err := ts.Build(schema.BuildInput{Title: title, Fields: fields}, schema.Create)
			if err != nil {
				return err
			}
			printWarnings(built.Warnings)

			// The CLI sets the implicit envelope fields. parent accepts an id or path.
			built.Body["type"] = pageType
			built.Body["parent"] = parentValue(parent)

			created, err := c.CreatePage(ctx, built.Body)
			if err != nil {
				return err
			}

			if publish {
				id, ok := pageID(created)
				if !ok {
					return fmt.Errorf("page created but its id could not be determined from the response; publish manually")
				}
				if created, err = c.PublishPage(ctx, id); err != nil {
					return fmt.Errorf("page created (id %d) but publish failed: %w", id, err)
				}
			}
			return f.Writer().JSON(created)
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&parent, "parent", "", "parent page (id or path), required")
	fl.StringVar(&title, "title", "", "page title, required")
	fl.StringArrayVar(&fields, "field", nil, "field value as key:value (repeatable)")
	fl.BoolVar(&publish, "publish", false, "publish the page immediately instead of saving a draft")
	return cmd
}

func newCmdUpdate(f *cmdutil.Factory) *cobra.Command {
	var (
		title   string
		fields  []string
		publish bool
	)
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update fields on an existing page (PATCH)",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			id, err := parsePageID(args[0])
			if err != nil {
				return err
			}
			c, _, err := f.Client()
			if err != nil {
				return err
			}
			ctx := context.Background()

			// Discover the page's type so we can coerce field values for the patch.
			current, err := c.GetPage(ctx, id)
			if err != nil {
				return err
			}
			pt := pageType(current)

			ts := emptySchema(pt)
			if pt != "" {
				if rawSchema, serr := c.GetPageTypeSchema(ctx, pt); serr == nil {
					if parsed, perr := schema.Parse(rawSchema, schema.Patch); perr == nil {
						ts = parsed
					}
				}
			}

			built, err := ts.Build(schema.BuildInput{Title: title, Fields: fields}, schema.Patch)
			if err != nil {
				return err
			}
			printWarnings(built.Warnings)
			if len(built.Body) == 0 {
				return fmt.Errorf("nothing to update: pass --title and/or --field")
			}

			updated, err := c.PatchPage(ctx, id, built.Body)
			if err != nil {
				return err
			}
			if publish {
				if updated, err = c.PublishPage(ctx, id); err != nil {
					return fmt.Errorf("page updated but publish failed: %w", err)
				}
			}
			return f.Writer().JSON(updated)
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&title, "title", "", "new page title")
	fl.StringArrayVar(&fields, "field", nil, "field value as key:value (repeatable)")
	fl.BoolVar(&publish, "publish", false, "publish the page after updating")
	return cmd
}

func newCmdDelete(f *cmdutil.Factory) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a page",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			id, err := parsePageID(args[0])
			if err != nil {
				return err
			}
			if !yes {
				confirmed, err := confirm(fmt.Sprintf("Delete page %d? This cannot be undone.", id))
				if err != nil {
					return err
				}
				if !confirmed {
					f.Writer().Println("Aborted.")
					return nil
				}
			}
			c, _, err := f.Client()
			if err != nil {
				return err
			}
			if err := c.DeletePage(context.Background(), id); err != nil {
				return err
			}
			f.Writer().Println(fmt.Sprintf("Deleted page %d", id))
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "skip the confirmation prompt")
	return cmd
}

func newCmdPublish(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "publish <id>",
		Short: "Publish a page",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			id, err := parsePageID(args[0])
			if err != nil {
				return err
			}
			c, _, err := f.Client()
			if err != nil {
				return err
			}
			res, err := c.PublishPage(context.Background(), id)
			if err != nil {
				return err
			}
			return f.Writer().JSON(res)
		},
	}
}

func newCmdUnpublish(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "unpublish <id>",
		Short: "Unpublish a page",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			id, err := parsePageID(args[0])
			if err != nil {
				return err
			}
			c, _, err := f.Client()
			if err != nil {
				return err
			}
			res, err := c.UnpublishPage(context.Background(), id)
			if err != nil {
				return err
			}
			return f.Writer().JSON(res)
		},
	}
}

// parentValue returns an int when the parent looks like a numeric id, otherwise the
// string (a path like "/blog/"). The API accepts either form.
func parentValue(s string) any {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return s
}

// pageID extracts the integer "id" from a raw page response.
func pageID(raw json.RawMessage) (int, bool) {
	var obj struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil || obj.ID == 0 {
		return 0, false
	}
	return obj.ID, true
}

// pageType extracts meta.type from a raw page response (empty if absent).
func pageType(raw json.RawMessage) string {
	var obj struct {
		Meta struct {
			Type string `json:"type"`
		} `json:"meta"`
	}
	_ = json.Unmarshal(raw, &obj)
	return obj.Meta.Type
}

// emptySchema returns a permissive schema (no fields known) for a type, so updates can
// proceed in pass-through mode when the type or its schema is unavailable.
func emptySchema(typeStr string) *schema.TypeSchema {
	return &schema.TypeSchema{Type: typeStr, Fields: map[string]schema.Field{}}
}

// printWarnings writes schema warnings to stderr so they never pollute JSON stdout.
func printWarnings(warnings []string) {
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
}
