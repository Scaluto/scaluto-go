package scaluto

import (
	"context"
	"net/http"
	"testing"
)

func TestAccount_MePlanUsageLedgerMembersAuditLog(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"account","workspace":{"id":"ws_1","name":"Acme"},"key":{"id":"key_1","name":"k","created_at":"2026-01-01T00:00:00Z"},"scopes":["renders:write"],"plan":"growth","credits_remaining":10,"credits_renew_at":"2026-01-01T00:00:00Z"}`),
			jsonResponse(200, `{"object":"plan","id":"plan_growth","name":"Growth","monthly_credits":1000,"credits_remaining":500,"renews_at":"2026-02-01T00:00:00Z","paid_through":null}`),
			jsonResponse(200, `{"object":"list","data":[{"day":"2026-01-01","images":3,"credits":3}],"has_more":false,"next_cursor":null}`),
			jsonResponse(200, `{"object":"list","data":[{"id":"ledg_1","object":"credit_ledger_entry","delta":-1,"pool":"grant","reason":"render","ref_type":"render","ref_id":"rnd_1","created_at":"2026-01-01T00:00:00Z"}],"has_more":false,"next_cursor":null}`),
			jsonResponse(200, `{"object":"list","data":[{"id":"mem_1","object":"member","email":"a@example.com","role":"admin","status":"active","joined_at":"2026-01-01T00:00:00Z"}],"has_more":false,"next_cursor":null}`),
			jsonResponse(200, `{"object":"list","data":[{"id":"aud_1","object":"audit_event","actor_id":"u_1","api_key_id":"key_1","action":"template.updated","target_type":"template","target_id":"tpl_1","created_at":"2026-01-01T00:00:00Z"}],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	if me, err := c.Account.Me(ctx); err != nil || me.Workspace.ID != "ws_1" {
		t.Fatalf("Me: %+v, %v", me, err)
	}
	if plan, err := c.Account.GetPlan(ctx); err != nil || plan.Name != "Growth" {
		t.Fatalf("GetPlan: %+v, %v", plan, err)
	}
	if usage, err := c.Account.GetUsage(ctx, GetUsageParams{From: "2026-01-01", To: "2026-01-31"}); err != nil || len(usage) != 1 {
		t.Fatalf("GetUsage: %+v, %v", usage, err)
	}
	if page, err := c.Account.GetCreditsLedger(ctx, CursorParams{}); err != nil || len(page.Data) != 1 {
		t.Fatalf("GetCreditsLedger: %+v, %v", page, err)
	}
	if page, err := c.Account.ListMembers(ctx, CursorParams{}); err != nil || len(page.Data) != 1 {
		t.Fatalf("ListMembers: %+v, %v", page, err)
	}
	if page, err := c.Account.ListAuditLog(ctx, CursorParams{}); err != nil || len(page.Data) != 1 {
		t.Fatalf("ListAuditLog: %+v, %v", page, err)
	}
}

func TestBulkJobs_FullLifecycle(t *testing.T) {
	bulkJSON := `{"id":"bulk_1","object":"bulk_job","template_id":"tpl_1","template_name":"t","file_name":"rows.csv","format":"png","width":1,"height":1,"total_records":2,"rendered_count":0,"failed_count":0,"status":"running","folder_id":null,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(201, bulkJSON),
			jsonResponse(200, bulkJSON),
			jsonResponse(200, bulkJSON),
			jsonResponse(200, `{"object":"list","data":[],"has_more":false,"next_cursor":null}`),
			jsonResponse(200, bulkJSON),
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	job, err := c.BulkJobs.Create(ctx, CreateBulkJobRequest{FileName: "rows.csv", CSV: "a,b\n1,2\n3,4\n"}, WithIdempotencyKey("bulk-1"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if job.ID != "bulk_1" {
		t.Fatalf("ID = %q", job.ID)
	}
	if _, err := c.BulkJobs.Get(ctx, "bulk_1"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	status := "stopped"
	if _, err := c.BulkJobs.Update(ctx, "bulk_1", UpdateBulkJobRequest{Status: status}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if _, err := c.BulkJobs.List(ctx, ListBulkJobsParams{}); err != nil {
		t.Fatalf("List: %v", err)
	}
	if _, err := c.BulkJobs.Complete(ctx, "bulk_1"); err != nil {
		t.Fatalf("Complete: %v", err)
	}
}

func TestBulkJobs_Delete(t *testing.T) {
	transport := &recordingTransport{responses: []func(*http.Request) (*http.Response, error){
		func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 204, Body: http.NoBody, Header: http.Header{}, Request: req}, nil
		},
	}}
	c := testClient(t, transport)
	if err := c.BulkJobs.Delete(context.Background(), "bulk_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestConnections_ListAndTest(t *testing.T) {
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"list","data":[{"id":"con_1","object":"connection","provider":"google","label":"My Google","account":"a@x.com","status":"connected","last_error":"","expires_at":null,"shared":false,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}],"has_more":false,"next_cursor":null}`),
			jsonResponse(200, `{"ok":true,"message":"all good"}`),
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	conns, err := c.Connections.List(ctx)
	if err != nil || len(conns) != 1 || conns[0].Provider != "google" {
		t.Fatalf("List: %+v, %v", conns, err)
	}
	result, err := c.Connections.Test(ctx, "con_1")
	if err != nil || !result.OK {
		t.Fatalf("Test: %+v, %v", result, err)
	}
}

func TestProjects_GetListAnalytics(t *testing.T) {
	projectJSON := `{"id":"prj_1","object":"project","name":"Marketing","folder_count":2,"image_count":10,"last_render_at":null,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, projectJSON),
			jsonResponse(200, `{"object":"list","data":[`+projectJSON+`],"has_more":false,"next_cursor":null}`),
			jsonResponse(200, `{"project":`+projectJSON+`,"since":"2026-01-01T00:00:00Z","until":"2026-01-31T00:00:00Z","days":30,"window":{},"all_time":{},"previous_window_images":5,"daily":[],"formats":[],"sources":[],"templates":[]}`),
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	if p, err := c.Projects.Get(ctx, "prj_1"); err != nil || p.Name != "Marketing" {
		t.Fatalf("Get: %+v, %v", p, err)
	}
	if page, err := c.Projects.List(ctx, ListProjectsParams{}); err != nil || len(page.Data) != 1 {
		t.Fatalf("List: %+v, %v", page, err)
	}
	days := 30
	if a, err := c.Projects.Analytics(ctx, "prj_1", ProjectAnalyticsParams{Days: &days}); err != nil || a.Days != 30 {
		t.Fatalf("Analytics: %+v, %v", a, err)
	}
	if got := transport.requests[2].URL.Query().Get("days"); got != "30" {
		t.Errorf("days query = %q", got)
	}
}

func TestFolders_GetAndList(t *testing.T) {
	folderJSON := `{"id":"fld_1","object":"folder","project_id":"prj_1","project_name":"p","name":"Q4","image_count":1,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, folderJSON),
			jsonResponse(200, `{"object":"list","data":[`+folderJSON+`],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	if f, err := c.Folders.Get(ctx, "fld_1"); err != nil || f.Name != "Q4" {
		t.Fatalf("Get: %+v, %v", f, err)
	}
	if page, err := c.Folders.List(ctx, ListFoldersParams{ProjectID: "prj_1"}); err != nil || len(page.Data) != 1 {
		t.Fatalf("List: %+v, %v", page, err)
	}
	if got := transport.lastRequest().URL.Query().Get("project_id"); got != "prj_1" {
		t.Errorf("project_id query = %q", got)
	}
}

func TestTemplates_FullLifecycleAndVersions(t *testing.T) {
	tplJSON := `{"id":"tpl_1","object":"template","name":"A","width":1,"height":1,"thumbnail_url":null,"metadata":{},"external_id":null,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`
	detailJSON := `{"id":"tpl_1","object":"template","name":"A","width":1,"height":1,"thumbnail_url":null,"metadata":{},"external_id":null,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z","elements":[{"name":"title","type":"text","label":"Title","default":null,"properties":["text"]}],"elements_known":true,"pages":[]}`
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(201, tplJSON),
			jsonResponse(200, detailJSON),
			jsonResponse(200, tplJSON),
			jsonResponse(200, `{"object":"list","data":[`+tplJSON+`],"has_more":false,"next_cursor":null}`),
			jsonResponse(201, tplJSON),
			jsonResponse(200, `{"name":"Draft","doc":{"k":"v"},"width":100,"height":100,"credits_used":1,"credits_remaining":99,"model":"gpt"}`),
			jsonResponse(200, `{"object":"list","data":[{"id":"tpv_1","object":"template_version","version":1,"status":"published","created_at":"2026-01-01T00:00:00Z","published_at":"2026-01-01T00:00:00Z"}],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	tpl, err := c.Templates.Create(ctx, CreateTemplateRequest{Name: "A", HTMLStructure: "<div></div>"}, WithIdempotencyKey("tpl-key"))
	if err != nil || tpl.ID != "tpl_1" {
		t.Fatalf("Create: %+v, %v", tpl, err)
	}
	detail, err := c.Templates.Get(ctx, "tpl_1")
	if err != nil || !detail.ElementsKnown || len(detail.Elements) != 1 {
		t.Fatalf("Get: %+v, %v", detail, err)
	}
	if _, err := c.Templates.Update(ctx, "tpl_1", UpdateTemplateRequest{Name: "A2"}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if page, err := c.Templates.List(ctx, ListTemplatesParams{Q: "A"}); err != nil || len(page.Data) != 1 {
		t.Fatalf("List: %+v, %v", page, err)
	}
	if _, err := c.Templates.Import(ctx, ImportTemplateRequest{Name: "B", HTMLStructure: "<div></div>"}); err != nil {
		t.Fatalf("Import: %v", err)
	}
	draft, err := c.Templates.Generate(ctx, GenerateTemplateRequest{Description: "a banner"})
	if err != nil || draft.Name != "Draft" {
		t.Fatalf("Generate: %+v, %v", draft, err)
	}
	versions, err := c.Templates.Versions.List(ctx, "tpl_1", CursorParams{})
	if err != nil || len(versions.Data) != 1 {
		t.Fatalf("Versions.List: %+v, %v", versions, err)
	}
}

func TestTemplates_Delete(t *testing.T) {
	transport := &recordingTransport{responses: []func(*http.Request) (*http.Response, error){
		func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 204, Body: http.NoBody, Header: http.Header{}, Request: req}, nil
		},
	}}
	c := testClient(t, transport)
	if err := c.Templates.Delete(context.Background(), "tpl_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}

func TestEvents_GetAndList(t *testing.T) {
	eventJSON := `{"id":"evt_1","object":"event","type":"render.completed","created_at":"2026-01-01T00:00:00Z","workspace_id":"ws_1","data":{"object":{"id":"rnd_1"}}}`
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, eventJSON),
			jsonResponse(200, `{"object":"list","data":[`+eventJSON+`],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	if e, err := c.Events.Get(ctx, "evt_1"); err != nil || e.Type != "render.completed" {
		t.Fatalf("Get: %+v, %v", e, err)
	}
	page, err := c.Events.List(ctx, ListEventsParams{Type: []string{"render.completed", "render.failed"}})
	if err != nil || len(page.Data) != 1 {
		t.Fatalf("List: %+v, %v", page, err)
	}
	if got := transport.lastRequest().URL.Query()["type"]; len(got) != 2 {
		t.Errorf("type query = %v", got)
	}
}

func TestFiles_Get(t *testing.T) {
	transport := &recordingTransport{responses: []func(*http.Request) (*http.Response, error){
		func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: 200,
				Body:       http.NoBody,
				Header:     http.Header{"Content-Type": []string{"image/png"}},
				Request:    req,
			}, nil
		},
	}}
	// http.NoBody has no bytes, but we still exercise the request path and header plumbing.
	c := testClient(t, transport)
	file, err := c.Files.Get(context.Background(), "rnd_1", "sig_abc")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if file.ContentType != "image/png" {
		t.Errorf("ContentType = %q", file.ContentType)
	}
	if transport.lastRequest().URL.Path != "/v1/files/rnd_1/sig_abc" {
		t.Errorf("path = %s", transport.lastRequest().URL.Path)
	}
}

func TestWorkflows_CreateGetUpdateDeleteRuns(t *testing.T) {
	wfJSON := `{"id":"wf_1","object":"workflow","name":"n","template_id":"tpl_1","template_name":"t","format":"png","width":1,"height":1,"trigger":"manual","enabled":true,"created_at":"2026-01-01T00:00:00Z"}`
	detailJSON := `{"id":"wf_1","object":"workflow","name":"n","template_id":"tpl_1","template_name":"t","format":"png","width":1,"height":1,"trigger":"manual","enabled":true,"created_at":"2026-01-01T00:00:00Z","inputs":[{"name":"player","type":"string","default":null}]}`
	runJSON := workflowRunJSON("run_1", "queued")
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(201, wfJSON),
			jsonResponse(200, detailJSON),
			jsonResponse(200, wfJSON),
			func(req *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 204, Body: http.NoBody, Header: http.Header{}, Request: req}, nil
			},
			jsonResponse(200, `{"object":"list","data":[]}`),
			jsonResponse(202, runJSON),
			jsonResponse(200, `{"object":"list","data":[`+runJSON+`],"has_more":false,"next_cursor":null}`),
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	wf, err := c.Workflows.Create(ctx, SaveWorkflowRequest{Name: "n", TemplateID: "tpl_1", Trigger: WorkflowTriggerManual})
	if err != nil || wf.ID != "wf_1" {
		t.Fatalf("Create: %+v, %v", wf, err)
	}
	detail, err := c.Workflows.Get(ctx, "wf_1")
	if err != nil || len(detail.Inputs) != 1 {
		t.Fatalf("Get: %+v, %v", detail, err)
	}
	if _, err := c.Workflows.Update(ctx, "wf_1", SaveWorkflowRequest{Name: "n2"}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := c.Workflows.Delete(ctx, "wf_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := c.Workflows.List(ctx, ListWorkflowsParams{}); err != nil {
		t.Fatalf("List: %v", err)
	}
	run, err := c.Workflows.Runs.Trigger(ctx, "wf_1", TriggerWorkflowRequest{})
	if err != nil || run.ID != "run_1" {
		t.Fatalf("Trigger: %+v, %v", run, err)
	}
	if page, err := c.Workflows.Runs.List(ctx, "wf_1", ListWorkflowRunsParams{}); err != nil || len(page.Data) != 1 {
		t.Fatalf("Runs.List: %+v, %v", page, err)
	}
}

func TestWebhooks_ListAndUpdate(t *testing.T) {
	epJSON := `{"id":"we_1","object":"webhook_endpoint","url":"https://x","events":["render.*"],"template_id":null,"description":"","status":"active","created_at":"2026-01-01T00:00:00Z"}`
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, `{"object":"list","data":[`+epJSON+`],"has_more":false,"next_cursor":null}`),
			jsonResponse(200, epJSON),
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	endpoints, err := c.Webhooks.List(ctx)
	if err != nil || len(endpoints) != 1 {
		t.Fatalf("List: %+v, %v", endpoints, err)
	}
	if _, err := c.Webhooks.Update(ctx, "we_1", UpdateWebhookRequest{Status: "disabled"}); err != nil {
		t.Fatalf("Update: %v", err)
	}
}

func TestAssets_GetAndDelete(t *testing.T) {
	assetJSON := `{"id":"ast_1","object":"asset","name":"logo.png","url":"https://x","content_type":"image/png","size_bytes":4,"metadata":{},"external_id":null,"created_at":"2026-01-01T00:00:00Z"}`
	transport := &recordingTransport{
		responses: []func(*http.Request) (*http.Response, error){
			jsonResponse(200, assetJSON),
			func(req *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 204, Body: http.NoBody, Header: http.Header{}, Request: req}, nil
			},
		},
	}
	c := testClient(t, transport)
	ctx := context.Background()

	if a, err := c.Assets.Get(ctx, "ast_1"); err != nil || a.ID != "ast_1" {
		t.Fatalf("Get: %+v, %v", a, err)
	}
	if err := c.Assets.Delete(ctx, "ast_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}
