package scaluto

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestNewClient_MissingAPIKey(t *testing.T) {
	t.Setenv("SCALUTO_API_KEY", "")
	_, err := NewClient()
	if err == nil {
		t.Fatal("expected an error when no API key is configured")
	}
	var cfgErr *ConfigError
	if !isConfigError(err, &cfgErr) {
		t.Fatalf("expected *ConfigError, got %T: %v", err, err)
	}
	if !strings.Contains(cfgErr.Error(), "SCALUTO_API_KEY") {
		t.Errorf("error message should mention SCALUTO_API_KEY, got: %s", cfgErr.Error())
	}
}

func isConfigError(err error, target **ConfigError) bool {
	if ce, ok := err.(*ConfigError); ok {
		*target = ce
		return true
	}
	return false
}

func TestNewClient_EnvVarFallback(t *testing.T) {
	t.Setenv("SCALUTO_API_KEY", "scl_test_from_env")
	c, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if c.apiKey != "scl_test_from_env" {
		t.Errorf("apiKey = %q, want from env var", c.apiKey)
	}
}

func TestNewClient_ExplicitAPIKeyWinsOverEnv(t *testing.T) {
	t.Setenv("SCALUTO_API_KEY", "scl_test_from_env")
	c, err := NewClient(WithAPIKey("scl_test_explicit"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if c.apiKey != "scl_test_explicit" {
		t.Errorf("apiKey = %q, want explicit value", c.apiKey)
	}
}

func TestNewClient_Defaults(t *testing.T) {
	c, err := NewClient(WithAPIKey("scl_test_123"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if c.baseURL != DefaultBaseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, DefaultBaseURL)
	}
	if c.timeout != defaultTimeout {
		t.Errorf("timeout = %v, want %v", c.timeout, defaultTimeout)
	}
	if c.maxRetries != defaultMaxRetries {
		t.Errorf("maxRetries = %v, want %v", c.maxRetries, defaultMaxRetries)
	}
}

func TestClient_AuthHeaderPresentAndKeyNeverLeaked(t *testing.T) {
	const apiKey = "scl_live_super_secret_value"
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"account","workspace":{"id":"ws_1","name":"Acme"},"key":{"id":"key_1","name":"k","created_at":"2026-01-01T00:00:00Z"},"scopes":["renders:write"],"plan":"growth","credits_remaining":10,"credits_renew_at":"2026-01-01T00:00:00Z"}`),
		},
	}
	c := testClient(t, transport, WithAPIKey(apiKey))

	me, err := c.Account.Me(context.Background())
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if me.Workspace.ID != "ws_1" {
		t.Errorf("Workspace.ID = %q, want ws_1", me.Workspace.ID)
	}

	req := transport.lastRequest()
	if got := req.Header.Get("Authorization"); got != "Bearer "+apiKey {
		t.Errorf("Authorization header = %q", got)
	}

	// The API key must never appear anywhere else: not in the URL, not in
	// any error message this SDK might construct.
	if strings.Contains(req.URL.String(), apiKey) {
		t.Errorf("API key leaked into request URL: %s", req.URL.String())
	}
}

func TestClient_KeyNeverLeakedInErrorMessages(t *testing.T) {
	const apiKey = "scl_live_super_secret_value"
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(401, `{"error":{"code":"unauthorized","message":"Invalid API key","request_id":"req_1"}}`),
		},
	}
	c := testClient(t, transport, WithAPIKey(apiKey))

	_, err := c.Account.Me(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), apiKey) {
		t.Errorf("API key leaked into error message: %s", err.Error())
	}
}

func TestClient_UserAgentAndDefaultHeaders(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"list","data":[],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport, WithDefaultHeader("X-My-App", "test-suite"))

	_, err := c.Fonts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	req := transport.lastRequest()
	if !strings.HasPrefix(req.Header.Get("User-Agent"), "scaluto-go/") {
		t.Errorf("User-Agent = %q", req.Header.Get("User-Agent"))
	}
	if got := req.Header.Get("X-My-App"); got != "test-suite" {
		t.Errorf("X-My-App header = %q", got)
	}
	if got := req.Header.Get("Accept"); got != "application/json" {
		t.Errorf("Accept header = %q", got)
	}
}

func TestClient_RequestSerialization(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(201, `{"id":"rnd_1","object":"render","status":"completed","output":{"format":"png","width":100,"height":100,"mode":"sync","webhook_url":null},"url":"https://example.com/x","expires_at":"2026-01-01T00:00:00Z","credits_used":1,"credits_remaining":9,"ignored_modifications":[],"error":null,"metadata":{},"external_id":null,"created_at":"2026-01-01T00:00:00Z","completed_at":"2026-01-01T00:00:00Z"}`),
		},
	}
	c := testClient(t, transport)

	_, err := c.Renders.Create(context.Background(), CreateRenderRequest{
		TemplateID: 12,
		Modifications: map[string]any{
			"title": map[string]any{"text": "Launch day"},
		},
		ExternalID: "order-1",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	req := transport.lastRequest()
	if req.Method != http.MethodPost {
		t.Errorf("method = %s", req.Method)
	}
	if req.URL.Path != "/v1/renders" {
		t.Errorf("path = %s", req.URL.Path)
	}
	if got := req.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	body := string(transport.bodies[0])
	if !strings.Contains(body, `"template_id":12`) {
		t.Errorf("body missing template_id: %s", body)
	}
	if !strings.Contains(body, `"external_id":"order-1"`) {
		t.Errorf("body missing external_id: %s", body)
	}
}

func TestClient_ResponseDeserialization(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"id":"rnd_1","object":"render","status":"processing","output":{"format":"gif","width":200,"height":100,"mode":"async","webhook_url":null},"url":null,"expires_at":null,"credits_used":0,"credits_remaining":null,"ignored_modifications":["titel"],"error":null,"metadata":{"a":"b"},"external_id":"ext-1","created_at":"2026-01-01T00:00:00Z","completed_at":null}`),
		},
	}
	c := testClient(t, transport)

	render, err := c.Renders.Get(context.Background(), "rnd_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if render.Status != "processing" {
		t.Errorf("Status = %q", render.Status)
	}
	if render.URL != nil {
		t.Errorf("URL = %v, want nil", render.URL)
	}
	if render.CreditsRemaining != nil {
		t.Errorf("CreditsRemaining = %v, want nil", render.CreditsRemaining)
	}
	if len(render.IgnoredModifications) != 1 || render.IgnoredModifications[0] != "titel" {
		t.Errorf("IgnoredModifications = %v", render.IgnoredModifications)
	}
	if render.Metadata["a"] != "b" {
		t.Errorf("Metadata = %v", render.Metadata)
	}
	if render.ExternalID == nil || *render.ExternalID != "ext-1" {
		t.Errorf("ExternalID = %v", render.ExternalID)
	}
}

func TestClient_UnknownFieldsAreIgnored(t *testing.T) {
	// Per the API's compatibility promise, /v1 only ever adds fields; this
	// SDK must ignore ones it doesn't know about rather than erroring.
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"id":"rnd_1","object":"render","status":"completed","a_future_field":{"nested":true},"output":{"format":"png","width":1,"height":1,"mode":"sync","webhook_url":null},"url":"https://x","expires_at":"2026-01-01T00:00:00Z","credits_used":1,"credits_remaining":1,"ignored_modifications":[],"error":null,"metadata":{},"external_id":null,"created_at":"2026-01-01T00:00:00Z","completed_at":"2026-01-01T00:00:00Z"}`),
		},
	}
	c := testClient(t, transport)
	render, err := c.Renders.Get(context.Background(), "rnd_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if render.Status != "completed" {
		t.Errorf("Status = %q", render.Status)
	}
}

func TestClient_RedirectStripsAuthorizationCrossHost(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://a.example.com/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer secret")
	via := []*http.Request{req}

	crossHost, err := http.NewRequest(http.MethodGet, "https://b.example.com/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	crossHost.Header.Set("Authorization", "Bearer secret")
	if err := stripSensitiveHeadersOnRedirect(crossHost, via); err != nil {
		t.Fatalf("CheckRedirect: %v", err)
	}
	if crossHost.Header.Get("Authorization") != "" {
		t.Error("Authorization header should be stripped on cross-host redirect")
	}

	sameHost, err := http.NewRequest(http.MethodGet, "https://a.example.com/y", nil)
	if err != nil {
		t.Fatal(err)
	}
	sameHost.Header.Set("Authorization", "Bearer secret")
	if err := stripSensitiveHeadersOnRedirect(sameHost, via); err != nil {
		t.Fatalf("CheckRedirect: %v", err)
	}
	if sameHost.Header.Get("Authorization") != "Bearer secret" {
		t.Error("Authorization header should be kept on same-host redirect")
	}
}
