package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// CursorParams is embedded by every ListXParams struct that supports the
// API's cursor pagination convention: Limit (default 25, max 100) and
// StartingAfter (the NextCursor of a previous page). A handful of
// endpoints that the spec does not paginate (Connections.List,
// Webhooks.List, Fonts.List, Account.GetUsage) return a plain slice
// instead and have no ListXParams at all.
type CursorParams struct {
	Limit         *int
	StartingAfter *string
}

// Page is one page of a list endpoint's results, plus everything needed to
// fetch the next one:
//
//	page, err := client.Templates.List(ctx, scaluto.ListTemplatesParams{})
//	for _, t := range page.Data { ... }
//	for page.HasMore {
//		page, err = page.NextPage(ctx)
//		for _, t := range page.Data { ... }
//	}
//
// This SDK targets Go 1.21+ for broad toolchain compatibility, so it does
// not offer a range-over-func (iter.Seq) auto-paginating iterator, which
// needs Go 1.23 — this manual, page-at-a-time API covers the same need.
// See CollectAll for walking every page in a simple loop.
type Page[T any] struct {
	Data       []T
	HasMore    bool
	NextCursor *string

	fetch func(ctx context.Context, cursor *string) (*Page[T], error)
}

// NextPage fetches the next page, or returns (nil, nil) once HasMore is false.
func (p *Page[T]) NextPage(ctx context.Context) (*Page[T], error) {
	if !p.HasMore || p.NextCursor == nil {
		return nil, nil
	}
	return p.fetch(ctx, p.NextCursor)
}

// CollectAll walks every remaining page starting from first and returns
// every item as one slice. Be sure the collection is actually bounded
// before calling this on a large or unbounded list.
func CollectAll[T any](ctx context.Context, first *Page[T]) ([]T, error) {
	var all []T
	page := first
	for page != nil {
		all = append(all, page.Data...)
		next, err := page.NextPage(ctx)
		if err != nil {
			return all, err
		}
		page = next
	}
	return all, nil
}

func cloneQueryValues(v url.Values) url.Values {
	clone := make(url.Values, len(v))
	for k, vals := range v {
		c := make([]string, len(vals))
		copy(c, vals)
		clone[k] = c
	}
	return clone
}

// paginate is the one-liner every resource's List method delegates to:
// issues the first page's GET, then returns a *Page[T] that can fetch
// subsequent pages by re-running the same query with starting_after set to
// the previous page's NextCursor.
func paginate[T any](ctx context.Context, c *Client, path string, query url.Values, opts requestOptions) (*Page[T], error) {
	var fetch func(ctx context.Context, cursor *string) (*Page[T], error)
	fetch = func(ctx context.Context, cursor *string) (*Page[T], error) {
		q := cloneQueryValues(query)
		if cursor != nil {
			q.Set("starting_after", *cursor)
		}
		resp, _, err := request[ListResponse[T]](ctx, c, requestSpec{
			Method:  http.MethodGet,
			Path:    path,
			Query:   q,
			Options: opts,
		})
		if err != nil {
			return nil, err
		}
		return &Page[T]{Data: resp.Data, HasMore: resp.HasMore, NextCursor: resp.NextCursor, fetch: fetch}, nil
	}
	return fetch(ctx, nil)
}
