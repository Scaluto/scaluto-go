// Code generated — DO NOT EDIT.
//
// Generated from openapi/openapi.json by scripts/generate-types.go; run
// `go generate ./...` or `go run ./scripts/generate-types.go` to regenerate.
//
// This file contains only the request/response shapes defined by the
// OpenAPI spec's components.schemas — the wire format. It never contains
// hand-written logic: that lives in the resource files (renders.go,
// templates.go, ...) and the core transport (client.go, http.go,
// pagination.go, polling.go). If a field is missing or wrong, fix
// openapi/openapi.json upstream and regenerate; don't hand-edit this file.

package scaluto

import "time"

// Metadata is up to 20 string keys (≤40 characters), string values (≤500
// characters), attached to a render, template or asset. Never interpreted
// by Scaluto.
type Metadata map[string]string

// ErrorObject is the body of every non-2xx response, per docs/api.md#errors.
type ErrorObject struct {
	// Code is the stable error code to branch on, e.g. "not_found". New codes
	// may be added within /v1; treat one you don't recognize as the generic
	// failure its HTTP status describes.
	Code      string  `json:"code"`
	Message   string  `json:"message"`
	Param     *string `json:"param,omitempty"`
	RequestID *string `json:"request_id,omitempty"`
}

// ErrorResponse wraps ErrorObject as every error body does: {"error": {...}}.
type ErrorResponse struct {
	Error ErrorObject `json:"error"`
}

// ListResponse is the envelope every paginated list endpoint returns.
type ListResponse[T any] struct {
	Object     string  `json:"object"`
	Data       []T     `json:"data"`
	HasMore    bool    `json:"has_more"`
	NextCursor *string `json:"next_cursor"`
}

// -- Account -----------------------------------------------------------

type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type MeKey struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Me is the response of GET /v1/me: who's calling, and in which workspace.
// Exactly one of Key/Scopes (an API-key caller) or Permissions (a session
// caller) is populated — never both, never neither.
type Me struct {
	Object           string    `json:"object"`
	Workspace        Workspace `json:"workspace"`
	Key              *MeKey    `json:"key"`
	Scopes           []string  `json:"scopes"`
	Permissions      []string  `json:"permissions"`
	Plan             string    `json:"plan"`
	CreditsRemaining int       `json:"credits_remaining"`
	CreditsRenewAt   time.Time `json:"credits_renew_at"`
}

type Plan struct {
	Object           string     `json:"object"`
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	MonthlyCredits   int        `json:"monthly_credits"`
	CreditsRemaining int        `json:"credits_remaining"`
	RenewsAt         time.Time  `json:"renews_at"`
	PaidThrough      *time.Time `json:"paid_through"`
}

type UsageDay struct {
	Day     string `json:"day"`
	Images  int    `json:"images"`
	Credits int    `json:"credits"`
}

type LedgerEntry struct {
	ID        string    `json:"id"`
	Object    string    `json:"object"`
	Delta     int       `json:"delta"`
	Pool      string    `json:"pool"` // grant, topup, overage
	Reason    string    `json:"reason"`
	RefType   string    `json:"ref_type"`
	RefID     string    `json:"ref_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Member struct {
	ID       string    `json:"id"`
	Object   string    `json:"object"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	Status   string    `json:"status"`
	JoinedAt time.Time `json:"joined_at"`
}

type AuditEvent struct {
	ID         string    `json:"id"`
	Object     string    `json:"object"`
	ActorID    string    `json:"actor_id"`
	APIKeyID   string    `json:"api_key_id"`
	Action     string    `json:"action"`
	TargetType string    `json:"target_type"`
	TargetID   string    `json:"target_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// -- Renders -------------------------------------------------------------

type RenderOutput struct {
	Format     string  `json:"format"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	Mode       string  `json:"mode"` // sync, async
	WebhookURL *string `json:"webhook_url"`
}

// RenderOutputOptions is the optional output configuration accepted on
// CreateRenderRequest and CreateDocumentRequest — every field is optional.
type RenderOutputOptions struct {
	// Format is one of "png" (default), "jpeg"/"jpg", "webp", "gif" or "pdf".
	Format string `json:"format,omitempty"`
	// Mode is "sync" or "async". Stills/PDFs default to sync; gif defaults to async.
	Mode string `json:"mode,omitempty"`
	// WebhookURL receives the finished render when set. Needs async.
	WebhookURL *string `json:"webhook_url,omitempty"`
}

type RenderErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Render is returned by every render endpoint and the render webhook.
type Render struct {
	ID                   string             `json:"id"`
	Object               string             `json:"object"`
	Status               string             `json:"status"` // processing, completed, failed
	Output               RenderOutput       `json:"output"`
	URL                  *string            `json:"url"`
	ExpiresAt            *time.Time         `json:"expires_at"`
	CreditsUsed          int                `json:"credits_used"`
	CreditsRemaining     *int               `json:"credits_remaining"`
	IgnoredModifications []string           `json:"ignored_modifications"`
	Error                *RenderErrorDetail `json:"error"`
	Metadata             Metadata           `json:"metadata"`
	ExternalID           *string            `json:"external_id"`
	CreatedAt            time.Time          `json:"created_at"`
	CompletedAt          *time.Time         `json:"completed_at"`
}

// CreateRenderRequest is the body of POST /v1/renders.
type CreateRenderRequest struct {
	// TemplateID is the template's number (e.g. 12, shown in the editor's API
	// tab) or its raw UUID — NOT the tpl_... id GET /v1/templates returns.
	// Accepts an int, int64 or string; anything else is rejected before the
	// request is sent.
	TemplateID any `json:"template_id"`
	// Modifications is keyed by element name (the parameter_id); each value is
	// an object of properties such as text, image_url, color, font_size,
	// font_family, href. Unknown names/properties are not an error — see
	// Render.IgnoredModifications.
	Modifications map[string]any       `json:"modifications,omitempty"`
	Output        *RenderOutputOptions `json:"output,omitempty"`
	Metadata      Metadata             `json:"metadata,omitempty"`
	ExternalID    string               `json:"external_id,omitempty"`
	// ForceRegenerate skips the shared render cache and always renders fresh.
	ForceRegenerate bool `json:"force_regenerate,omitempty"`
}

// -- Documents -------------------------------------------------------------

type DocumentPage struct {
	ID       string  `json:"id"`
	Position int     `json:"position"`
	Status   string  `json:"status"` // queued, running, succeeded, failed
	ImageURL *string `json:"image_url"`
	Error    *string `json:"error"`
}

type DocumentOutputs struct {
	PDFURL *string  `json:"pdf_url"`
	Images []string `json:"images"`
}

// Document is a multi-page template rendered as an async document job.
type Document struct {
	ID          string             `json:"id"`
	Object      string             `json:"object"`
	Status      string             `json:"status"` // queued, running, partial, succeeded, failed
	Pages       []DocumentPage     `json:"pages"`
	Outputs     DocumentOutputs    `json:"outputs"`
	CreditsUsed int                `json:"credits_used"`
	Metadata    Metadata           `json:"metadata"`
	ExternalID  *string            `json:"external_id"`
	Error       *RenderErrorDetail `json:"error"`
	CreatedAt   time.Time          `json:"created_at"`
	CompletedAt *time.Time         `json:"completed_at"`
}

// DocumentVariables supplies values merged into every page's render
// (Global), with optional per-page overrides keyed by page id (Pages).
type DocumentVariables struct {
	Global map[string]any            `json:"global,omitempty"`
	Pages  map[string]map[string]any `json:"pages,omitempty"`
}

// DocumentOutputRequest picks which format(s) a document job produces.
type DocumentOutputRequest struct {
	// Modes is one or both of "images", "pdf".
	Modes []string `json:"modes"`
}

// CreateDocumentRequest is the body of POST /v1/documents. Always async.
type CreateDocumentRequest struct {
	// TemplateID is the template's number or id (same rules as CreateRenderRequest.TemplateID).
	TemplateID any `json:"template_id"`
	// Pages is a list of page ids (pg_...) to render. Omit, or send an empty
	// slice, to render every visible page.
	Pages      []string              `json:"pages,omitempty"`
	Variables  *DocumentVariables    `json:"variables,omitempty"`
	Output     DocumentOutputRequest `json:"output"`
	WebhookURL string                `json:"webhook_url,omitempty"`
	Metadata   Metadata              `json:"metadata,omitempty"`
	ExternalID string                `json:"external_id,omitempty"`
}

// -- Templates -------------------------------------------------------------

type Element struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"` // text, image, unknown
	Label      string   `json:"label"`
	Default    *string  `json:"default"`
	Properties []string `json:"properties"`
}

type Template struct {
	ID           string    `json:"id"`
	Object       string    `json:"object"`
	Name         string    `json:"name"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	ThumbnailURL *string   `json:"thumbnail_url"`
	Metadata     Metadata  `json:"metadata"`
	ExternalID   *string   `json:"external_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TemplatePage is one page of a template's document (position 0 included).
// Named TemplatePage, not Page, to avoid colliding with the generic
// pagination.Page[T] type this SDK also exports.
type TemplatePage struct {
	ID       string  `json:"id"`
	Position int     `json:"position"`
	Name     *string `json:"name"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Visible  bool    `json:"visible"`
}

// TemplateDetail is GET /v1/templates/{id}: the template plus its elements
// (page 0 only — the single-page render path only ever sees that page) and
// its full page list.
type TemplateDetail struct {
	Template
	Elements      []Element      `json:"elements"`
	ElementsKnown bool           `json:"elements_known"`
	Pages         []TemplatePage `json:"pages"`
}

// PageInput is one page of a create/update request. Position is never sent:
// a save sends every page it wants the template to have, in order, and
// that order becomes each page's position.
type PageInput struct {
	Name          string         `json:"name,omitempty"`
	Width         int            `json:"width,omitempty"`
	Height        int            `json:"height,omitempty"`
	Schema        map[string]any `json:"schema,omitempty"`
	HTMLStructure string         `json:"html_structure,omitempty"`
	Visible       *bool          `json:"visible,omitempty"`
}

// CreateTemplateRequest is the body of POST /v1/templates. Pages, when
// non-empty, replaces HTMLStructure/Schema as the page source: a client
// that sends both is saving a multi-page document and Pages wins.
type CreateTemplateRequest struct {
	Name             string         `json:"name"`
	HTMLStructure    string         `json:"html_structure,omitempty"`
	Schema           map[string]any `json:"schema,omitempty"`
	Pages            []PageInput    `json:"pages,omitempty"`
	DefaultVariables map[string]any `json:"default_variables,omitempty"`
	GlobalVariables  map[string]any `json:"global_variables,omitempty"`
	Metadata         Metadata       `json:"metadata,omitempty"`
	ExternalID       string         `json:"external_id,omitempty"`
}

// UpdateTemplateRequest is the body of PATCH /v1/templates/{id}. Omitted
// fields are left unchanged.
type UpdateTemplateRequest struct {
	Name             string         `json:"name,omitempty"`
	HTMLStructure    string         `json:"html_structure,omitempty"`
	Schema           map[string]any `json:"schema,omitempty"`
	Pages            []PageInput    `json:"pages,omitempty"`
	DefaultVariables map[string]any `json:"default_variables,omitempty"`
	GlobalVariables  map[string]any `json:"global_variables,omitempty"`
	Tags             []string       `json:"tags,omitempty"`
	Metadata         Metadata       `json:"metadata,omitempty"`
	ExternalID       *string        `json:"external_id,omitempty"`
}

// ImportTemplateRequest is the body of POST /v1/templates/import.
type ImportTemplateRequest struct {
	Name          string   `json:"name"`
	HTMLStructure string   `json:"html_structure"`
	Width         int      `json:"width,omitempty"`
	Height        int      `json:"height,omitempty"`
	Metadata      Metadata `json:"metadata,omitempty"`
	ExternalID    string   `json:"external_id,omitempty"`
}

// GenerateTemplateRequest is the body of POST /v1/templates/generate.
type GenerateTemplateRequest struct {
	Description string `json:"description"`
	Width       int    `json:"width,omitempty"`
	Height      int    `json:"height,omitempty"`
}

// TemplateDraft is the response of POST /v1/templates/generate. It has no
// id: nothing is created until Doc is POSTed to /v1/templates (e.g. as
// CreateTemplateRequest.Schema).
type TemplateDraft struct {
	Name             string         `json:"name"`
	Doc              map[string]any `json:"doc"`
	Width            int            `json:"width"`
	Height           int            `json:"height"`
	CreditsUsed      int            `json:"credits_used"`
	CreditsRemaining int            `json:"credits_remaining"`
	Model            string         `json:"model"`
}

type TemplateVersion struct {
	ID          string     `json:"id"`
	Object      string     `json:"object"`
	Version     int        `json:"version"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	PublishedAt *time.Time `json:"published_at"`
}

// -- Assets ------------------------------------------------------------

type Asset struct {
	ID          string    `json:"id"`
	Object      string    `json:"object"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	ContentType string    `json:"content_type"`
	SizeBytes   int64     `json:"size_bytes"`
	Metadata    Metadata  `json:"metadata"`
	ExternalID  *string   `json:"external_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// -- Workflows -------------------------------------------------------------

// WorkflowTrigger is one of the WorkflowTrigger* constants.
type WorkflowTrigger string

const (
	WorkflowTriggerSchedule WorkflowTrigger = "schedule"
	WorkflowTriggerWebhook  WorkflowTrigger = "webhook"
	WorkflowTriggerManual   WorkflowTrigger = "manual"
)

type Workflow struct {
	ID           string          `json:"id"`
	Object       string          `json:"object"`
	Name         string          `json:"name"`
	TemplateID   string          `json:"template_id"`
	TemplateName string          `json:"template_name"`
	Format       string          `json:"format"`
	Width        int             `json:"width"`
	Height       int             `json:"height"`
	Trigger      WorkflowTrigger `json:"trigger"`
	Enabled      bool            `json:"enabled"`
	CreatedAt    time.Time       `json:"created_at"`
}

type WorkflowInput struct {
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Default *string `json:"default"`
}

// WorkflowDetail is GET /v1/workflows/{id}: the workflow plus its inputs.
type WorkflowDetail struct {
	Workflow
	Inputs []WorkflowInput `json:"inputs"`
}

// SaveWorkflowRequest is the body of POST /v1/workflows and PATCH
// /v1/workflows/{id} (partial: omitted fields are left unchanged on PATCH).
// Deliberately narrower than the app's own save: one webhook destination,
// no spreadsheet source.
type SaveWorkflowRequest struct {
	Name       string          `json:"name,omitempty"`
	TemplateID string          `json:"template_id,omitempty"`
	Format     string          `json:"format,omitempty"`
	Width      int             `json:"width,omitempty"`
	Height     int             `json:"height,omitempty"`
	Variables  map[string]any  `json:"variables,omitempty"`
	Trigger    WorkflowTrigger `json:"trigger,omitempty"`
	Schedule   map[string]any  `json:"schedule,omitempty"`
	Timezone   string          `json:"timezone,omitempty"`
	// DestinationWebhookURL replaces the destination entirely when set. Omit
	// to leave the stored destination as it is.
	DestinationWebhookURL string            `json:"destination_webhook_url,omitempty"`
	DestinationHeaders    map[string]string `json:"destination_headers,omitempty"`
	// DestinationSecret: empty/omitted keeps the stored secret, "-" removes
	// it, anything else replaces it.
	DestinationSecret  string `json:"destination_secret,omitempty"`
	Enabled            *bool  `json:"enabled,omitempty"`
	HoldForApproval    *bool  `json:"hold_for_approval,omitempty"`
	RotateTriggerToken bool   `json:"rotate_trigger_token,omitempty"`
}

type WorkflowRun struct {
	ID          string     `json:"id"`
	Object      string     `json:"object"`
	WorkflowID  string     `json:"workflow_id"`
	Status      string     `json:"status"` // queued, running, delivering, succeeded, partial, failed, skipped
	FiredBy     string     `json:"fired_by"`
	RenderID    *string    `json:"render_id"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at"`
	Error       *string    `json:"error"`
}

// -- Bulk jobs -------------------------------------------------------------

type BulkJob struct {
	ID            string    `json:"id"`
	Object        string    `json:"object"`
	TemplateID    *string   `json:"template_id"`
	TemplateName  string    `json:"template_name"`
	FileName      string    `json:"file_name"`
	Format        string    `json:"format"`
	Width         int       `json:"width"`
	Height        int       `json:"height"`
	TotalRecords  int       `json:"total_records"`
	RenderedCount int       `json:"rendered_count"`
	FailedCount   int       `json:"failed_count"`
	Status        string    `json:"status"` // awaiting_approval, rejected, cancelled, running, stopped, complete
	FolderID      *string   `json:"folder_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CreateBulkJobRequest is the body of POST /v1/bulk-jobs. 1-500 data rows.
type CreateBulkJobRequest struct {
	// TemplateID is the template's tpl_... id. Leave empty for an inline design.
	TemplateID string `json:"template_id,omitempty"`
	FileName   string `json:"file_name"`
	Format     string `json:"format,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	// CSV is the whole spreadsheet as CSV text.
	CSV      string `json:"csv"`
	FolderID string `json:"folder_id,omitempty"`
}

// -- Connections -------------------------------------------------------------

type Connection struct {
	ID        string     `json:"id"`
	Object    string     `json:"object"`
	Provider  string     `json:"provider"`
	Label     string     `json:"label"`
	Account   string     `json:"account"`
	Status    string     `json:"status"`
	LastError string     `json:"last_error"`
	ExpiresAt *time.Time `json:"expires_at"`
	Shared    bool       `json:"shared"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// -- Projects and folders -------------------------------------------------------------

type Project struct {
	ID           string     `json:"id"`
	Object       string     `json:"object"`
	Name         string     `json:"name"`
	FolderCount  int        `json:"folder_count"`
	ImageCount   int        `json:"image_count"`
	LastRenderAt *time.Time `json:"last_render_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type ProjectAnalyticsTemplate struct {
	TemplateID string `json:"template_id"`
	Name       string `json:"name"`
	Images     int    `json:"images"`
}

// ProjectAnalytics is the response of GET /v1/projects/{id}/analytics.
// Window/all_time/daily/formats/sources are intentionally loosely typed
// (map[string]any / []map[string]any) — the spec defines them only as
// generic objects.
type ProjectAnalytics struct {
	Project              Project                    `json:"project"`
	Since                time.Time                  `json:"since"`
	Until                time.Time                  `json:"until"`
	Days                 int                        `json:"days"`
	Window               map[string]any             `json:"window"`
	AllTime              map[string]any             `json:"all_time"`
	PreviousWindowImages int                        `json:"previous_window_images"`
	Daily                []map[string]any           `json:"daily"`
	Formats              []map[string]any           `json:"formats"`
	Sources              []map[string]any           `json:"sources"`
	Templates            []ProjectAnalyticsTemplate `json:"templates"`
}

type Folder struct {
	ID          string    `json:"id"`
	Object      string    `json:"object"`
	ProjectID   string    `json:"project_id"`
	ProjectName string    `json:"project_name"`
	Name        string    `json:"name"`
	ImageCount  int       `json:"image_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// -- Fonts -------------------------------------------------------------

type Font struct {
	Family   string `json:"family"`
	Category string `json:"category"`
}

// -- Events -------------------------------------------------------------

type EventData struct {
	Object map[string]any `json:"object"`
}

type Event struct {
	ID          string    `json:"id"`
	Object      string    `json:"object"`
	Type        string    `json:"type"`
	CreatedAt   time.Time `json:"created_at"`
	WorkspaceID string    `json:"workspace_id"`
	Data        EventData `json:"data"`
}

// -- Webhook endpoints -------------------------------------------------------------

// WebhookEndpoint is a subscription to the event catalog across a whole
// workspace — a different mechanism from a render's own webhook_url or a
// workflow's destination_webhook_url. Secret is only ever populated in the
// response to Create (on actual creation, not the url-already-exists reply)
// and RotateSecret — store it then, it is not shown again.
type WebhookEndpoint struct {
	ID          string    `json:"id"`
	Object      string    `json:"object"`
	URL         string    `json:"url"`
	Events      []string  `json:"events"`
	TemplateID  *string   `json:"template_id"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // active, disabled
	Secret      string    `json:"secret,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateWebhookRequest is the body of POST /v1/webhooks.
type CreateWebhookRequest struct {
	URL         string   `json:"url"`
	Events      []string `json:"events"`
	TemplateID  string   `json:"template_id,omitempty"`
	Description string   `json:"description,omitempty"`
}

// UpdateWebhookRequest is the body of PATCH /v1/webhooks/{id}.
type UpdateWebhookRequest struct {
	URL         string   `json:"url,omitempty"`
	Events      []string `json:"events,omitempty"`
	Status      string   `json:"status,omitempty"` // active, disabled
	Description string   `json:"description,omitempty"`
}

type WebhookDelivery struct {
	ID         string     `json:"id"`
	Object     string     `json:"object"`
	EventID    string     `json:"event_id"`
	EventType  string     `json:"event_type"`
	Status     string     `json:"status"` // queued, running, succeeded, failed
	Attempts   int        `json:"attempts"`
	HTTPStatus *int       `json:"http_status"`
	Error      *string    `json:"error"`
	CreatedAt  time.Time  `json:"created_at"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}
