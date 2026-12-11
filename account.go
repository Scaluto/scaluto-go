package scaluto

import (
	"context"
	"net/http"
	"net/url"
)

// Account is the Account tag's endpoints: who's calling, the workspace's
// plan, usage, credits, members and audit log.
type Account struct {
	client *Client
}

// Me reports who is calling, and in which workspace. The connection test a
// Zapier/n8n/Make integration runs when a key is pasted in. The one /v1
// endpoint that also accepts a login session, so it doubles as a
// connection test independent of API-key auth.
func (a *Account) Me(ctx context.Context, opts ...RequestOption) (*Me, error) {
	me, _, err := request[Me](ctx, a.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/me",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &me, nil
}

// GetPlan returns the workspace's current plan, monthly credit grant,
// remaining credits, and renewal/paid-through dates. Needs account:read.
func (a *Account) GetPlan(ctx context.Context, opts ...RequestOption) (*Plan, error) {
	plan, _, err := request[Plan](ctx, a.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/plan",
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

// GetUsageParams are the query parameters for Account.GetUsage.
type GetUsageParams struct {
	From    string // date, e.g. "2026-11-01"
	To      string
	GroupBy string // "day"
}

// GetUsage returns rendered images and credits spent, grouped by day.
// Not paginated — bounded by From/To. Needs account:read.
func (a *Account) GetUsage(ctx context.Context, params GetUsageParams, opts ...RequestOption) ([]UsageDay, error) {
	q := url.Values{}
	setQueryString(q, "from", params.From)
	setQueryString(q, "to", params.To)
	setQueryString(q, "group_by", params.GroupBy)
	resp, _, err := request[ListResponse[UsageDay]](ctx, a.client, requestSpec{
		Method:  http.MethodGet,
		Path:    "/usage",
		Query:   q,
		Options: applyRequestOptions(opts),
	})
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetCreditsLedger returns paged credit movements. Needs account:read.
func (a *Account) GetCreditsLedger(ctx context.Context, params CursorParams, opts ...RequestOption) (*Page[LedgerEntry], error) {
	q := url.Values{}
	setQueryInt(q, "limit", params.Limit)
	setQueryString(q, "starting_after", derefString(params.StartingAfter))
	return paginate[LedgerEntry](ctx, a.client, "/credits/ledger", q, applyRequestOptions(opts))
}

// ListMembers lists workspace members. Needs the sensitive members:manage
// scope — not included by default on a key; a workspace must grant it explicitly.
func (a *Account) ListMembers(ctx context.Context, params CursorParams, opts ...RequestOption) (*Page[Member], error) {
	q := url.Values{}
	setQueryInt(q, "limit", params.Limit)
	setQueryString(q, "starting_after", derefString(params.StartingAfter))
	return paginate[Member](ctx, a.client, "/members", q, applyRequestOptions(opts))
}

// ListAuditLog lists the workspace's audit log. Needs the sensitive
// audit:read scope — same rule as ListMembers.
func (a *Account) ListAuditLog(ctx context.Context, params CursorParams, opts ...RequestOption) (*Page[AuditEvent], error) {
	q := url.Values{}
	setQueryInt(q, "limit", params.Limit)
	setQueryString(q, "starting_after", derefString(params.StartingAfter))
	return paginate[AuditEvent](ctx, a.client, "/audit-log", q, applyRequestOptions(opts))
}
