package scaluto

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// roundTripFunc adapts a function to http.RoundTripper, so tests can mock
// HTTP without any real network call.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// recordingTransport records every request it sees (after draining and
// restoring the body, so tests can both inspect what was sent and assert
// on headers/URL) and replies with a scripted sequence of responses.
type recordingTransport struct {
	mu        sync.Mutex
	requests  []*http.Request
	bodies    [][]byte
	responses []func(*http.Request) (*http.Response, error)
	call      int
}

func (t *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
		req.Body.Close()
	}
	t.requests = append(t.requests, req)
	t.bodies = append(t.bodies, body)

	idx := t.call
	t.call++
	if idx >= len(t.responses) {
		idx = len(t.responses) - 1
	}
	return t.responses[idx](req)
}

func (t *recordingTransport) lastRequest() *http.Request {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.requests) == 0 {
		return nil
	}
	return t.requests[len(t.requests)-1]
}

func (t *recordingTransport) requestCount() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.requests)
}

func jsonResponse(status int, body string) func(*http.Request) (*http.Response, error) {
	return func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: status,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Request:    req,
		}, nil
	}
}

func testClient(t *testing.T, transport http.RoundTripper, opts ...Option) *Client {
	t.Helper()
	allOpts := append([]Option{
		WithAPIKey("scl_test_123"),
		WithHTTPClient(&http.Client{Transport: transport}),
		WithBaseURL("https://api.test.scaluto.com/v1"),
	}, opts...)
	c, err := NewClient(allOpts...)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}
