package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// Templates is the /v1/templates resource.
type Templates struct {
	client *Client
	// Versions lists a template's versions.
	Versions *TemplateVersions
}

// ListTemplatesParams are the query parameters for Templates.List.
type ListTemplatesParams struct {
	CursorParams
	// Q filters by name (substring match).
	Q          string
	ExternalID string
}

func (p ListTemplatesParams) toQuery() url.Values {
	q := url.Values{}
	setQueryInt(q, "limit", p.Limit)
	setQueryString(q, "starting_after", derefString(p.StartingAfter))
	setQueryString(q, "q", p.Q)
	setQueryString(q, "external_id", p.ExternalID)
	return q
}

// Create creates a template. Pages, when non-empty, replaces
// HTMLStructure/Schema as the page source for a multi-page document.
//
// Supports WithIdempotencyKey.
func (t *Templates) Create(ctx context.Context, params CreateTemplateRequest, opts ...RequestOption) (*Template, error) {
	tpl, _, err := request[Template](ctx, t.client, requestSpec{
		Method:   http.MethodPost,
		Path:     "/templates",
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &tpl, nil
}

// Get retrieves a template, with its elements (page 0 only) and its full page list.
func (t *Templates) Get(ctx context.Context, id string, opts ...RequestOption) (*TemplateDetail, error) {
	tpl, _, err := request[TemplateDetail](ctx, t.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/templates/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &tpl, nil
}

// Update updates a template. Omitted fields are left unchanged.
func (t *Templates) Update(ctx context.Context, id string, params UpdateTemplateRequest, opts ...RequestOption) (*Template, error) {
	tpl, _, err := request[Template](ctx, t.client, requestSpec{
		Method:   http.MethodPatch,
		Path:     "/templates/" + url.PathEscape(id),
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &tpl, nil
}

// Delete deletes a template. Returns a 409 *Error if the template is in use
// somewhere that blocks deletion (e.g. an enabled workflow).
func (t *Templates) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	_, _, err := t.client.doRaw(ctx, requestSpec{
		Method:  http.MethodDelete,
		Path:    "/templates/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	return err
}

// List lists templates.
func (t *Templates) List(ctx context.Context, params ListTemplatesParams, opts ...RequestOption) (*Page[Template], error) {
	return paginate[Template](ctx, t.client, "/templates", params.toQuery(), applyRequestOptions(opts))
}

// Import saves a pasted HTML document as a new template.
//
// Supports WithIdempotencyKey.
func (t *Templates) Import(ctx context.Context, params ImportTemplateRequest, opts ...RequestOption) (*Template, error) {
	tpl, _, err := request[Template](ctx, t.client, requestSpec{
		Method:   http.MethodPost,
		Path:     "/templates/import",
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &tpl, nil
}

// Generate turns a written brief into an unsaved design document. Costs
// credits; the result has no id — save it with Create (its Doc field as
// CreateTemplateRequest.Schema) to keep it.
//
// Supports WithIdempotencyKey.
func (t *Templates) Generate(ctx context.Context, params GenerateTemplateRequest, opts ...RequestOption) (*TemplateDraft, error) {
	draft, _, err := request[TemplateDraft](ctx, t.client, requestSpec{
		Method:   http.MethodPost,
		Path:     "/templates/generate",
		JSONBody: params,
		Options:  applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &draft, nil
}

// TemplateVersions is the /v1/templates/{id}/versions resource.
type TemplateVersions struct {
	client *Client
}

// List lists a template's versions, newest first.
func (v *TemplateVersions) List(ctx context.Context, templateID string, params CursorParams, opts ...RequestOption) (*Page[TemplateVersion], error) {
	q := url.Values{}
	setQueryInt(q, "limit", params.Limit)
	setQueryString(q, "starting_after", derefString(params.StartingAfter))
	return paginate[TemplateVersion](ctx, v.client, "/templates/"+url.PathEscape(templateID)+"/versions", q, applyRequestOptions(opts))
}
