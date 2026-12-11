package scaluto

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// requestSpec describes one API call to Client.doRaw. Exactly one of
// JSONBody or RawBody should be set (RawBody for the one multipart upload
// endpoint, assets.create; JSONBody for everything else).
type requestSpec struct {
	Method         string
	Path           string
	Query          url.Values
	JSONBody       any
	RawBody        []byte
	RawContentType string
	Options        requestOptions
}

// isSafeToRetryAutomatically mirrors the conservative retry policy
// documented throughout this SDK: a GET is always safe to repeat; a write
// is only safe to repeat automatically when the caller gave us an
// Idempotency-Key, since repeating it then replays the original response
// instead of doing the work twice. Never retry any other write silently
// just because the failure looked transient.
func isSafeToRetryAutomatically(method, idempotencyKey string) bool {
	if method == http.MethodGet {
		return true
	}
	return idempotencyKey != ""
}

func isRetryableStatus(status int) bool {
	switch status {
	case http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func backoffDelay(attempt int, retryAfterHeader string) time.Duration {
	if retryAfterHeader != "" {
		if seconds, err := strconv.Atoi(retryAfterHeader); err == nil && seconds >= 0 {
			return time.Duration(seconds) * time.Second
		}
	}
	base := 500 * time.Millisecond * time.Duration(int64(1)<<uint(attempt))
	if base > 8*time.Second {
		base = 8 * time.Second
	}
	jitter := time.Duration(rand.Int63n(int64(base)/5 + 1))
	return base + jitter
}

// sleepBackoff waits out a retry delay, returning early with ctx.Err() if
// ctx is done first.
func sleepBackoff(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) setHeaders(req *http.Request, contentType string, opts requestOptions) {
	for key, values := range c.defaultHeaders {
		for _, v := range values {
			req.Header.Set(key, v)
		}
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if opts.idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", opts.idempotencyKey)
	}
	for key, values := range opts.headers {
		for _, v := range values {
			req.Header.Set(key, v)
		}
	}
}

// doRaw sends one request, retrying automatically per isSafeToRetryAutomatically,
// and returns the raw response body bytes on a 2xx response. On a non-2xx
// response it returns a *Error built from the documented error envelope. On
// a failure that never got an HTTP response at all, it returns a
// *ConnectionError or *TimeoutError (or the caller's own context error, for
// explicit cancellation).
func (c *Client) doRaw(ctx context.Context, spec requestSpec) ([]byte, *http.Response, error) {
	timeout := c.timeout
	if spec.Options.timeout > 0 {
		timeout = spec.Options.timeout
	}
	maxRetries := c.maxRetries
	if spec.Options.maxRetries != nil {
		maxRetries = *spec.Options.maxRetries
	}
	if maxRetries < 0 {
		maxRetries = 0
	}

	fullURL := c.baseURL + spec.Path
	if len(spec.Query) > 0 {
		fullURL += "?" + spec.Query.Encode()
	}

	var bodyBytes []byte
	contentType := ""
	switch {
	case spec.RawBody != nil:
		bodyBytes = spec.RawBody
		contentType = spec.RawContentType
	case spec.JSONBody != nil:
		encoded, err := json.Marshal(spec.JSONBody)
		if err != nil {
			return nil, nil, fmt.Errorf("scaluto: encoding request body: %w", err)
		}
		bodyBytes = encoded
		contentType = "application/json"
	}

	isSafeRetry := isSafeToRetryAutomatically(spec.Method, spec.Options.idempotencyKey)

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		resp, data, err := c.doAttempt(ctx, spec.Method, fullURL, contentType, bodyBytes, timeout, spec.Options)
		if err != nil {
			switch {
			case errors.Is(err, context.Canceled) && ctx.Err() == context.Canceled:
				// The caller's own context was canceled — never retry, and
				// surface it as-is so errors.Is(err, context.Canceled) works.
				return nil, nil, err
			case errors.Is(err, context.DeadlineExceeded):
				lastErr = &TimeoutError{Message: fmt.Sprintf("request timed out after %s", timeout), Err: err}
			default:
				lastErr = &ConnectionError{Message: "request failed", Err: err}
			}
			if attempt < maxRetries && isSafeRetry {
				if sleepErr := sleepBackoff(ctx, backoffDelay(attempt, "")); sleepErr != nil {
					return nil, nil, sleepErr
				}
				continue
			}
			return nil, nil, lastErr
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return data, resp, nil
		}

		if attempt < maxRetries && isSafeRetry && isRetryableStatus(resp.StatusCode) {
			if sleepErr := sleepBackoff(ctx, backoffDelay(attempt, resp.Header.Get("Retry-After"))); sleepErr != nil {
				return nil, nil, sleepErr
			}
			continue
		}

		var errBody *ErrorObject
		if len(data) > 0 {
			var wrapper ErrorResponse
			if jsonErr := json.Unmarshal(data, &wrapper); jsonErr == nil && wrapper.Error.Code != "" {
				errBody = &wrapper.Error
			}
		}
		return nil, resp, errorFromResponse(resp.StatusCode, errBody, resp.Header)
	}

	// Unreachable: the loop above always returns. Kept for safety.
	if lastErr != nil {
		return nil, nil, lastErr
	}
	return nil, nil, &ConnectionError{Message: "request failed for an unknown reason"}
}

func (c *Client) doAttempt(
	ctx context.Context,
	method, fullURL, contentType string,
	bodyBytes []byte,
	timeout time.Duration,
	opts requestOptions,
) (*http.Response, []byte, error) {
	attemptCtx := ctx
	if timeout > 0 {
		var cancel context.CancelFunc
		attemptCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	var bodyReader io.Reader
	if bodyBytes != nil {
		bodyReader = bytes.NewReader(bodyBytes)
	}
	req, err := http.NewRequestWithContext(attemptCtx, method, fullURL, bodyReader)
	if err != nil {
		return nil, nil, fmt.Errorf("scaluto: building request: %w", err)
	}
	c.setHeaders(req, contentType, opts)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, nil, fmt.Errorf("scaluto: reading response body: %w", err)
	}
	return resp, data, nil
}

// request issues spec and decodes a 2xx JSON response into T. T should be
// a struct (or similar) matching the endpoint's documented response shape;
// an empty body decodes to T's zero value.
func request[T any](ctx context.Context, c *Client, spec requestSpec) (T, *http.Response, error) {
	var zero T
	data, resp, err := c.doRaw(ctx, spec)
	if err != nil {
		return zero, resp, err
	}
	if len(data) == 0 {
		return zero, resp, nil
	}
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		return zero, resp, fmt.Errorf("scaluto: decoding response: %w", err)
	}
	return out, resp, nil
}

// -- small query-string helpers used by the resource files' List methods --

func setQueryString(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func setQueryInt(q url.Values, key string, value *int) {
	if value != nil {
		q.Set(key, strconv.Itoa(*value))
	}
}

func setQueryBool(q url.Values, key string, value *bool) {
	if value != nil {
		q.Set(key, strconv.FormatBool(*value))
	}
}

func setQueryStrings(q url.Values, key string, values []string) {
	for _, v := range values {
		q.Add(key, v)
	}
}

func setQueryTime(q url.Values, key string, value *time.Time) {
	if value != nil {
		q.Set(key, value.UTC().Format(time.RFC3339))
	}
}
