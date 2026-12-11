package scaluto

import (
	"bytes"
	"context"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

func TestAssets_Create_MultipartUpload(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(201, `{"id":"ast_1","object":"asset","name":"logo.png","url":"https://x/logo.png","content_type":"image/png","size_bytes":4,"metadata":{"team":"marketing"},"external_id":"brand-logo","created_at":"2026-01-01T00:00:00Z"}`),
		},
	}
	c := testClient(t, transport)

	asset, err := c.Assets.Create(context.Background(), CreateAssetParams{
		File:        bytes.NewReader([]byte("PNG!")),
		Filename:    "logo.png",
		ContentType: "image/png",
		Metadata:    map[string]string{"team": "marketing"},
		ExternalID:  "brand-logo",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if asset.ID != "ast_1" {
		t.Errorf("ID = %q", asset.ID)
	}

	req := transport.lastRequest()
	contentType := req.Header.Get("Content-Type")
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		t.Fatalf("parsing Content-Type %q: %v", contentType, err)
	}
	if mediaType != "multipart/form-data" {
		t.Fatalf("mediaType = %q", mediaType)
	}

	body := transport.bodies[0]
	mr := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	form, err := mr.ReadForm(1 << 20)
	if err != nil {
		t.Fatalf("ReadForm: %v", err)
	}

	fileHeaders := form.File["file"]
	if len(fileHeaders) != 1 {
		t.Fatalf("expected one file part, got %d", len(fileHeaders))
	}
	if fileHeaders[0].Filename != "logo.png" {
		t.Errorf("filename = %q", fileHeaders[0].Filename)
	}
	f, err := fileHeaders[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var buf bytes.Buffer
	buf.ReadFrom(f)
	if buf.String() != "PNG!" {
		t.Errorf("file contents = %q", buf.String())
	}

	if got := form.Value["external_id"]; len(got) != 1 || got[0] != "brand-logo" {
		t.Errorf("external_id field = %v", got)
	}
	if got := form.Value["metadata"]; len(got) != 1 || !strings.Contains(got[0], `"team":"marketing"`) {
		t.Errorf("metadata field = %v", got)
	}
}

func TestAssets_Create_RequiresFileAndFilename(t *testing.T) {
	c := testClient(t, &recordingTransport{})

	if _, err := c.Assets.Create(context.Background(), CreateAssetParams{Filename: "x.png"}); err == nil {
		t.Error("expected an error when File is nil")
	}
	if _, err := c.Assets.Create(context.Background(), CreateAssetParams{File: bytes.NewReader([]byte("x"))}); err == nil {
		t.Error("expected an error when Filename is empty")
	}
}

func TestAssets_Create_RejectsOversizedUpload(t *testing.T) {
	c := testClient(t, &recordingTransport{})

	oversized := bytes.NewReader(make([]byte, MaxAssetUploadBytes+1))
	_, err := c.Assets.Create(context.Background(), CreateAssetParams{File: oversized, Filename: "big.png"})
	if err == nil {
		t.Fatal("expected an error for an upload over the 10 MB limit")
	}
}

func TestAssets_Create_PayloadTooLargeFromServer(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(413, `{"error":{"code":"payload_too_large","message":"too big"}}`),
		},
	}
	c := testClient(t, transport)

	_, err := c.Assets.Create(context.Background(), CreateAssetParams{File: bytes.NewReader([]byte("x")), Filename: "x.png"})
	if !IsPayloadTooLargeError(err) {
		t.Fatalf("expected a payload_too_large error, got %v", err)
	}
}
