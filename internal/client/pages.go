package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/wagtail/wagtail-cli/internal/api"
)

// PageListParams holds the supported filters for ListPages. Zero values are omitted.
type PageListParams struct {
	Type         string
	Parent       string
	DescendantOf string
	Status       string
	Search       string
	Order        string
	Slug         string
	Path         string
	Limit        *int
	Offset       *int
}

func (p PageListParams) toAPI() *api.WagtailWriteApiEndpointsPagesListPagesParams {
	out := &api.WagtailWriteApiEndpointsPagesListPagesParams{
		Limit:  p.Limit,
		Offset: p.Offset,
	}
	out.Type = strPtr(p.Type)
	out.Parent = strPtr(p.Parent)
	out.DescendantOf = strPtr(p.DescendantOf)
	out.Status = strPtr(p.Status)
	out.Search = strPtr(p.Search)
	out.Order = strPtr(p.Order)
	out.Slug = strPtr(p.Slug)
	out.Path = strPtr(p.Path)
	return out
}

// ListPages returns the raw paginated list response. We pass through raw JSON so the
// renderer can show a projection (id/type/title/live/slug) as a table or the full body
// as JSON without losing untyped fields.
func (c *Client) ListPages(ctx context.Context, params PageListParams) (json.RawMessage, error) {
	body, err := c.do(func() (*http.Response, error) {
		return c.gen.WagtailWriteApiEndpointsPagesListPages(ctx, params.toAPI())
	})
	if err != nil {
		return nil, err
	}
	return json.RawMessage(body), nil
}

// GetPage returns the raw page object for the given id.
func (c *Client) GetPage(ctx context.Context, id int) (json.RawMessage, error) {
	body, err := c.do(func() (*http.Response, error) {
		return c.gen.WagtailWriteApiEndpointsPagesGetPage(ctx, id, nil)
	})
	if err != nil {
		return nil, err
	}
	return json.RawMessage(body), nil
}

// CreatePage posts a new page. The body must include "type" and "parent"; callers
// build the field map via internal/schema. Returns the raw created-page JSON.
func (c *Client) CreatePage(ctx context.Context, body map[string]any) (json.RawMessage, error) {
	raw, err := c.doJSON(ctx, http.MethodPost, "/api/v3/pages/", body)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(raw), nil
}

// PatchPage applies a partial update (PATCH) to a page. Returns the raw updated JSON.
func (c *Client) PatchPage(ctx context.Context, id int, body map[string]any) (json.RawMessage, error) {
	raw, err := c.doJSON(ctx, http.MethodPatch, fmt.Sprintf("/api/v3/pages/%d/", id), body)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(raw), nil
}

// DeletePage deletes a page by id.
func (c *Client) DeletePage(ctx context.Context, id int) error {
	_, err := c.do(func() (*http.Response, error) {
		return c.gen.WagtailWriteApiEndpointsPagesDeletePage(ctx, id)
	})
	return err
}

// PublishPage publishes a page by id, returning the raw response.
func (c *Client) PublishPage(ctx context.Context, id int) (json.RawMessage, error) {
	raw, err := c.do(func() (*http.Response, error) {
		return c.gen.WagtailWriteApiEndpointsPagesPublishPage(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	return json.RawMessage(raw), nil
}

// UnpublishPage unpublishes a page by id, returning the raw response.
func (c *Client) UnpublishPage(ctx context.Context, id int) (json.RawMessage, error) {
	raw, err := c.do(func() (*http.Response, error) {
		return c.gen.WagtailWriteApiEndpointsPagesUnpublishPage(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	return json.RawMessage(raw), nil
}

// strPtr returns a pointer to s, or nil if s is empty (so it's omitted from the query).
func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
