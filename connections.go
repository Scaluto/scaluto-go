package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// Connections is the /v1/connections resource: third-party accounts
// (Google, LinkedIn, ...) a workflow can deliver through. Read and test
// only — creating, updating or deleting a connection needs a browser to
// complete its OAuth flow, so that stays app-only.
type Connections struct {
	client *Client
}

// ConnectionTestResult is the response of POST /v1/connections/{id}/test.
// Check OK — the HTTP status is 200 either way. Defined here, not in
// types_generated.go: it's an inline response body on a path operation,
// not a named entry under components.schemas.
type ConnectionTestResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// List lists connections. Not paginated by the API — this returns every
// connection directly.
func (c *Connections) List(ctx context.Context, opts ...RequestOption) ([]Connection, error) {
	resp, _, err := request[ListResponse[Connection]](ctx, c.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/connections",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// Test tests a connection against its service. Check result.OK, not just
// the error return — the API answers 200 either way.
func (c *Connections) Test(ctx context.Context, id string, opts ...RequestOption) (*ConnectionTestResult, error) {
	result, _, err := request[ConnectionTestResult](ctx, c.client, requestSpec{
		Method:  http.MethodPost,
		Path:    "/connections/" + url.PathEscape(id) + "/test",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}
