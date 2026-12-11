package scaluto

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func renderJSON(id, status string) string {
	url := `null`
	if status == "completed" {
		url = `"https://example.com/` + id + `"`
	}
	return `{"id":"` + id + `","object":"render","status":"` + status + `","output":{"format":"png","width":1,"height":1,"mode":"async","webhook_url":null},"url":` + url + `,"expires_at":null,"credits_used":0,"credits_remaining":null,"ignored_modifications":[],"error":null,"metadata":{},"external_id":null,"created_at":"2026-01-01T00:00:00Z","completed_at":null}`
}

func TestRenders_CreateAndPoll_ReachesCompleted(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(201, renderJSON("rnd_1", "processing")),
			jsonResponse(200, renderJSON("rnd_1", "processing")),
			jsonResponse(200, renderJSON("rnd_1", "completed")),
		},
	}
	c := testClient(t, transport)

	render, err := c.Renders.CreateAndPoll(context.Background(), CreateRenderRequest{TemplateID: 12}, PollOptions{Interval: time.Millisecond})
	if err != nil {
		t.Fatalf("CreateAndPoll: %v", err)
	}
	if render.Status != "completed" {
		t.Errorf("Status = %q", render.Status)
	}
	if transport.requestCount() != 3 {
		t.Errorf("requestCount = %d, want 3 (1 create + 2 polls)", transport.requestCount())
	}
}

func TestRenders_CreateAndPoll_SkipsPollingWhenAlreadyTerminal(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(201, renderJSON("rnd_1", "completed")),
		},
	}
	c := testClient(t, transport)

	render, err := c.Renders.CreateAndPoll(context.Background(), CreateRenderRequest{TemplateID: 12}, PollOptions{})
	if err != nil {
		t.Fatalf("CreateAndPoll: %v", err)
	}
	if render.Status != "completed" {
		t.Errorf("Status = %q", render.Status)
	}
	if transport.requestCount() != 1 {
		t.Errorf("requestCount = %d, want 1 (no polling needed)", transport.requestCount())
	}
}

func TestRenders_Create_RejectsInvalidTemplateID(t *testing.T) {
	transport := &recordingTransport{responses: []func(*http.Request) (*http.Response, error){jsonResponse(200, "{}")}}
	c := testClient(t, transport)

	_, err := c.Renders.Create(context.Background(), CreateRenderRequest{TemplateID: 3.14})
	if err == nil {
		t.Fatal("expected an error for a non-int/string template_id")
	}
	if transport.requestCount() != 0 {
		t.Error("should not have sent a request for an invalid template_id")
	}
}

func TestRenders_Create_AcceptsStringTemplateID(t *testing.T) {
	transport := &recordingTransport{responses: []func(*http.Request) (*http.Response, error){jsonResponse(201, renderJSON("rnd_1", "completed"))}}
	c := testClient(t, transport)

	_, err := c.Renders.Create(context.Background(), CreateRenderRequest{TemplateID: "tpl_abc"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
}

func TestRenders_Create_IdempotencyKeyHeader(t *testing.T) {
	transport := &recordingTransport{responses: []func(*http.Request) (*http.Response, error){jsonResponse(201, renderJSON("rnd_1", "completed"))}}
	c := testClient(t, transport)

	_, err := c.Renders.Create(context.Background(), CreateRenderRequest{TemplateID: 12}, WithIdempotencyKey("order-8841"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got := transport.lastRequest().Header.Get("Idempotency-Key"); got != "order-8841" {
		t.Errorf("Idempotency-Key header = %q", got)
	}
}

func TestRenders_Create_NoIdempotencyKeyByDefault(t *testing.T) {
	transport := &recordingTransport{responses: []func(*http.Request) (*http.Response, error){jsonResponse(201, renderJSON("rnd_1", "completed"))}}
	c := testClient(t, transport)

	_, err := c.Renders.Create(context.Background(), CreateRenderRequest{TemplateID: 12})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got := transport.lastRequest().Header.Get("Idempotency-Key"); got != "" {
		t.Errorf("Idempotency-Key header should be absent by default, got %q", got)
	}
}

// -- automatic retry policy --

func TestRetry_GETRetriesOnServerError(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(503, `{"error":{"code":"render_failed","message":"try again"}}`),
			jsonResponse(200, renderJSON("rnd_1", "completed")),
		},
	}
	c := testClient(t, transport, WithMaxRetries(2))

	render, err := c.Renders.Get(context.Background(), "rnd_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if render.Status != "completed" {
		t.Errorf("Status = %q", render.Status)
	}
	if transport.requestCount() != 2 {
		t.Errorf("requestCount = %d, want 2 (1 failure + 1 retry)", transport.requestCount())
	}
}

func TestRetry_WriteWithoutIdempotencyKeyIsNeverRetried(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(503, `{"error":{"code":"render_failed","message":"try again"}}`),
			jsonResponse(200, renderJSON("rnd_1", "completed")),
		},
	}
	c := testClient(t, transport, WithMaxRetries(2))

	_, err := c.Renders.Create(context.Background(), CreateRenderRequest{TemplateID: 12})
	if err == nil {
		t.Fatal("expected the first failure to be returned, not retried")
	}
	if transport.requestCount() != 1 {
		t.Errorf("requestCount = %d, want 1 (a write without an idempotency key must never auto-retry)", transport.requestCount())
	}
}

func TestRetry_WriteWithIdempotencyKeyIsRetried(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(503, `{"error":{"code":"render_failed","message":"try again"}}`),
			jsonResponse(201, renderJSON("rnd_1", "completed")),
		},
	}
	c := testClient(t, transport, WithMaxRetries(2))

	render, err := c.Renders.Create(context.Background(), CreateRenderRequest{TemplateID: 12}, WithIdempotencyKey("key-1"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if render.Status != "completed" {
		t.Errorf("Status = %q", render.Status)
	}
	if transport.requestCount() != 2 {
		t.Errorf("requestCount = %d, want 2", transport.requestCount())
	}
}

func TestRetry_NonRetryableStatusNeverRetried(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(404, `{"error":{"code":"not_found","message":"gone"}}`),
			jsonResponse(200, renderJSON("rnd_1", "completed")),
		},
	}
	c := testClient(t, transport, WithMaxRetries(2))

	_, err := c.Renders.Get(context.Background(), "rnd_1")
	if !IsNotFoundError(err) {
		t.Fatalf("expected a not_found error, got %v", err)
	}
	if transport.requestCount() != 1 {
		t.Errorf("requestCount = %d, want 1 (404 is not retryable)", transport.requestCount())
	}
}

func TestRetry_ExhaustsMaxRetriesThenReturnsError(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(500, `{"error":{"code":"internal_error","message":"a"}}`),
			jsonResponse(500, `{"error":{"code":"internal_error","message":"b"}}`),
			jsonResponse(500, `{"error":{"code":"internal_error","message":"c"}}`),
		},
	}
	c := testClient(t, transport, WithMaxRetries(2))

	_, err := c.Renders.Get(context.Background(), "rnd_1")
	if err == nil {
		t.Fatal("expected an error after exhausting retries")
	}
	if transport.requestCount() != 3 {
		t.Errorf("requestCount = %d, want 3 (1 initial + 2 retries)", transport.requestCount())
	}
}

func TestRenders_List_ByTemplateIDAndCreatedAfter(t *testing.T) {
	transport := &recordingTransport{responses: []func(*http.Request) (*http.Response, error){
		jsonResponse(200, `{"object":"list","data":[],"has_more":false,"next_cursor":null}`),
	}}
	c := testClient(t, transport)

	created := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err := c.Renders.List(context.Background(), ListRendersParams{TemplateID: "tpl_1", CreatedAfter: &created})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	q := transport.lastRequest().URL.Query()
	if q.Get("template_id") != "tpl_1" {
		t.Errorf("template_id = %q", q.Get("template_id"))
	}
	if q.Get("created_after") != "2026-01-01T00:00:00Z" {
		t.Errorf("created_after = %q", q.Get("created_after"))
	}
}
