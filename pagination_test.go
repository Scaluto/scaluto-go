package scaluto

import (
	"context"
	"net/http"
	"testing"
)

func TestPagination_ManualNextPage(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"list","data":[{"id":"tpl_1","object":"template","name":"A","width":1,"height":1,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}],"has_more":true,"next_cursor":"cursor_1"}`),
			jsonResponse(200, `{"object":"list","data":[{"id":"tpl_2","object":"template","name":"B","width":1,"height":1,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)

	page1, err := c.Templates.List(context.Background(), ListTemplatesParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page1.Data) != 1 || page1.Data[0].ID != "tpl_1" {
		t.Fatalf("page1.Data = %+v", page1.Data)
	}
	if !page1.HasMore {
		t.Fatal("expected HasMore on page1")
	}
	if page1.NextCursor == nil || *page1.NextCursor != "cursor_1" {
		t.Fatalf("NextCursor = %v", page1.NextCursor)
	}

	page2, err := page1.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage: %v", err)
	}
	if len(page2.Data) != 1 || page2.Data[0].ID != "tpl_2" {
		t.Fatalf("page2.Data = %+v", page2.Data)
	}
	if page2.HasMore {
		t.Fatal("expected HasMore=false on page2")
	}

	page3, err := page2.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage on exhausted page: %v", err)
	}
	if page3 != nil {
		t.Fatalf("expected nil page once HasMore is false, got %+v", page3)
	}

	if transport.requestCount() != 2 {
		t.Fatalf("requestCount = %d, want 2", transport.requestCount())
	}
	secondReq := transport.requests[1]
	if got := secondReq.URL.Query().Get("starting_after"); got != "cursor_1" {
		t.Errorf("second request starting_after = %q", got)
	}
}

func TestPagination_CollectAll(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"list","data":[{"id":"ast_1","object":"asset","name":"a","url":"https://x","content_type":"image/png","size_bytes":1,"metadata":{},"external_id":null,"created_at":"2026-01-01T00:00:00Z"}],"has_more":true,"next_cursor":"c1"}`),
			jsonResponse(200, `{"object":"list","data":[{"id":"ast_2","object":"asset","name":"b","url":"https://y","content_type":"image/png","size_bytes":1,"metadata":{},"external_id":null,"created_at":"2026-01-01T00:00:00Z"}],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)

	first, err := c.Assets.List(context.Background(), ListAssetsParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	all, err := CollectAll(context.Background(), first)
	if err != nil {
		t.Fatalf("CollectAll: %v", err)
	}
	if len(all) != 2 || all[0].ID != "ast_1" || all[1].ID != "ast_2" {
		t.Fatalf("all = %+v", all)
	}
}

func TestPagination_QueryParametersSent(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"list","data":[],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)

	limit := 10
	_, err := c.Renders.List(context.Background(), ListRendersParams{
		CursorParams: CursorParams{Limit: &limit},
		Status:       "completed",
		ExternalID:   "order-1",
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	q := transport.lastRequest().URL.Query()
	if q.Get("limit") != "10" {
		t.Errorf("limit = %q", q.Get("limit"))
	}
	if q.Get("status") != "completed" {
		t.Errorf("status = %q", q.Get("status"))
	}
	if q.Get("external_id") != "order-1" {
		t.Errorf("external_id = %q", q.Get("external_id"))
	}
}

func TestPagination_UnpaginatedEndpointsReturnPlainSlices(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"list","data":[{"family":"Inter","category":"sans-serif"}],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)

	fonts, err := c.Fonts.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(fonts) != 1 || fonts[0].Family != "Inter" {
		t.Fatalf("fonts = %+v", fonts)
	}
}
