// Package pages builds the `api pages` command group: list/get (read) and
// create/update/delete/publish/unpublish (write, in write.go).
package pages

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/wagtail/wagtail-cli/internal/client"
	"github.com/wagtail/wagtail-cli/internal/cmdutil"
	"github.com/wagtail/wagtail-cli/internal/output"
)

// NewCmdPages builds the `pages` group and wires in its subcommands.
func NewCmdPages(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pages",
		Short: "List, inspect, and manage pages",
	}
	cmd.AddCommand(
		newCmdList(f),
		newCmdGet(f),
		newCmdCreate(f),
		newCmdUpdate(f),
		newCmdDelete(f),
		newCmdPublish(f),
		newCmdUnpublish(f),
	)
	return cmd
}

func newCmdList(f *cmdutil.Factory) *cobra.Command {
	var (
		listType, listParent, listStatus, listSearch string
		listOrder, listSlug, listPath                string
		listLimit, listOffset                        int
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List pages",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, _, err := f.Client()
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
			w := f.Writer()
			if w.IsJSON() {
				return w.JSON(raw)
			}
			return renderPageList(w, raw)
		},
	}
	fl := cmd.Flags()
	fl.StringVar(&listType, "type", "", "filter by page type (e.g. blog.BlogPage)")
	fl.StringVar(&listParent, "parent", "", "filter by parent (id or path)")
	fl.StringVar(&listStatus, "status", "", "filter by status (draft|live|live+draft)")
	fl.StringVar(&listSearch, "search", "", "full-text search query")
	fl.StringVar(&listOrder, "order", "", "ordering field")
	fl.StringVar(&listSlug, "slug", "", "filter by slug")
	fl.StringVar(&listPath, "path", "", "filter by path")
	fl.IntVar(&listLimit, "limit", 0, "maximum number of results")
	fl.IntVar(&listOffset, "offset", 0, "result offset for pagination")
	return cmd
}

func newCmdGet(f *cmdutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a single page by id",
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
			raw, err := c.GetPage(context.Background(), id)
			if err != nil {
				return err
			}
			// A single page is a flat, type-specific object; render as JSON.
			return f.Writer().JSON(raw)
		},
	}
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

func parsePageID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid page id %q: must be an integer", s)
	}
	return id, nil
}

// confirm prompts the user for a yes/no answer on stderr/stdin.
func confirm(prompt string) (bool, error) {
	fmt.Fprint(os.Stderr, prompt+" [y/N]: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return false, err
	}
	ans := strings.TrimSpace(line)
	return ans == "y" || ans == "Y" || ans == "yes", nil
}
