package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// Webhooks is the /v1/webhooks resource: webhook endpoints, a separate
// subscription mechanism from a render's own output.webhook_url or a
// workflow's destination_webhook_url. A webhook endpoint fires for
// anything on the event catalog, across a whole workspace.
//
// Verifying a delivery's signature is a separate concern handled by the
// github.com/Scaluto/scaluto-go/signature package, not this resource.
type Webhooks struct {
	client *Client
	// Deliveries lists and redelivers a webhook endpoint's deliveries.
	Deliveries *WebhookDeliveries
}

// DeleteWebhookResult is the response of DELETE /v1/webhooks/{id}.
// TestWebhookResult is the response of POST /v1/webhooks/{id}/test. Check
// OK — the HTTP status is 200 regardless of what the endpoint returned.
// Both are defined here, not in types_generated.go: they're inline
// response bodies on path operations, not named entries under
// components.schemas.
type DeleteWebhookResult struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

type TestWebhookResult struct {
	OK         bool   `json:"ok"`
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
}

// Create subscribes a webhook endpoint. The uniqueness key is
// (workspace, url): a retry with the same url returns the existing
// endpoint with its events untouched, rather than creating a duplicate —
// so this is safe to call again without an idempotency key (the API
// doesn't document one for this endpoint).
//
// Secret (whsec_...) is present on the response only when this call
// actually created the endpoint — store it immediately; it is not shown
// again until RotateSecret.
func (w *Webhooks) Create(ctx context.Context, params CreateWebhookRequest, opts ...RequestOption) (*WebhookEndpoint, error) {
	endpoint, _, err := request[WebhookEndpoint](ctx, w.client, requestSpec{
		Method:   http.MethodPost,
		Path:     "/webhooks",
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &endpoint, nil
}

// List lists webhook endpoints. Not paginated by the API — up to 20 per workspace.
func (w *Webhooks) List(ctx context.Context, opts ...RequestOption) ([]WebhookEndpoint, error) {
	resp, _, err := request[ListResponse[WebhookEndpoint]](ctx, w.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/webhooks",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Update changes a webhook endpoint's url, events, status or description.
func (w *Webhooks) Update(ctx context.Context, id string, params UpdateWebhookRequest, opts ...RequestOption) (*WebhookEndpoint, error) {
	endpoint, _, err := request[WebhookEndpoint](ctx, w.client, requestSpec{
		Method:   http.MethodPatch,
		Path:     "/webhooks/" + url.PathEscape(id),
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &endpoint, nil
}

// Delete unsubscribes a webhook endpoint. Idempotent: deleting an
// already-gone id still answers 200.
func (w *Webhooks) Delete(ctx context.Context, id string, opts ...RequestOption) (*DeleteWebhookResult, error) {
	result, _, err := request[DeleteWebhookResult](ctx, w.client, requestSpec{
		Method:  http.MethodDelete,
		Path:    "/webhooks/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// RotateSecret issues a new signing secret; the old one keeps signing for
// 24 hours. Returns the new secret once — store it immediately.
func (w *Webhooks) RotateSecret(ctx context.Context, id string, opts ...RequestOption) (*WebhookEndpoint, error) {
	endpoint, _, err := request[WebhookEndpoint](ctx, w.client, requestSpec{
		Method:  http.MethodPost,
		Path:    "/webhooks/" + url.PathEscape(id) + "/rotate-secret",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &endpoint, nil
}

// Test sends a sample ping event now, outside the queue. Check result.OK,
// not just the error return — the API answers 200 regardless of what the
// endpoint itself returned.
func (w *Webhooks) Test(ctx context.Context, id string, opts ...RequestOption) (*TestWebhookResult, error) {
	result, _, err := request[TestWebhookResult](ctx, w.client, requestSpec{
		Method:  http.MethodPost,
		Path:    "/webhooks/" + url.PathEscape(id) + "/test",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// WebhookDeliveries is the /v1/webhooks/{id}/deliveries resource.
type WebhookDeliveries struct {
	client *Client
}

// List returns a webhook endpoint's delivery log. Kept 14 days.
func (d *WebhookDeliveries) List(ctx context.Context, webhookID string, params CursorParams, opts ...RequestOption) (*Page[WebhookDelivery], error) {
	q := url.Values{}
	setQueryInt(q, "limit", params.Limit)
	setQueryString(q, "starting_after", derefString(params.StartingAfter))
	return paginate[WebhookDelivery](ctx, d.client, "/webhooks/"+url.PathEscape(webhookID)+"/deliveries", q, applyRequestOptions(opts))
}

// Redeliver sends the same event again, as a new delivery.
func (d *WebhookDeliveries) Redeliver(ctx context.Context, webhookID, deliveryID string, opts ...RequestOption) (*WebhookDelivery, error) {
	delivery, _, err := request[WebhookDelivery](ctx, d.client, requestSpec{
		Method:  http.MethodPost,
		Path:    "/webhooks/" + url.PathEscape(webhookID) + "/deliveries/" + url.PathEscape(deliveryID) + "/redeliver",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &delivery, nil
}
