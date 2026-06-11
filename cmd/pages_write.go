package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/wagtail/wagtail-cli/internal/schema"
)

var (
	createParent  string
	createTitle   string
	createFields  []string
	createPublish bool

	updateTitle   string
	updateFields  []string
	updatePublish bool

	deleteYes bool
)

var pagesCreateCmd = &cobra.Command{
	Use:   "create <type>",
	Short: "Create a page of the given type under a parent",
	Long: "Create a page, e.g.:\n" +
		"  wagtail-cli api pages create blog.BlogPage --parent /blog/ --title \"Hello\" --field introduction:\"Hi there\"\n\n" +
		"Field values are coerced to the type's primitive types (string/int/number/bool) using\n" +
		"the page-type schema. Composite fields (StreamField, relations) aren't authorable from\n" +
		"the CLI yet. Use --publish to publish immediately instead of creating a draft.",
	Args: cobra.ExactArgs(1),
	RunE: runPagesCreate,
}

var pagesUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update fields on an existing page (PATCH)",
	Args:  cobra.ExactArgs(1),
	RunE:  runPagesUpdate,
}

var pagesDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a page",
	Args:  cobra.ExactArgs(1),
	RunE:  runPagesDelete,
}

var pagesPublishCmd = &cobra.Command{
	Use:   "publish <id>",
	Short: "Publish a page",
	Args:  cobra.ExactArgs(1),
	RunE:  runPagesPublish,
}

var pagesUnpublishCmd = &cobra.Command{
	Use:   "unpublish <id>",
	Short: "Unpublish a page",
	Args:  cobra.ExactArgs(1),
	RunE:  runPagesUnpublish,
}

func init() {
	cf := pagesCreateCmd.Flags()
	cf.StringVar(&createParent, "parent", "", "parent page (id or path), required")
	cf.StringVar(&createTitle, "title", "", "page title, required")
	cf.StringArrayVar(&createFields, "field", nil, "field value as key:value (repeatable)")
	cf.BoolVar(&createPublish, "publish", false, "publish the page immediately instead of saving a draft")

	uf := pagesUpdateCmd.Flags()
	uf.StringVar(&updateTitle, "title", "", "new page title")
	uf.StringArrayVar(&updateFields, "field", nil, "field value as key:value (repeatable)")
	uf.BoolVar(&updatePublish, "publish", false, "publish the page after updating")

	pagesDeleteCmd.Flags().BoolVar(&deleteYes, "yes", false, "skip the confirmation prompt")

	pagesCmd.AddCommand(pagesCreateCmd, pagesUpdateCmd, pagesDeleteCmd, pagesPublishCmd, pagesUnpublishCmd)
}

func runPagesCreate(cmd *cobra.Command, args []string) error {
	pageType := args[0]
	if createParent == "" {
		return fmt.Errorf("--parent is required")
	}

	c, _, err := newClient()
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

	built, err := ts.Build(schema.BuildInput{Title: createTitle, Fields: createFields}, schema.Create)
	if err != nil {
		return err
	}
	printWarnings(built.Warnings)

	// The CLI sets the implicit envelope fields. parent accepts an id or a path string.
	built.Body["type"] = pageType
	built.Body["parent"] = parentValue(createParent)

	created, err := c.CreatePage(ctx, built.Body)
	if err != nil {
		return err
	}

	if createPublish {
		id, ok := pageID(created)
		if !ok {
			return fmt.Errorf("page created but its id could not be determined from the response; publish manually")
		}
		if created, err = c.PublishPage(ctx, id); err != nil {
			return fmt.Errorf("page created (id %d) but publish failed: %w", id, err)
		}
	}
	return newWriter().JSON(created)
}

func runPagesUpdate(cmd *cobra.Command, args []string) error {
	id, err := parsePageID(args[0])
	if err != nil {
		return err
	}
	c, _, err := newClient()
	if err != nil {
		return err
	}
	ctx := context.Background()

	// Discover the page's type so we can coerce field values for the patch.
	current, err := c.GetPage(ctx, id)
	if err != nil {
		return err
	}
	pageType := pageType(current)

	ts := emptySchema(pageType)
	if pageType != "" {
		if rawSchema, serr := c.GetPageTypeSchema(ctx, pageType); serr == nil {
			if parsed, perr := schema.Parse(rawSchema, schema.Patch); perr == nil {
				ts = parsed
			}
		}
	}

	built, err := ts.Build(schema.BuildInput{Title: updateTitle, Fields: updateFields}, schema.Patch)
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
	if updatePublish {
		if updated, err = c.PublishPage(ctx, id); err != nil {
			return fmt.Errorf("page updated but publish failed: %w", err)
		}
	}
	return newWriter().JSON(updated)
}

func runPagesDelete(cmd *cobra.Command, args []string) error {
	id, err := parsePageID(args[0])
	if err != nil {
		return err
	}
	if !deleteYes {
		confirmed, err := confirm(fmt.Sprintf("Delete page %d? This cannot be undone.", id))
		if err != nil {
			return err
		}
		if !confirmed {
			newWriter().Println("Aborted.")
			return nil
		}
	}
	c, _, err := newClient()
	if err != nil {
		return err
	}
	if err := c.DeletePage(context.Background(), id); err != nil {
		return err
	}
	newWriter().Println(fmt.Sprintf("Deleted page %d", id))
	return nil
}

func runPagesPublish(cmd *cobra.Command, args []string) error {
	id, err := parsePageID(args[0])
	if err != nil {
		return err
	}
	c, _, err := newClient()
	if err != nil {
		return err
	}
	res, err := c.PublishPage(context.Background(), id)
	if err != nil {
		return err
	}
	return newWriter().JSON(res)
}

func runPagesUnpublish(cmd *cobra.Command, args []string) error {
	id, err := parsePageID(args[0])
	if err != nil {
		return err
	}
	c, _, err := newClient()
	if err != nil {
		return err
	}
	res, err := c.UnpublishPage(context.Background(), id)
	if err != nil {
		return err
	}
	return newWriter().JSON(res)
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

func parsePageID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid page id %q: must be an integer", s)
	}
	return id, nil
}

// printWarnings writes schema warnings to stderr so they never pollute JSON stdout.
func printWarnings(warnings []string) {
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
}

// confirm prompts the user for a yes/no answer on stderr/stdin.
func confirm(prompt string) (bool, error) {
	ans, err := promptLine(prompt + " [y/N]: ")
	if err != nil {
		return false, err
	}
	return ans == "y" || ans == "Y" || ans == "yes", nil
}
