package scaluto

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// validTemplateID reports whether v is a type accepted as a template_id:
// an int (of any width) or a string. CreateRenderRequest.TemplateID and
// CreateDocumentRequest.TemplateID are typed `any` because the API accepts
// either the template's number or its UUID — this is the runtime check
// Go's type system can't express for us.
func validTemplateID(v any) bool {
	switch v.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, string:
		return true
	default:
		return false
	}
}

func checkTemplateID(v any) error {
	if v == nil {
		return fmt.Errorf("scaluto: template_id is required")
	}
	if !validTemplateID(v) {
		return fmt.Errorf("scaluto: template_id must be an int or string (got %T)", v)
	}
	return nil
}

// Renders is the /v1/renders resource: render a template to an image or PDF.
type Renders struct {
	client *Client
}

// ListRendersParams are the query parameters for Renders.List.
type ListRendersParams struct {
	CursorParams
	// Status filters to "processing", "completed" or "failed".
	Status string
	// TemplateID filters to one template's prefixed id (tpl_...).
	TemplateID   string
	CreatedAfter *time.Time
	ExternalID   string
}

func (p ListRendersParams) toQuery() url.Values {
	q := url.Values{}
	setQueryInt(q, "limit", p.Limit)
	setQueryString(q, "starting_after", derefString(p.StartingAfter))
	setQueryString(q, "status", p.Status)
	setQueryString(q, "template_id", p.TemplateID)
	setQueryTime(q, "created_after", p.CreatedAfter)
	setQueryString(q, "external_id", p.ExternalID)
	return q
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func isRenderTerminal(r Render) bool { return r.Status == "completed" || r.Status == "failed" }

// Create renders a template. Synchronous by default for stills/PDFs (waits
// up to 30s server-side and returns the finished render); a gif, or
// setting Output.Mode "async" / Output.WebhookURL, returns immediately
// with Status "processing" — poll Get or use CreateAndPoll.
//
// Supports WithIdempotencyKey.
func (r *Renders) Create(ctx context.Context, params CreateRenderRequest, opts ...RequestOption) (*Render, error) {
	if err := checkTemplateID(params.TemplateID); err != nil {
		return nil, err
	}
	render, _, err := request[Render](ctx, r.client, requestSpec{
		Method:   http.MethodPost,
		Path:     "/renders",
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &render, nil
}

// CreateAndPoll is like Create, but if the render comes back still
// "processing" (either because it was asynchronous, or a sync request's
// 30s wait ran out), keeps polling Get until it reaches "completed" or
// "failed".
func (r *Renders) CreateAndPoll(ctx context.Context, params CreateRenderRequest, pollOpts PollOptions, opts ...RequestOption) (*Render, error) {
	render, err := r.Create(ctx, params, opts...)
	if err != nil {
		return nil, err
	}
	if isRenderTerminal(*render) {
		return render, nil
	}
	return r.PollRender(ctx, render.ID, pollOpts, opts...)
}

// Get retrieves a render. Records are kept for 90 days.
func (r *Renders) Get(ctx context.Context, id string, opts ...RequestOption) (*Render, error) {
	render, _, err := request[Render](ctx, r.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/renders/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &render, nil
}

// PollRender polls a render until it reaches "completed" or "failed".
func (r *Renders) PollRender(ctx context.Context, id string, pollOpts PollOptions, opts ...RequestOption) (*Render, error) {
	return Poll(ctx, func(ctx context.Context) (*Render, error) {
		return r.Get(ctx, id, opts...)
	}, func(render *Render) bool { return render != nil && isRenderTerminal(*render) }, pollOpts)
}

// List lists renders, newest first.
func (r *Renders) List(ctx context.Context, params ListRendersParams, opts ...RequestOption) (*Page[Render], error) {
	return paginate[Render](ctx, r.client, "/renders", params.toQuery(), applyRequestOptions(opts))
}
