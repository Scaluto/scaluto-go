package scaluto

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
)

// MaxAssetUploadBytes is the upload limit the API itself enforces; a larger
// file is rejected with a 413 *Error (CodePayloadTooLarge).
const MaxAssetUploadBytes = 10 * 1024 * 1024

// Assets is the /v1/assets resource: images uploaded once and reused across
// renders via asset://<id> in a render's modifications.
type Assets struct {
	client *Client
}

// ListAssetsParams are the query parameters for Assets.List.
type ListAssetsParams struct {
	CursorParams
	ExternalID string
}

func (p ListAssetsParams) toQuery() url.Values {
	q := url.Values{}
	setQueryInt(q, "limit", p.Limit)
	setQueryString(q, "starting_after", derefString(p.StartingAfter))
	setQueryString(q, "external_id", p.ExternalID)
	return q
}

// CreateAssetParams uploads an image asset as multipart/form-data.
type CreateAssetParams struct {
	// File is the asset's bytes. Required. Buffered fully in memory before
	// sending — the API caps uploads at MaxAssetUploadBytes, so holding one
	// upload in memory at a time is bounded and deliberate.
	File io.Reader
	// Filename is the upload's file name. Required.
	Filename string
	// ContentType defaults to Go's multipart.Writer default (application/octet-stream) when empty.
	ContentType string
	// Metadata is a JSON object of string values, sent as a form field.
	Metadata   map[string]string
	ExternalID string
}

// Create uploads an image asset. 413 (CodePayloadTooLarge) beyond the 10 MB limit.
//
// Supports WithIdempotencyKey.
func (a *Assets) Create(ctx context.Context, params CreateAssetParams, opts ...RequestOption) (*Asset, error) {
	if params.File == nil {
		return nil, fmt.Errorf("scaluto: CreateAssetParams.File is required")
	}
	if params.Filename == "" {
		return nil, fmt.Errorf("scaluto: CreateAssetParams.Filename is required")
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	var fileWriter io.Writer
	var err error
	if params.ContentType != "" {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, params.Filename))
		header.Set("Content-Type", params.ContentType)
		fileWriter, err = mw.CreatePart(header)
	} else {
		fileWriter, err = mw.CreateFormFile("file", params.Filename)
	}
	if err != nil {
		return nil, fmt.Errorf("scaluto: building upload: %w", err)
	}

	written, err := io.Copy(fileWriter, io.LimitReader(params.File, MaxAssetUploadBytes+1))
	if err != nil {
		return nil, fmt.Errorf("scaluto: reading file: %w", err)
	}
	if written > MaxAssetUploadBytes {
		return nil, fmt.Errorf("scaluto: upload is larger than the %d byte limit", MaxAssetUploadBytes)
	}

	if len(params.Metadata) > 0 {
		metaJSON, err := json.Marshal(params.Metadata)
		if err != nil {
			return nil, fmt.Errorf("scaluto: encoding metadata: %w", err)
		}
		if err := mw.WriteField("metadata", string(metaJSON)); err != nil {
			return nil, fmt.Errorf("scaluto: building upload: %w", err)
		}
	}
	if params.ExternalID != "" {
		if err := mw.WriteField("external_id", params.ExternalID); err != nil {
			return nil, fmt.Errorf("scaluto: building upload: %w", err)
		}
	}
	if err := mw.Close(); err != nil {
		return nil, fmt.Errorf("scaluto: building upload: %w", err)
	}

	asset, _, err := request[Asset](ctx, a.client, requestSpec{
		Method:         http.MethodPost,
		Path:           "/assets",
		RawBody:        buf.Bytes(),
		RawContentType: mw.FormDataContentType(),
		Options:        applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

// Get retrieves an asset, with a freshly presigned url (it changes on
// every call; don't cache it past the request).
func (a *Assets) Get(ctx context.Context, id string, opts ...RequestOption) (*Asset, error) {
	asset, _, err := request[Asset](ctx, a.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/assets/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

// Delete deletes an asset.
func (a *Assets) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	_, _, err := a.client.doRaw(ctx, requestSpec{
		Method:  http.MethodDelete,
		Path:    "/assets/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	return err
}

// List lists assets.
func (a *Assets) List(ctx context.Context, params ListAssetsParams, opts ...RequestOption) (*Page[Asset], error) {
	return paginate[Asset](ctx, a.client, "/assets", params.toQuery(), applyRequestOptions(opts))
}
