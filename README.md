# Scaluto Go SDK

The official Go SDK for [Scaluto](https://scaluto.com): render images from templates, manage templates and assets, run workflows and bulk jobs, read usage and billing, and subscribe to webhooks — all from your own server.

[![CI](https://github.com/Scaluto/scaluto-go/actions/workflows/ci.yml/badge.svg)](https://github.com/Scaluto/scaluto-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Scaluto/scaluto-go.svg)](https://pkg.go.dev/github.com/Scaluto/scaluto-go)

Full API reference: **[scaluto.com/docs](https://scaluto.com/docs)**

## Quick start

```bash
go get github.com/Scaluto/scaluto-go
```

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Scaluto/scaluto-go"
)

func main() {
	client, err := scaluto.NewClient(scaluto.WithAPIKey(os.Getenv("SCALUTO_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}

	render, err := client.Renders.Create(context.Background(), scaluto.CreateRenderRequest{
		TemplateID: 12, // the number shown in the editor's API tab, or the template's UUID
		Modifications: map[string]any{
			"title": map[string]any{"text": "Launch day", "color": "#ffffff", "font_size": 64},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(*render.URL) // https://api.scaluto.com/v1/files/...
}
```

## Table of contents

- [Requirements](#requirements)
- [Installation](#installation)
- [Authentication](#authentication)
- [Client initialization and configuration](#client-initialization-and-configuration)
- [Rendering images](#rendering-images)
- [Generating documents](#generating-documents)
- [Template management](#template-management)
- [Asset management](#asset-management)
- [Workflows](#workflows)
- [Bulk generation](#bulk-generation)
- [Pagination](#pagination)
- [Async operations and polling](#async-operations-and-polling)
- [Idempotency](#idempotency)
- [Error handling](#error-handling)
- [Webhook signature verification](#webhook-signature-verification)
- [Other resources](#other-resources)
- [Examples](#examples)
- [Contributing](#contributing)
- [License](#license)
- [Support](#support)

## Requirements

- Go **1.22 or later**.
- Zero runtime dependencies — this SDK uses only the Go standard library
  (`net/http`, `encoding/json`, `crypto/hmac`, `mime/multipart`, ...).

## Installation

```bash
go get github.com/Scaluto/scaluto-go
```

Then import it as `scaluto`:

```go
import "github.com/Scaluto/scaluto-go"
```

## Authentication

Create an API key under **API keys** in the Scaluto app. A key belongs to
one workspace and, unless restricted, can call everything this SDK exposes
for that workspace — keep it on your server, never in client-side code.

```go
// Pass it explicitly...
client, err := scaluto.NewClient(scaluto.WithAPIKey("scl_live_..."))

// ...or let it fall back to the SCALUTO_API_KEY environment variable.
client, err := scaluto.NewClient()
```

`NewClient` returns a `*ConfigError` if no API key was found either way —
it's the only error it can return. The SDK never logs your API key and
never includes it in an error message or panic — it only ever appears in
the `Authorization: Bearer ...` header.

## Client initialization and configuration

```go
client, err := scaluto.NewClient(
	scaluto.WithAPIKey(os.Getenv("SCALUTO_API_KEY")),
	scaluto.WithBaseURL("https://api.scaluto.com/v1"), // override if you self-host
	scaluto.WithTimeout(60*time.Second),               // a sync render can itself wait up to 30s server-side
	scaluto.WithMaxRetries(2),                         // automatic retries — see "Error handling" below
	scaluto.WithDefaultHeader("X-My-App", "checkout-service"),
)
```

| Option | Default | Description |
| --- | --- | --- |
| `WithAPIKey` | `SCALUTO_API_KEY` env var | Your `scl_live_…`/`scl_test_…` key. |
| `WithBaseURL` | `https://api.scaluto.com/v1` | Point this at `API_BASE_URL` if you self-host. |
| `WithTimeout` | `60s` | Per-request timeout. Override per call too (see below). |
| `WithMaxRetries` | `2` | Automatic retries for `GET`s and idempotent writes. See [Error handling](#error-handling). |
| `WithDefaultHeader` | — | Extra header sent on every request; repeatable. |
| `WithHTTPClient` | a client with `CheckRedirect` set (see below) | Override the underlying `*http.Client` — mainly for tests. |
| `WithUserAgent` | `scaluto-go/<version>` | Override the `User-Agent` header. |

Every resource method also takes trailing `...RequestOption` arguments for per-call overrides:

```go
client.Renders.Get(ctx, "rnd_123", scaluto.WithRequestTimeout(5*time.Second))
```

**Redirects:** this SDK relies on `net/http`'s own default behavior of
stripping the `Authorization` header on any redirect that changes host —
and additionally installs an explicit `CheckRedirect` that does the same
thing, as defense in depth (see the comment on `stripSensitiveHeadersOnRedirect`
in `client.go`). Your API key is never sent to a host other than the one
you configured.

## Rendering images

```go
// Synchronous by default for stills/PDFs — waits up to 30s server-side and returns the finished render.
render, err := client.Renders.Create(ctx, scaluto.CreateRenderRequest{
	TemplateID: 12,
	Modifications: map[string]any{
		"title": map[string]any{"text": "Launch day", "color": "#ffffff", "font_size": 64, "font_family": "Inter"},
		"logo":  map[string]any{"image_url": "https://example.com/logo.png", "href": "https://example.com"},
	},
	Output:     &scaluto.RenderOutputOptions{Format: "png"},
	Metadata:   scaluto.Metadata{"order_id": "8841"},
	ExternalID: "order-8841",
})

render.Status                // "completed" | "processing" | "failed"
render.URL                   // nil until completed; a stable link, valid for 30 days
render.IgnoredModifications  // names/properties the template didn't recognize — check this if a render looks off

// Retrieve one later:
render, err = client.Renders.Get(ctx, render.ID)

// List, with filters:
page, err := client.Renders.List(ctx, scaluto.ListRendersParams{Status: "completed"})
for _, r := range page.Data {
	fmt.Println(r.ID, *r.URL)
}
```

A `gif`, or setting `Output.Mode: "async"` / `Output.WebhookURL`, makes a
render asynchronous — see [Async operations and polling](#async-operations-and-polling).

## Generating documents

Documents render a multi-page template as PDF and/or per-page images — always asynchronously:

```go
doc, err := client.Documents.CreateAndPoll(ctx, scaluto.CreateDocumentRequest{
	TemplateID: 45,
	Variables: &scaluto.DocumentVariables{
		Global: map[string]any{"brand": "Acme Co."},
		Pages:  map[string]map[string]any{"pg_cover": {"title": "Q4 Report"}},
	},
	Output: scaluto.DocumentOutputRequest{Modes: []string{"pdf", "images"}},
}, scaluto.PollOptions{Interval: 2 * time.Second, Timeout: 2 * time.Minute})

doc.Status           // "succeeded" | "partial" | "failed"
doc.Outputs.PDFURL
doc.Pages            // per-page status, image_url, error

// Re-queue only the pages that failed:
if doc.Status == "partial" {
	doc, err = client.Documents.Retry(ctx, doc.ID)
}
```

## Template management

```go
tpl, err := client.Templates.Create(ctx, scaluto.CreateTemplateRequest{
	Name:          "Promo banner",
	HTMLStructure: "<div>...</div>",
})

detail, err := client.Templates.Get(ctx, tpl.ID) // includes elements + the full page list
_, err = client.Templates.Update(ctx, tpl.ID, scaluto.UpdateTemplateRequest{Name: "Promo banner v2"})
err = client.Templates.Delete(ctx, tpl.ID)

page, err := client.Templates.List(ctx, scaluto.ListTemplatesParams{Q: "promo"})

// Save pasted HTML as a template:
_, err = client.Templates.Import(ctx, scaluto.ImportTemplateRequest{Name: "Imported", HTMLStructure: "<div>...</div>"})

// Turn a brief into an unsaved draft (costs credits), then save it:
draft, err := client.Templates.Generate(ctx, scaluto.GenerateTemplateRequest{Description: "A birthday banner for a bakery"})
_, err = client.Templates.Create(ctx, scaluto.CreateTemplateRequest{Name: draft.Name, Schema: draft.Doc})

// Version history:
versions, err := client.Templates.Versions.List(ctx, tpl.ID, scaluto.CursorParams{})
```

## Asset management

Uploads are capped at 10 MB by the API (`scaluto.MaxAssetUploadBytes`;
`413`/`CodePayloadTooLarge` beyond that), so this SDK buffers an upload in
memory rather than streaming it — there's no practical reason to stream
something this small.

```go
f, err := os.Open("./logo.png")
// ...
defer f.Close()

asset, err := client.Assets.Create(ctx, scaluto.CreateAssetParams{
	File:        f, // any io.Reader
	Filename:    "logo.png",
	ContentType: "image/png",
	Metadata:    map[string]string{"team": "marketing"},
})

asset.URL // use with image_url: "asset://" + asset.ID in a render's modifications

asset, err = client.Assets.Get(ctx, asset.ID) // freshly presigned url
err = client.Assets.Delete(ctx, asset.ID)
page, err := client.Assets.List(ctx, scaluto.ListAssetsParams{})
```

## Workflows

```go
wf, err := client.Workflows.Create(ctx, scaluto.SaveWorkflowRequest{
	Name:                  "Daily leaderboard image",
	TemplateID:            "tpl_abc123",
	Trigger:               scaluto.WorkflowTriggerSchedule,
	Schedule:              map[string]any{"cron": "0 9 * * *"},
	DestinationWebhookURL: "https://example.com/hooks/leaderboard",
})

detail, err := client.Workflows.Get(ctx, wf.ID) // includes Inputs
_, err = client.Workflows.Update(ctx, wf.ID, scaluto.SaveWorkflowRequest{Enabled: scaluto.Ptr(false)})
_, err = client.Workflows.Pause(ctx, wf.ID)
_, err = client.Workflows.Resume(ctx, wf.ID)
err = client.Workflows.Delete(ctx, wf.ID)

// Run it now and wait for that run to finish:
run, err := client.Workflows.Runs.TriggerAndPoll(ctx, wf.ID, scaluto.TriggerWorkflowRequest{
	Data: map[string]string{"player": "ada"},
}, scaluto.PollOptions{})

runs, err := client.Workflows.Runs.List(ctx, wf.ID, scaluto.ListWorkflowRunsParams{CursorParams: scaluto.CursorParams{Limit: scaluto.Ptr(10)}})
```

Creating a workflow here is deliberately narrower than the app's own
editor: one webhook destination, no spreadsheet source.

## Bulk generation

```go
csv, err := os.ReadFile("./rows.csv") // 1-500 data rows

job, err := client.BulkJobs.Create(ctx, scaluto.CreateBulkJobRequest{
	TemplateID: "tpl_abc123",
	FileName:   "rows.csv",
	CSV:        string(csv),
})

job, err = client.BulkJobs.Get(ctx, job.ID) // RenderedCount / FailedCount / Status
_, err = client.BulkJobs.Update(ctx, job.ID, scaluto.UpdateBulkJobRequest{Status: "stopped"})
_, err = client.BulkJobs.Complete(ctx, job.ID)
err = client.BulkJobs.Delete(ctx, job.ID)
page, err := client.BulkJobs.List(ctx, scaluto.ListBulkJobsParams{})
```

Per-row CSV/image/zip downloads aren't in the API yet — see
[docs/api.md#not-in-the-api-yet](https://scaluto.com/docs) upstream for the
current list of app-only features.

## Pagination

Every list endpoint shares the same cursor convention. A resource's
`List` method returns a `*Page[T]`:

```go
page, err := client.Templates.List(ctx, scaluto.ListTemplatesParams{Limit: scaluto.Ptr(25)})
for _, t := range page.Data { // this page's items
	fmt.Println(t.ID)
}

// Walk every page by hand:
for page.HasMore {
	page, err = page.NextPage(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range page.Data {
		fmt.Println(t.ID)
	}
}

// Or collect everything in one call (make sure the collection is actually bounded):
first, err := client.Templates.List(ctx, scaluto.ListTemplatesParams{})
all, err := scaluto.CollectAll(ctx, first)
```

This SDK targets Go 1.22+ for broad toolchain compatibility, so it does not
offer a Go 1.23 range-over-func (`iter.Seq`) auto-paginating iterator —
`Page[T]`/`NextPage`/`CollectAll` covers the same need. See CONTRIBUTING.md.

A handful of endpoints (`Connections.List`, `Webhooks.List`, `Fonts.List`,
`Account.GetUsage`) aren't paginated in the API — they return a plain `[]T`.

## Async operations and polling

Renders, documents, and workflow runs can all be asynchronous. Each has a
`CreateAndPoll`/`TriggerAndPoll` convenience, and a bare `PollRender`/
`PollDocument`/`PollRun` for a resource you already have the id of — all
built on the generic `scaluto.Poll`:

```go
render, err := client.Renders.CreateAndPoll(ctx,
	scaluto.CreateRenderRequest{TemplateID: 12, Output: &scaluto.RenderOutputOptions{Format: "gif"}},
	scaluto.PollOptions{Interval: time.Second, Timeout: 60 * time.Second}, // both optional — default 1s / 120s
)

// Already have an id? Poll it directly:
render, err = client.Renders.PollRender(ctx, render.ID, scaluto.PollOptions{Interval: 500 * time.Millisecond})
doc, err := client.Documents.PollDocument(ctx, documentID, scaluto.PollOptions{})
run, err := client.Workflows.Runs.PollRun(ctx, workflowID, runID, scaluto.PollOptions{})
```

Polling stops the moment the resource reaches *any* terminal state —
success or failure — and returns a `*scaluto.TimeoutError` if `Timeout`
elapses first. It never polls faster than `Interval`, so it won't turn a
slow render into a request storm. It also respects `ctx`: cancel it (or
give it its own deadline) and polling stops immediately.

## Idempotency

Pass `scaluto.WithIdempotencyKey("...")` on any of the creating `POST`s the
API documents support — a retry with the same key and body within 24 hours
replays the original response instead of doing the work again:

```go
client.Renders.Create(ctx, scaluto.CreateRenderRequest{TemplateID: 12}, scaluto.WithIdempotencyKey("order-8841-render"))
```

Supported on: `Renders.Create`, `Documents.Create`, `Templates.Create`,
`Templates.Import`, `Templates.Generate`, `Assets.Create`,
`Workflows.Create`, `BulkJobs.Create`. The SDK never adds one on your
behalf, and never retries any other write automatically — see
[Error handling](#error-handling).

## Error handling

Every documented API error becomes a `*scaluto.Error` with the original
HTTP status, Scaluto's `Code`, `Message`, `Param` and `RequestID`.
`errors.As` works, and a set of predicate helpers lets you branch without
string-matching:

```go
render, err := client.Renders.Create(ctx, scaluto.CreateRenderRequest{TemplateID: "does-not-exist"})
switch {
case scaluto.IsNotFoundError(err):
	// ...
case scaluto.IsInvalidRequestError(err):
	apiErr, _ := scaluto.IsAPIError(err)
	log.Printf("invalid %q: %s", *apiErr.Param, apiErr.Message)
case scaluto.IsInsufficientCreditsError(err):
	// nothing was charged
case scaluto.IsRateLimitError(err):
	apiErr, _ := scaluto.IsAPIError(err)
	log.Printf("retry after %v", *apiErr.RetryAfter)
case scaluto.IsServerError(err):
	// internal_error or render_failed
case scaluto.IsTimeoutError(err):
	// the request itself timed out
case scaluto.IsNetworkError(err):
	// never reached the API at all
case err != nil:
	// any other documented error — branch on apiErr.Code for anything specific
}
```

| Predicate | HTTP | Scaluto `Code` |
| --- | --- | --- |
| `IsInvalidRequestError` | 400 | `invalid_request` |
| `IsAuthenticationError` | 401 | `unauthorized` |
| `IsInsufficientCreditsError` | 402 | `insufficient_credits` |
| `IsPermissionError` | 403 | `forbidden` |
| `IsNotFoundError` | 404 | `not_found` |
| `IsConflictError` | 409 | `conflict` |
| `IsPayloadTooLargeError` | 413 | `payload_too_large` |
| `IsRateLimitError` | 429 | `rate_limited` |
| `IsServerError` | 5xx | `internal_error`, `render_failed`, or an unrecognized 5xx code |
| `IsNetworkError` | — | the request never reached the API at all |
| `IsTimeoutError` | — | the request (or a `Poll`) exceeded its timeout |

An error `Code` this SDK doesn't recognize (the API only ever *adds* codes
within `/v1`) still produces a correctly-shaped `*scaluto.Error` for its
HTTP status — the unrecognized `Code` string is preserved either way.

**Automatic retries:** the client retries a failed request up to
`WithMaxRetries` times (default 2), but *only* when doing so is safe — a
`GET`, or a write sent with `WithIdempotencyKey`. It never silently retries
a write that could duplicate it. Retries apply to network failures and
`429`/`500`/`502`/`503`/`504` responses, backing off (honoring `Retry-After`
when the server sends one).

## Webhook signature verification

Scaluto has **two independent** webhook signing schemes — verify each with
its matching function from the `signature` subpackage:

- **Render webhooks** (`Output.WebhookURL` on a render/document) are signed with **the API key that created it**.
- **Webhook endpoint deliveries** (from `client.Webhooks.Create(...)`) are signed with that endpoint's own `whsec_...` secret.

```go
import "github.com/Scaluto/scaluto-go/signature"

// In your HTTP handler, using the EXACT raw request body bytes (not
// json.Unmarshal'd and re-marshaled):
err := signature.VerifyRenderWebhook(rawBody, r.Header.Get("X-Scaluto-Signature"), os.Getenv("SCALUTO_API_KEY"))
if err != nil {
	http.Error(w, "invalid signature", http.StatusUnauthorized)
	return
}

// For a webhook endpoint, during a secret rotation's 24h grace window pass both secrets —
// a match against either is accepted:
err = signature.VerifyEndpointWebhook(rawBody, header, []string{currentSecret, previousSecret})
```

Both functions check the signature's timestamp against a 5-minute
tolerance by default (replay protection), matching the API's own reference
implementation — override with `signature.WithTolerance(d)`. See
[`examples/webhook_server`](examples/webhook_server) for a complete handler.

## Other resources

```go
client.Account.Me(ctx)                                        // who's calling, in which workspace — also the Zapier/n8n/Make connection test
client.Account.GetPlan(ctx)
client.Account.GetUsage(ctx, scaluto.GetUsageParams{From: "2026-11-01", To: "2026-11-30"})
client.Account.GetCreditsLedger(ctx, scaluto.CursorParams{})
client.Account.ListMembers(ctx, scaluto.CursorParams{})       // needs the sensitive members:manage scope
client.Account.ListAuditLog(ctx, scaluto.CursorParams{})      // needs the sensitive audit:read scope

client.Projects.List(ctx, scaluto.ListProjectsParams{})
client.Projects.Analytics(ctx, projectID, scaluto.ProjectAnalyticsParams{})
client.Folders.List(ctx, scaluto.ListFoldersParams{ProjectID: projectID})

client.Fonts.List(ctx) // for font_family in render modifications

client.Connections.List(ctx) // read/test only — creating one needs a browser
client.Connections.Test(ctx, connectionID)

client.Events.List(ctx, scaluto.ListEventsParams{Type: []string{"render.completed"}})

endpoint, err := client.Webhooks.Create(ctx, scaluto.CreateWebhookRequest{URL: "https://example.com/hooks", Events: []string{"render.*"}})
// endpoint.Secret (whsec_...) is only ever returned here and from RotateSecret — store it now.
client.Webhooks.RotateSecret(ctx, endpoint.ID)
client.Webhooks.Test(ctx, endpoint.ID)
client.Webhooks.Deliveries.List(ctx, endpoint.ID, scaluto.CursorParams{})
client.Webhooks.Deliveries.Redeliver(ctx, endpoint.ID, deliveryID)

client.Files.Get(ctx, renderID, signature) // the bytes behind a render's url, if you need them directly
```

## Examples

Runnable, self-contained example programs live in [`examples/`](examples):

- [`basic`](examples/basic) — client initialization
- [`render_image`](examples/render_image) — render an image synchronously
- [`generate_document`](examples/generate_document) — generate a multi-page document and poll it
- [`list_templates`](examples/list_templates) — list templates with pagination
- [`bulk_generation`](examples/bulk_generation) — start a bulk render job from CSV
- [`workflows`](examples/workflows) — create a workflow and trigger a run
- [`error_handling`](examples/error_handling) — branch on every documented error type
- [`webhook_server`](examples/webhook_server) — an `net/http` server verifying both webhook signing schemes

Run any of them with `go run ./examples/<name>`.

## Contributing

Bug reports and pull requests are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md)
for the dev setup, the generated-vs-handwritten code split, and how to
regenerate types when the API changes.

## License

[MIT](LICENSE)

## Support

- API reference: [scaluto.com/docs](https://scaluto.com/docs)
- Issues and feature requests: [github.com/Scaluto/scaluto-go/issues](https://github.com/Scaluto/scaluto-go/issues)
- Account/billing support: support@scaluto.com
