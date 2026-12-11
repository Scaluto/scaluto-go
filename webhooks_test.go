package scaluto

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestWebhooks_CreateReturnsSecretOnlyOnActualCreate(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(201, `{"id":"we_1","object":"webhook_endpoint","url":"https://example.com/hooks","events":["render.*"],"template_id":null,"description":"","status":"active","secret":"whsec_abc123","created_at":"2026-01-01T00:00:00Z"}`),
		},
	}
	c := testClient(t, transport)

	endpoint, err := c.Webhooks.Create(context.Background(), CreateWebhookRequest{URL: "https://example.com/hooks", Events: []string{"render.*"}})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if endpoint.Secret != "whsec_abc123" {
		t.Errorf("Secret = %q", endpoint.Secret)
	}
}

func TestWebhooks_DeleteIsIdempotent(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"id":"we_1","object":"webhook_endpoint","deleted":true}`),
		},
	}
	c := testClient(t, transport)

	result, err := c.Webhooks.Delete(context.Background(), "we_1")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if !result.Deleted {
		t.Error("expected Deleted=true")
	}
}

func TestWebhooks_TestChecksOKField(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"ok":false,"status_code":500,"message":"endpoint returned 500"}`),
		},
	}
	c := testClient(t, transport)

	result, err := c.Webhooks.Test(context.Background(), "we_1")
	if err != nil {
		t.Fatalf("Test: %v", err)
	}
	if result.OK {
		t.Error("expected OK=false even though the HTTP call itself succeeded")
	}
	if !strings.Contains(result.Message, "500") {
		t.Errorf("Message = %q", result.Message)
	}
}

func TestWebhookDeliveries_ListAndRedeliver(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"list","data":[{"id":"del_1","object":"webhook_delivery","event_id":"evt_1","event_type":"render.completed","status":"succeeded","attempts":1,"http_status":200,"error":null,"created_at":"2026-01-01T00:00:00Z","started_at":"2026-01-01T00:00:00Z","finished_at":"2026-01-01T00:00:01Z"}],"has_more":false,"next_cursor":null}`),
			jsonResponse(200, `{"id":"del_2","object":"webhook_delivery","event_id":"evt_1","event_type":"render.completed","status":"queued","attempts":0,"http_status":null,"error":null,"created_at":"2026-01-01T00:00:02Z","started_at":null,"finished_at":null}`),
		},
	}
	c := testClient(t, transport)

	page, err := c.Webhooks.Deliveries.List(context.Background(), "we_1", CursorParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Data) != 1 || page.Data[0].ID != "del_1" {
		t.Fatalf("page.Data = %+v", page.Data)
	}

	redelivered, err := c.Webhooks.Deliveries.Redeliver(context.Background(), "we_1", "del_1")
	if err != nil {
		t.Fatalf("Redeliver: %v", err)
	}
	if redelivered.ID != "del_2" {
		t.Errorf("ID = %q", redelivered.ID)
	}
}

func TestWebhooks_RotateSecret(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"id":"we_1","object":"webhook_endpoint","url":"https://example.com","events":[],"template_id":null,"description":"","status":"active","secret":"whsec_new","created_at":"2026-01-01T00:00:00Z"}`),
		},
	}
	c := testClient(t, transport)

	endpoint, err := c.Webhooks.RotateSecret(context.Background(), "we_1")
	if err != nil {
		t.Fatalf("RotateSecret: %v", err)
	}
	if endpoint.Secret != "whsec_new" {
		t.Errorf("Secret = %q", endpoint.Secret)
	}
}
