package client

import (
	"context"
	"encoding/json"
	"net/http"
)

// PageType describes one entry from GET /schema/ (see testdata/fixtures/schema_list.json).
type PageType struct {
	Type                string   `json:"type"`
	VerboseName         string   `json:"verbose_name"`
	AllowedParentTypes  []string `json:"allowed_parent_types"`
	AllowedSubpageTypes []string `json:"allowed_subpage_types"`
	FieldsSummary       []string `json:"fields_summary"`
}

// ListPageTypes returns the page types known to the API.
func (c *Client) ListPageTypes(ctx context.Context) ([]PageType, error) {
	body, err := c.do(func() (*http.Response, error) {
		return c.gen.WagtailWriteApiEndpointsSchemaDiscoveryListPageTypes(ctx)
	})
	if err != nil {
		return nil, err
	}
	var out struct {
		PageTypes []PageType `json:"page_types"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out.PageTypes, nil
}

// GetPageTypeSchema returns the raw schema document for a single page type. We return
// raw JSON rather than a struct: the response is rich and still evolving (full JSON
// Schema under create_schema/patch_schema/read_schema plus streamfield_blocks), and the
// write path will parse it tolerantly later. Read commands just render it.
func (c *Client) GetPageTypeSchema(ctx context.Context, typeStr string) (json.RawMessage, error) {
	body, err := c.do(func() (*http.Response, error) {
		return c.gen.WagtailWriteApiEndpointsSchemaDiscoveryGetPageTypeSchema(ctx, typeStr)
	})
	if err != nil {
		return nil, err
	}
	return json.RawMessage(body), nil
}
