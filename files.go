package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// Files is the /v1/files/{id}/{signature} resource: the signed link a
// render's url field already points at.
type Files struct {
	client *Client
}

// RenderFile is the raw bytes of a rendered image, plus its content type.
type RenderFile struct {
	Data        []byte
	ContentType string
}

// Get fetches the bytes behind a render's signed url. This endpoint needs
// no API key — it's the public link render.URL already points at. Most
// integrations never call this directly and just use render.URL as-is (in
// an <img> tag, stored, emailed); reach for this only when you need the
// bytes themselves, e.g. to re-upload them elsewhere.
func (f *Files) Get(ctx context.Context, id, signature string, opts ...RequestOption) (*RenderFile, error) {
	data, resp, err := f.client.doRaw(ctx, requestSpec{
		Method:  http.MethodGet,
		Path:    "/files/" + url.PathEscape(id) + "/" + url.PathEscape(signature),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	contentType := ""
	if resp != nil {
		contentType = resp.Header.Get("Content-Type")
	}
	return &RenderFile{Data: data, ContentType: contentType}, nil
}
