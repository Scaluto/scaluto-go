package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// BulkJobs is the /v1/bulk-jobs resource: render many images from one
// template against rows of a CSV. A tracking object, not a one-call
// pipeline — create it to register the spreadsheet and get a row count,
// then report progress as you go.
type BulkJobs struct {
	client *Client
}

// ListBulkJobsParams are the query parameters for BulkJobs.List.
type ListBulkJobsParams struct {
	CursorParams
}

func (p ListBulkJobsParams) toQuery() url.Values {
	q := url.Values{}
	setQueryInt(q, "limit", p.Limit)
	setQueryString(q, "starting_after", derefString(p.StartingAfter))
	return q
}

// UpdateBulkJobRequest is the body of PATCH /v1/bulk-jobs/{id}. Defined
// here, not in types_generated.go: it's an inline request body on a path
// operation, not a named entry under components.schemas.
type UpdateBulkJobRequest struct {
	FailedCount *int   `json:"failed_count,omitempty"`
	Status      string `json:"status,omitempty"` // running, stopped
}

// Create starts a bulk render run from CSV text (1-500 data rows).
//
// Supports WithIdempotencyKey.
func (b *BulkJobs) Create(ctx context.Context, params CreateBulkJobRequest, opts ...RequestOption) (*BulkJob, error) {
	job, _, err := request[BulkJob](ctx, b.client, requestSpec{
		Method:   http.MethodPost,
		Path:     "/bulk-jobs",
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &job, nil
}

// Get retrieves a bulk render run.
func (b *BulkJobs) Get(ctx context.Context, id string, opts ...RequestOption) (*BulkJob, error) {
	job, _, err := request[BulkJob](ctx, b.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/bulk-jobs/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &job, nil
}

// Update updates a bulk run's status or failed count. Returns a 409 *Error
// if the run is still waiting for approval.
func (b *BulkJobs) Update(ctx context.Context, id string, params UpdateBulkJobRequest, opts ...RequestOption) (*BulkJob, error) {
	job, _, err := request[BulkJob](ctx, b.client, requestSpec{
		Method:   http.MethodPatch,
		Path:     "/bulk-jobs/" + url.PathEscape(id),
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &job, nil
}

// Delete deletes a bulk render run, its history entry, its ledger rows and its stored objects.
func (b *BulkJobs) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	_, _, err := b.client.doRaw(ctx, requestSpec{
		Method:  http.MethodDelete,
		Path:    "/bulk-jobs/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	return err
}

// List lists bulk render runs.
func (b *BulkJobs) List(ctx context.Context, params ListBulkJobsParams, opts ...RequestOption) (*Page[BulkJob], error) {
	return paginate[BulkJob](ctx, b.client, "/bulk-jobs", params.toQuery(), applyRequestOptions(opts))
}

// Complete closes a bulk run.
func (b *BulkJobs) Complete(ctx context.Context, id string, opts ...RequestOption) (*BulkJob, error) {
	job, _, err := request[BulkJob](ctx, b.client, requestSpec{
		Method:  http.MethodPost,
		Path:    "/bulk-jobs/" + url.PathEscape(id) + "/complete",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &job, nil
}
