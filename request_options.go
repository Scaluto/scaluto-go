package scaluto

import (
	"net/http"
	"time"
)

// requestOptions collects the per-call overrides every resource method
// accepts via trailing ...RequestOption arguments.
type requestOptions struct {
	idempotencyKey string
	timeout        time.Duration
	maxRetries     *int
	headers        http.Header
}

// RequestOption customizes a single API call. Pass zero or more to any
// resource method, e.g.:
//
//	client.Renders.Get(ctx, id, scaluto.WithRequestTimeout(5*time.Second))
type RequestOption func(*requestOptions)

func applyRequestOptions(opts []RequestOption) requestOptions {
	var o requestOptions
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// WithIdempotencyKey sends Idempotency-Key on this call (up to 255
// characters). A retry with the same key and the same request body, within
// 24 hours, replays the original response instead of doing the work again.
//
// Only meaningful on the documented creating POSTs: Renders.Create,
// Documents.Create, Templates.Create, Templates.Import,
// Templates.Generate, Assets.Create, Workflows.Create, BulkJobs.Create.
// The transport sends whatever header you set here regardless of which
// method you call it on, so passing it anywhere else has no effect on the
// API beyond adding the header.
func WithIdempotencyKey(key string) RequestOption {
	return func(o *requestOptions) { o.idempotencyKey = key }
}

// WithRequestTimeout overrides the client's default timeout for this call only.
func WithRequestTimeout(d time.Duration) RequestOption {
	return func(o *requestOptions) { o.timeout = d }
}

// WithRequestMaxRetries overrides the client's default retry count for this call only.
func WithRequestMaxRetries(n int) RequestOption {
	return func(o *requestOptions) { o.maxRetries = &n }
}

// WithRequestHeader sets an extra header for this call only.
func WithRequestHeader(key, value string) RequestOption {
	return func(o *requestOptions) {
		if o.headers == nil {
			o.headers = make(http.Header)
		}
		o.headers.Set(key, value)
	}
}
