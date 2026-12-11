package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// Documents is the /v1/documents resource: render a multi-page template as
// an async document job (PDF and/or per-page images).
type Documents struct {
	client *Client
}

func isDocumentTerminal(d Document) bool {
	return d.Status == "succeeded" || d.Status == "failed" || d.Status == "partial"
}

// Create renders a multi-page template as an async document job. Always
// asynchronous — poll Get or use CreateAndPoll.
//
// Supports WithIdempotencyKey.
func (d *Documents) Create(ctx context.Context, params CreateDocumentRequest, opts ...RequestOption) (*Document, error) {
	if err := checkTemplateID(params.TemplateID); err != nil {
		return nil, err
	}
	doc, _, err := request[Document](ctx, d.client, requestSpec{
		Method:   http.MethodPost,
		Path:     "/documents",
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

// CreateAndPoll is like Create, but polls until the job reaches a terminal status.
func (d *Documents) CreateAndPoll(ctx context.Context, params CreateDocumentRequest, pollOpts PollOptions, opts ...RequestOption) (*Document, error) {
	doc, err := d.Create(ctx, params, opts...)
	if err != nil {
		return nil, err
	}
	if isDocumentTerminal(*doc) {
		return doc, nil
	}
	return d.PollDocument(ctx, doc.ID, pollOpts, opts...)
}

// Get polls a document job.
func (d *Documents) Get(ctx context.Context, id string, opts ...RequestOption) (*Document, error) {
	doc, _, err := request[Document](ctx, d.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/documents/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

// PollDocument polls a document job until it reaches "succeeded", "partial" or "failed".
func (d *Documents) PollDocument(ctx context.Context, id string, pollOpts PollOptions, opts ...RequestOption) (*Document, error) {
	return Poll(ctx, func(ctx context.Context) (*Document, error) {
		return d.Get(ctx, id, opts...)
	}, func(doc *Document) bool { return doc != nil && isDocumentTerminal(*doc) }, pollOpts)
}

// Retry re-queues only the pages still in a failed state; pages that
// already succeeded are left exactly as they are. Returns a 409 *Error if
// there are no failed pages to retry.
func (d *Documents) Retry(ctx context.Context, id string, opts ...RequestOption) (*Document, error) {
	doc, _, err := request[Document](ctx, d.client, requestSpec{
		Method:  http.MethodPost,
		Path:    "/documents/" + url.PathEscape(id) + "/retry",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}
