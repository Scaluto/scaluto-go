package scaluto

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestErrorCodeMapping(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		checkFn  func(error) bool
	}{
		{"invalid_request", 400, `{"error":{"code":"invalid_request","message":"bad","param":"output.format","request_id":"req_1"}}`, CodeInvalidRequest, IsInvalidRequestError},
		{"unauthorized", 401, `{"error":{"code":"unauthorized","message":"bad key"}}`, CodeUnauthorized, IsAuthenticationError},
		{"insufficient_credits", 402, `{"error":{"code":"insufficient_credits","message":"empty"}}`, CodeInsufficientCredits, IsInsufficientCreditsError},
		{"forbidden", 403, `{"error":{"code":"forbidden","message":"no scope"}}`, CodeForbidden, IsPermissionError},
		{"not_found", 404, `{"error":{"code":"not_found","message":"nope"}}`, CodeNotFound, IsNotFoundError},
		{"conflict", 409, `{"error":{"code":"conflict","message":"dup"}}`, CodeConflict, IsConflictError},
		{"payload_too_large", 413, `{"error":{"code":"payload_too_large","message":"too big"}}`, CodePayloadTooLarge, IsPayloadTooLargeError},
		{"internal_error", 500, `{"error":{"code":"internal_error","message":"oops"}}`, CodeInternalError, IsServerError},
		{"render_failed", 503, `{"error":{"code":"render_failed","message":"timed out"}}`, CodeRenderFailed, IsServerError},
		{"unknown_future_code", 418, `{"error":{"code":"teapot_overflow","message":"??"}}`, "teapot_overflow", nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// rate_limited (429) is exercised separately below since it also
			// triggers this SDK's automatic retry policy.
			transport := &recordingTransport{
				responses: []func(*http.Request) (*http.Response, error){
					jsonResponse(tc.status, tc.body),
				},
			}
			c := testClient(t, transport, WithMaxRetries(0))
			_, err := c.Renders.Get(context.Background(), "rnd_1")
			if err == nil {
				t.Fatal("expected an error")
			}
			apiErr, ok := IsAPIError(err)
			if !ok {
				t.Fatalf("expected *scaluto.Error, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tc.status {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, tc.status)
			}
			if apiErr.Code != tc.wantCode {
				t.Errorf("Code = %q, want %q", apiErr.Code, tc.wantCode)
			}
			if tc.checkFn != nil && !tc.checkFn(err) {
				t.Errorf("predicate function returned false for %s", tc.name)
			}
			// An error code this SDK doesn't recognize must still carry the
			// right HTTP status and the raw code string, per the compatibility
			// promise ("treat unknown code as the generic failure its status describes").
			if tc.name == "unknown_future_code" && apiErr.StatusCode != 418 {
				t.Errorf("unknown code lost its HTTP status: %d", apiErr.StatusCode)
			}
		})
	}
}

func TestRateLimitError_RetryAfter(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			func(req *http.Request) (*http.Response, error) {
				resp, _ := jsonResponse(429, `{"error":{"code":"rate_limited","message":"slow down"}}`)(req)
				resp.Header.Set("Retry-After", "7")
				return resp, nil
			},
		},
	}
	c := testClient(t, transport, WithMaxRetries(0))
	_, err := c.Renders.Get(context.Background(), "rnd_1")
	if !IsRateLimitError(err) {
		t.Fatalf("expected a rate limit error, got %T: %v", err, err)
	}
	apiErr, _ := IsAPIError(err)
	if apiErr.RetryAfter == nil || *apiErr.RetryAfter != 7*time.Second {
		t.Errorf("RetryAfter = %v, want 7s", apiErr.RetryAfter)
	}
}

func TestParamAndRequestIDArePreserved(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(400, `{"error":{"code":"invalid_request","message":"bad font size","param":"modifications.title.font_size","request_id":"req_abc"}}`),
		},
	}
	c := testClient(t, transport)
	_, err := c.Renders.Get(context.Background(), "rnd_1")
	apiErr, ok := IsAPIError(err)
	if !ok {
		t.Fatalf("expected *scaluto.Error, got %T", err)
	}
	if apiErr.Param == nil || *apiErr.Param != "modifications.title.font_size" {
		t.Errorf("Param = %v", apiErr.Param)
	}
	if apiErr.RequestID == nil || *apiErr.RequestID != "req_abc" {
		t.Errorf("RequestID = %v", apiErr.RequestID)
	}
}

func TestNetworkError(t *testing.T) {
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})
	c := testClient(t, transport, WithMaxRetries(0))
	_, err := c.Renders.Get(context.Background(), "rnd_1")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !IsNetworkError(err) {
		t.Fatalf("expected a network error, got %T: %v", err, err)
	}
	if _, ok := IsAPIError(err); ok {
		t.Error("a network error must not also be an *Error (no HTTP response was ever received)")
	}
}

func TestTimeoutError_PerRequestTimeout(t *testing.T) {
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		<-req.Context().Done()
		return nil, req.Context().Err()
	})
	c := testClient(t, transport, WithMaxRetries(0))
	_, err := c.Renders.Get(context.Background(), "rnd_1", WithRequestTimeout(1*time.Nanosecond))
	if err == nil {
		t.Fatal("expected a timeout error")
	}
	if !IsTimeoutError(err) {
		t.Fatalf("expected a timeout error, got %T: %v", err, err)
	}
}

func TestContextCancellation_PropagatesWithoutRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		cancel()
		<-req.Context().Done()
		return nil, req.Context().Err()
	})
	c := testClient(t, transport, WithMaxRetries(2))
	_, err := c.Renders.Get(ctx, "rnd_1")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected errors.Is(err, context.Canceled), got %T: %v", err, err)
	}
	if IsTimeoutError(err) {
		t.Error("explicit cancellation should not be reported as a timeout")
	}
}
