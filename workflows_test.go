package scaluto

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func workflowRunJSON(id, status string) string {
	return `{"id":"` + id + `","object":"workflow_run","workflow_id":"wf_1","status":"` + status + `","fired_by":"manual","render_id":null,"created_at":"2026-01-01T00:00:00Z","completed_at":null,"error":null}`
}

func TestWorkflowRuns_TriggerAndPoll(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(202, workflowRunJSON("run_1", "queued")),
			jsonResponse(200, workflowRunJSON("run_1", "running")),
			jsonResponse(200, workflowRunJSON("run_1", "succeeded")),
		},
	}
	c := testClient(t, transport)

	run, err := c.Workflows.Runs.TriggerAndPoll(context.Background(), "wf_1", TriggerWorkflowRequest{Data: map[string]string{"player": "ada"}}, PollOptions{Interval: time.Millisecond})
	if err != nil {
		t.Fatalf("TriggerAndPoll: %v", err)
	}
	if run.Status != "succeeded" {
		t.Errorf("Status = %q", run.Status)
	}
	if transport.requestCount() != 3 {
		t.Errorf("requestCount = %d, want 3", transport.requestCount())
	}
}

func TestWorkflowRuns_TriggerPaused(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(409, `{"error":{"code":"conflict","message":"workflow is paused"}}`),
		},
	}
	c := testClient(t, transport)

	_, err := c.Workflows.Runs.Trigger(context.Background(), "wf_1", TriggerWorkflowRequest{})
	if !IsConflictError(err) {
		t.Fatalf("expected a conflict error, got %v", err)
	}
}

func TestWorkflows_PauseResume(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"id":"wf_1","object":"workflow","name":"n","template_id":"tpl_1","template_name":"t","format":"png","width":1,"height":1,"trigger":"manual","enabled":false,"created_at":"2026-01-01T00:00:00Z"}`),
		},
	}
	c := testClient(t, transport)

	wf, err := c.Workflows.Pause(context.Background(), "wf_1")
	if err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if wf.Enabled {
		t.Error("expected Enabled=false")
	}
	if transport.lastRequest().URL.Path != "/v1/workflows/wf_1/pause" {
		t.Errorf("path = %s", transport.lastRequest().URL.Path)
	}
}

func TestWorkflows_ListEnabledFilter(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"list","data":[],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)
	enabled := true
	_, err := c.Workflows.List(context.Background(), ListWorkflowsParams{Enabled: &enabled})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if got := transport.lastRequest().URL.Query().Get("enabled"); got != "true" {
		t.Errorf("enabled = %q", got)
	}
}
