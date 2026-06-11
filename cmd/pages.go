package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/wagtail/wagtail-cli/internal/client"
	"github.com/wagtail/wagtail-cli/internal/output"
)

var (
	listType   string
	listParent string
	listStatus string
	listSearch string
	listOrder  string
	listSlug   string
	listPath   string
	listLimit  int
	listOffset int
)

var pagesCmd = &cobra.Command{
	Use:   "pages",
	Short: "List, inspect, and (later) manage pages",
}

var pagesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List pages",
	Args:  cobra.NoArgs,
	RunE:  runPagesList,
}

var pagesGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a single page by id",
	Args:  cobra.ExactArgs(1),
	RunE:  runPagesGet,
}

func init() {
	f := pagesListCmd.Flags()
	f.StringVar(&listType, "type", "", "filter by page type (e.g. blog.BlogPage)")
	f.StringVar(&listParent, "parent", "", "filter by parent (id or path)")
	f.StringVar(&listStatus, "status", "", "filter by status (draft|live|live+draft)")
	f.StringVar(&listSearch, "search", "", "full-text search query")
	f.StringVar(&listOrder, "order", "", "ordering field")
	f.StringVar(&listSlug, "slug", "", "filter by slug")
	f.StringVar(&listPath, "path", "", "filter by path")
	f.IntVar(&listLimit, "limit", 0, "maximum number of results")
	f.IntVar(&listOffset, "offset", 0, "result offset for pagination")

	pagesCmd.AddCommand(pagesListCmd, pagesGetCmd)
	apiCmd.AddCommand(pagesCmd)
}

func runPagesList(cmd *cobra.Command, _ []string) error {
	c, _, err := newClient()
	if err != nil {
		return err
	}
	params := client.PageListParams{
		Type:   listType,
		Parent: listParent,
		Status: listStatus,
		Search: listSearch,
		Order:  listOrder,
		Slug:   listSlug,
		Path:   listPath,
	}
	if cmd.Flags().Changed("limit") {
		params.Limit = &listLimit
	}
	if cmd.Flags().Changed("offset") {
		params.Offset = &listOffset
	}

	raw, err := c.ListPages(context.Background(), params)
	if err != nil {
		return err
	}
	w := newWriter()
	if w.IsJSON() {
		return w.JSON(raw)
	}
	return renderPageList(w, raw)
}

func runPagesGet(_ *cobra.Command, args []string) error {
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid page id %q: must be an integer", args[0])
	}
	c, _, err := newClient()
	if err != nil {
		return err
	}
	raw, err := c.GetPage(context.Background(), id)
	if err != nil {
		return err
	}
	// A single page is a flat, type-specific object; render as JSON for completeness.
	return newWriter().JSON(raw)
}

// pageListEnvelope is the projection we render as a table. Unknown fields are ignored;
// full data is available via JSON output.
type pageListEnvelope struct {
	Items []struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
		Slug  string `json:"slug"`
		Meta  struct {
			Type string `json:"type"`
			Live bool   `json:"live"`
		} `json:"meta"`
	} `json:"items"`
	Meta struct {
		TotalCount int `json:"total_count"`
	} `json:"meta"`
}

func renderPageList(w *output.Writer, raw json.RawMessage) error {
	var env pageListEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		// If the shape isn't what we expect, fall back to raw JSON rather than fail.
		return w.JSON(raw)
	}
	t := output.Table{Columns: []string{"ID", "TYPE", "TITLE", "STATUS", "SLUG"}}
	for _, it := range env.Items {
		t.Rows = append(t.Rows, []string{
			strconv.Itoa(it.ID),
			it.Meta.Type,
			it.Title,
			liveStatus(it.Meta.Live),
			it.Slug,
		})
	}
	if err := w.Table(t); err != nil {
		return err
	}
	w.Println(fmt.Sprintf("\n%d of %d pages", len(env.Items), env.Meta.TotalCount))
	return nil
}

func liveStatus(live bool) string {
	if live {
		return "live"
	}
	return "draft"
}
