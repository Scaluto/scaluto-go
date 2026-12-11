package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// Projects is the /v1/projects resource. Read-only on /v1 today — organize
// and create projects in the app.
type Projects struct {
	client *Client
}

// ListProjectsParams are the query parameters for Projects.List.
type ListProjectsParams struct {
	CursorParams
}

func (p ListProjectsParams) toQuery() url.Values {
	q := url.Values{}
	setQueryInt(q, "limit", p.Limit)
	setQueryString(q, "starting_after", derefString(p.StartingAfter))
	return q
}

// Get retrieves a project.
func (p *Projects) Get(ctx context.Context, id string, opts ...RequestOption) (*Project, error) {
	project, _, err := request[Project](ctx, p.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/projects/" + url.PathEscape(id),
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// List lists projects.
func (p *Projects) List(ctx context.Context, params ListProjectsParams, opts ...RequestOption) (*Page[Project], error) {
	return paginate[Project](ctx, p.client, "/projects", params.toQuery(), applyRequestOptions(opts))
}

// ProjectAnalyticsParams are the query parameters for Projects.Analytics.
type ProjectAnalyticsParams struct {
	// Days is the window size. Default 30, max 365.
	Days *int
}

// Analytics summarizes a project's rendered work over a window (default 30
// days, max 365). Needs the projects:read scope.
func (p *Projects) Analytics(ctx context.Context, id string, params ProjectAnalyticsParams, opts ...RequestOption) (*ProjectAnalytics, error) {
	q := url.Values{}
	setQueryInt(q, "days", params.Days)
	analytics, _, err := request[ProjectAnalytics](ctx, p.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/projects/" + url.PathEscape(id) + "/analytics",
		Query:   q,
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &analytics, nil
}
