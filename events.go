package scaluto

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// Events is the /v1/events resource: raw events (not webhook deliveries),
// kept for 90 days.
type Events struct {
	client *Client
}

// ListEventsParams are the query parameters for Events.List.
type ListEventsParams struct {
	CursorParams
	// Type filters to one or more event types, e.g. "render.completed".
	Type          []string
	CreatedAfter  *time.Time
	CreatedBefore *time.Time
}

func (p ListEventsParams) toQuery() url.Values {
	q := url.Values{}
	setQueryInt(q, "limit", p.Limit)
	setQueryString(q, "starting_after", derefString(p.StartingAfter))
	setQueryStrings(q, "type", p.Type)
	setQueryTime(q, "created_after", p.CreatedAfter)
	setQueryTime(q, "created_before", p.CreatedBefore)
	return q
}

// Get retrieves an event. Kept for 90 days.
func (e *Events) Get(ctx context.Context, id string, opts ...RequestOption) (*Event, error) {
	event, _, err := request[Event](ctx, e.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/events/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// List lists events. Needs account:read.
func (e *Events) List(ctx context.Context, params ListEventsParams, opts ...RequestOption) (*Page[Event], error) {
	return paginate[Event](ctx, e.client, "/events", params.toQuery(), applyRequestOptions(opts))
}
