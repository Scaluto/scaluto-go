package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// Workflows is the /v1/workflows resource.
type Workflows struct {
	client *Client
	// Runs triggers and inspects a workflow's runs.
	Runs *WorkflowRuns
}

// ListWorkflowsParams are the query parameters for Workflows.List.
type ListWorkflowsParams struct {
	CursorParams
	TemplateID string
	Enabled    *bool
}

func (p ListWorkflowsParams) toQuery() url.Values {
	q := url.Values{}
	setQueryInt(q, "limit", p.Limit)
	setQueryString(q, "starting_after", derefString(p.StartingAfter))
	setQueryString(q, "template_id", p.TemplateID)
	setQueryBool(q, "enabled", p.Enabled)
	return q
}

// Create creates a workflow: one webhook destination, no spreadsheet source.
//
// Supports WithIdempotencyKey.
func (w *Workflows) Create(ctx context.Context, params SaveWorkflowRequest, opts ...RequestOption) (*Workflow, error) {
	wf, _, err := request[Workflow](ctx, w.client, requestSpec{
		Method:   http.MethodPost,
		Path:     "/workflows",
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &wf, nil
}

// Get retrieves a workflow, with its inputs.
func (w *Workflows) Get(ctx context.Context, id string, opts ...RequestOption) (*WorkflowDetail, error) {
	wf, _, err := request[WorkflowDetail](ctx, w.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/workflows/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &wf, nil
}

// Update partially updates a workflow — only the fields you send are changed.
func (w *Workflows) Update(ctx context.Context, id string, params SaveWorkflowRequest, opts ...RequestOption) (*Workflow, error) {
	wf, _, err := request[Workflow](ctx, w.client, requestSpec{
		Method:   http.MethodPatch,
		Path:     "/workflows/" + url.PathEscape(id),
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &wf, nil
}

// Delete deletes a workflow.
func (w *Workflows) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	_, _, err := w.client.doRaw(ctx, requestSpec{
		Method:  http.MethodDelete,
		Path:    "/workflows/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	return err
}

// List lists workflows.
func (w *Workflows) List(ctx context.Context, params ListWorkflowsParams, opts ...RequestOption) (*Page[Workflow], error) {
	return paginate[Workflow](ctx, w.client, "/workflows", params.toQuery(), applyRequestOptions(opts))
}

// Pause pauses a workflow.
func (w *Workflows) Pause(ctx context.Context, id string, opts ...RequestOption) (*Workflow, error) {
	wf, _, err := request[Workflow](ctx, w.client, requestSpec{
		Method:  http.MethodPost,
		Path:    "/workflows/" + url.PathEscape(id) + "/pause",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &wf, nil
}

// Resume resumes a paused workflow.
func (w *Workflows) Resume(ctx context.Context, id string, opts ...RequestOption) (*Workflow, error) {
	wf, _, err := request[Workflow](ctx, w.client, requestSpec{
		Method:  http.MethodPost,
		Path:    "/workflows/" + url.PathEscape(id) + "/resume",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &wf, nil
}

// WorkflowRuns is the /v1/workflows/{id}/runs resource.
type WorkflowRuns struct {
	client *Client
}

// TriggerWorkflowRequest is the body of POST /v1/workflows/{id}/runs.
// Defined here, not in types_generated.go: it's an inline request body on
// a path operation, not a named entry under components.schemas.
type TriggerWorkflowRequest struct {
	// Data is merged into the render as variables for this one run.
	Data map[string]string `json:"data,omitempty"`
}

// ListWorkflowRunsParams are the query parameters for WorkflowRuns.List.
type ListWorkflowRunsParams struct {
	CursorParams
	Status string
}

func (p ListWorkflowRunsParams) toQuery() url.Values {
	q := url.Values{}
	setQueryInt(q, "limit", p.Limit)
	setQueryString(q, "starting_after", derefString(p.StartingAfter))
	setQueryString(q, "status", p.Status)
	return q
}

func isWorkflowRunTerminal(run WorkflowRun) bool {
	switch run.Status {
	case "succeeded", "partial", "failed", "skipped":
		return true
	default:
		return false
	}
}

// Trigger runs a workflow now, outside its normal trigger. Returns a 409
// *Error if the workflow is paused.
func (r *WorkflowRuns) Trigger(ctx context.Context, workflowID string, params TriggerWorkflowRequest, opts ...RequestOption) (*WorkflowRun, error) {
	run, _, err := request[WorkflowRun](ctx, r.client, requestSpec{
		Method:   http.MethodPost,
		Path:     "/workflows/" + url.PathEscape(workflowID) + "/runs",
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// TriggerAndPoll is like Trigger, but polls until the run reaches a terminal status.
func (r *WorkflowRuns) TriggerAndPoll(ctx context.Context, workflowID string, params TriggerWorkflowRequest, pollOpts PollOptions, opts ...RequestOption) (*WorkflowRun, error) {
	run, err := r.Trigger(ctx, workflowID, params, opts...)
	if err != nil {
		return nil, err
	}
	if isWorkflowRunTerminal(*run) {
		return run, nil
	}
	return r.PollRun(ctx, workflowID, run.ID, pollOpts, opts...)
}

// Get retrieves a workflow run.
func (r *WorkflowRuns) Get(ctx context.Context, workflowID, runID string, opts ...RequestOption) (*WorkflowRun, error) {
	run, _, err := request[WorkflowRun](ctx, r.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/workflows/" + url.PathEscape(workflowID) + "/runs/" + url.PathEscape(runID),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// PollRun polls a workflow run until it reaches "succeeded", "partial", "failed" or "skipped".
func (r *WorkflowRuns) PollRun(ctx context.Context, workflowID, runID string, pollOpts PollOptions, opts ...RequestOption) (*WorkflowRun, error) {
	return Poll(ctx, func(ctx context.Context) (*WorkflowRun, error) {
		return r.Get(ctx, workflowID, runID, opts...)
	}, func(run *WorkflowRun) bool { return run != nil && isWorkflowRunTerminal(*run) }, pollOpts)
}

// List lists a workflow's runs.
func (r *WorkflowRuns) List(ctx context.Context, workflowID string, params ListWorkflowRunsParams, opts ...RequestOption) (*Page[WorkflowRun], error) {
	return paginate[WorkflowRun](ctx, r.client, "/workflows/"+url.PathEscape(workflowID)+"/runs", params.toQuery(), applyRequestOptions(opts))
}
