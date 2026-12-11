package scaluto

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func documentJSON(id, status string) string {
	return `{"id":"` + id + `","object":"document_job","status":"` + status + `","pages":[],"outputs":{"pdf_url":null,"images":[]},"credits_used":0,"metadata":{},"external_id":null,"error":null,"created_at":"2026-01-01T00:00:00Z","completed_at":null}`
}

func TestDocuments_Create_RejectsMissingTemplateID(t *testing.T) {
	c := testClient(t, &recordingTransport{})
	_, err := c.Documents.Create(context.Background(), CreateDocumentRequest{Output: DocumentOutputRequest{Modes: []string{"pdf"}}})
	if err == nil {
		t.Fatal("expected an error for a missing template_id")
	}
}

func TestDocuments_CreateAndPoll(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(202, documentJSON("doc_1", "queued")),
			jsonResponse(200, documentJSON("doc_1", "running")),
			jsonResponse(200, documentJSON("doc_1", "succeeded")),
		},
	}
	c := testClient(t, transport)

	doc, err := c.Documents.CreateAndPoll(context.Background(), CreateDocumentRequest{
		TemplateID: 45,
		Output:     DocumentOutputRequest{Modes: []string{"pdf", "images"}},
	}, PollOptions{Interval: time.Millisecond})
	if err != nil {
		t.Fatalf("CreateAndPoll: %v", err)
	}
	if doc.Status != "succeeded" {
		t.Errorf("Status = %q", doc.Status)
	}
}

func TestDocuments_Retry(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, documentJSON("doc_1", "running")),
		},
	}
	c := testClient(t, transport)

	doc, err := c.Documents.Retry(context.Background(), "doc_1")
	if err != nil {
		t.Fatalf("Retry: %v", err)
	}
	if doc.ID != "doc_1" {
		t.Errorf("ID = %q", doc.ID)
	}
	if transport.lastRequest().URL.Path != "/v1/documents/doc_1/retry" {
		t.Errorf("path = %s", transport.lastRequest().URL.Path)
	}
}
