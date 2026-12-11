package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// Folders is the /v1/folders resource. Read-only on /v1 today — organize
// and create folders in the app.
type Folders struct {
	client *Client
}

// ListFoldersParams are the query parameters for Folders.List.
type ListFoldersParams struct {
	CursorParams
	// ProjectID filters to one project's folders (prj_...).
	ProjectID string
}

func (p ListFoldersParams) toQuery() url.Values {
	q := url.Values{}
	setQueryInt(q, "limit", p.Limit)
	setQueryString(q, "starting_after", derefString(p.StartingAfter))
	setQueryString(q, "project_id", p.ProjectID)
	return q
}

// Get retrieves a folder.
func (f *Folders) Get(ctx context.Context, id string, opts ...RequestOption) (*Folder, error) {
	folder, _, err := request[Folder](ctx, f.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/folders/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &folder, nil
}

// List lists folders.
func (f *Folders) List(ctx context.Context, params ListFoldersParams, opts ...RequestOption) (*Page[Folder], error) {
	return paginate[Folder](ctx, f.client, "/folders", params.toQuery(), applyRequestOptions(opts))
}
