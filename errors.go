package scaluto

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// ErrorCode is Scaluto's stable error code, the contract to branch on per
// docs/api.md#errors. New codes may be added within /v1; code you don't
// recognize should still be handled via its HTTP status (see Error.StatusCode).
type ErrorCode string

const (
	CodeInvalidRequest      ErrorCode = "invalid_request"
	CodeUnauthorized        ErrorCode = "unauthorized"
	CodeInsufficientCredits ErrorCode = "insufficient_credits"
	CodeForbidden           ErrorCode = "forbidden"
	CodeNotFound            ErrorCode = "not_found"
	CodeConflict            ErrorCode = "conflict"
	CodePayloadTooLarge     ErrorCode = "payload_too_large"
	CodeRateLimited         ErrorCode = "rate_limited"
	CodeInternalError       ErrorCode = "internal_error"
	CodeRenderFailed        ErrorCode = "render_failed"
)

// Error is returned for any request that reached the Scaluto API and got
// back a non-2xx response. It implements the standard error interface and
// is designed to be used with errors.As:
//
//	var apiErr *scaluto.Error
//	if errors.As(err, &apiErr) {
//		fmt.Println(apiErr.Code, apiErr.StatusCode)
//	}
//
// Network failures and request timeouts never produce an *Error — they
// produce a *ConnectionError or *TimeoutError instead, which never have a
// StatusCode or Code (nothing was ever heard back from the server).
type Error struct {
	// StatusCode is the HTTP status Scaluto responded with.
	StatusCode int
	// Code is Scaluto's stable error code, e.g. "not_found".
	Code ErrorCode
	// Message is for people and may be reworded over time; don't match on it.
	Message string
	// Param names the request field at fault (e.g. "modifications.title.font_size"), when there is one.
	Param *string
	// RequestID is Scaluto's request id, useful when contacting support.
	RequestID *string
	// RetryAfter is set from the Retry-After header, when the server sent one
	// (429 rate_limited, 413 payload_too_large, and some 5xx responses).
	RetryAfter *time.Duration
}

func (e *Error) Error() string {
	msg := fmt.Sprintf("scaluto: %s (status %d, code %q)", e.Message, e.StatusCode, e.Code)
	if e.RequestID != nil {
		msg += fmt.Sprintf(", request_id %s", *e.RequestID)
	}
	if e.Param != nil {
		msg += fmt.Sprintf(", param %s", *e.Param)
	}
	return msg
}

// ConnectionError is returned for a request that never got an HTTP response
// at all — a DNS failure, a refused connection, the TLS handshake failing,
// and so on. Unwrap returns the underlying network error.
type ConnectionError struct {
	Message string
	Err     error
}

func (e *ConnectionError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("scaluto: connection error: %s: %s", e.Message, e.Err)
	}
	return fmt.Sprintf("scaluto: connection error: %s", e.Message)
}

func (e *ConnectionError) Unwrap() error { return e.Err }

// TimeoutError is returned when a request was aborted because it exceeded
// its timeout (the client's default, a per-call override, or the caller's
// own context.Context deadline), and by Poll/CreateAndPoll-style helpers
// when polling never reached a terminal state before its own timeout.
type TimeoutError struct {
	Message string
	Err     error
}

func (e *TimeoutError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("scaluto: timeout: %s: %s", e.Message, e.Err)
	}
	return fmt.Sprintf("scaluto: timeout: %s", e.Message)
}

func (e *TimeoutError) Unwrap() error { return e.Err }

// ConfigError is returned by NewClient for a configuration problem (for
// example, a missing API key) that is detected before any request is made.
type ConfigError struct {
	Message string
}

func (e *ConfigError) Error() string { return "scaluto: " + e.Message }

// errorFromResponse builds the right kind of *Error for an HTTP response,
// per the status/code table in docs/api.md#errors. The exact Code string is
// preserved even when this SDK doesn't specifically recognize it, per the
// API's compatibility promise ("treat unknown code as the generic failure
// its HTTP status describes").
func errorFromResponse(status int, body *ErrorObject, headers http.Header) *Error {
	e := &Error{StatusCode: status}
	if body != nil {
		e.Code = ErrorCode(body.Code)
		e.Message = body.Message
		e.Param = body.Param
		e.RequestID = body.RequestID
	}
	if e.Message == "" {
		e.Message = fmt.Sprintf("request failed with status %d", status)
	}
	if ra := headers.Get("Retry-After"); ra != "" {
		if seconds, err := strconv.Atoi(ra); err == nil {
			d := time.Duration(seconds) * time.Second
			e.RetryAfter = &d
		}
	}
	return e
}

// IsAPIError reports whether err is (or wraps) a *scaluto.Error — a request
// that reached the API and got back a documented error response — and
// returns it.
func IsAPIError(err error) (*Error, bool) {
	var apiErr *Error
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

func hasCode(err error, code ErrorCode) bool {
	apiErr, ok := IsAPIError(err)
	return ok && apiErr.Code == code
}

// IsInvalidRequestError reports a 400 invalid_request.
func IsInvalidRequestError(err error) bool { return hasCode(err, CodeInvalidRequest) }

// IsAuthenticationError reports a 401 unauthorized (missing, wrong, or revoked key).
func IsAuthenticationError(err error) bool { return hasCode(err, CodeUnauthorized) }

// IsInsufficientCreditsError reports a 402 insufficient_credits. Nothing was charged.
func IsInsufficientCreditsError(err error) bool { return hasCode(err, CodeInsufficientCredits) }

// IsPermissionError reports a 403 forbidden (the key or role lacks the needed scope).
func IsPermissionError(err error) bool { return hasCode(err, CodeForbidden) }

// IsNotFoundError reports a 404 not_found.
func IsNotFoundError(err error) bool { return hasCode(err, CodeNotFound) }

// IsConflictError reports a 409 conflict (duplicate external_id, idempotency
// key reuse with a different body, webhook_limit, ...).
func IsConflictError(err error) bool { return hasCode(err, CodeConflict) }

// IsPayloadTooLargeError reports a 413 payload_too_large.
func IsPayloadTooLargeError(err error) bool { return hasCode(err, CodePayloadTooLarge) }

// IsRateLimitError reports a 429 rate_limited. Check err.RetryAfter (via
// IsAPIError) for how long to wait.
func IsRateLimitError(err error) bool { return hasCode(err, CodeRateLimited) }

// IsServerError reports a 5xx response: internal_error, render_failed, or an
// HTTP 5xx this SDK doesn't recognize the code of.
func IsServerError(err error) bool {
	apiErr, ok := IsAPIError(err)
	return ok && apiErr.StatusCode >= 500
}

// IsNetworkError reports whether err is (or wraps) a *ConnectionError — the
// request never reached the API at all.
func IsNetworkError(err error) bool {
	var connErr *ConnectionError
	return errors.As(err, &connErr)
}

// IsTimeoutError reports whether err is (or wraps) a *TimeoutError.
func IsTimeoutError(err error) bool {
	var timeoutErr *TimeoutError
	return errors.As(err, &timeoutErr)
}
