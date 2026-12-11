package scaluto

import (
	"context"
	"net/http"
)

// Fonts is the /v1/fonts resource.
type Fonts struct {
	client *Client
}

// List lists every font family a template's font_family modification may
// use. Not paginated by the API — this returns every font directly. No parameters.
func (f *Fonts) List(ctx context.Context, opts ...RequestOption) ([]Font, error) {
	resp, _, err := request[ListResponse[Font]](ctx, f.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/fonts",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}
