# Contributing

Thanks for considering a contribution to the Scaluto Go SDK.

## Setup

```bash
git clone https://github.com/Scaluto/scaluto-go.git
cd scaluto-go
go build ./...
```

Requires Go 1.22 or later (see [Supported Go versions](#supported-go-versions)).
There are no external dependencies to install — this module uses only the
Go standard library.

## Project layout

```
openapi/openapi.json       Vendored copy of Scaluto's OpenAPI 3.1 spec — the source of truth.
types_generated.go         Generated from openapi/openapi.json. Never hand-edit.
client.go                  Client struct, functional options, NewClient.
errors.go                  *Error, *ConnectionError, *TimeoutError, and the Is*Error predicates.
http.go                    The transport: retries, timeouts, request/response (de)serialization.
pagination.go               Page[T], CollectAll, and the paginate() helper every List method uses.
polling.go                  The generic Poll() helper behind every CreateAndPoll/TriggerAndPoll.
request_options.go          RequestOption and its constructors (WithIdempotencyKey, ...).
renders.go, templates.go,   The ergonomic, hand-written public interface — one file per
assets.go, workflows.go,    resource (client.Renders, client.Templates, ...). A handful of
...                         request/response types that are inline on a path operation rather
                            than a named components.schemas entry (e.g. ConnectionTestResult,
                            TriggerWorkflowRequest) are defined here too, not in
                            types_generated.go.
signature/                  Webhook signature verification (a separate package: it has nothing
                            to do with the client, and "signature" would otherwise collide
                            conceptually with the webhooks.go resource file).
scripts/                    The type generator and the spec-sync checker (both tagged
                            `//go:build ignore` so `go build ./...` skips them as a package;
                            run them directly with `go run`).
examples/                   Runnable usage examples, one small program per topic.
*_test.go                   Unit tests (mocked HTTP via a custom http.RoundTripper — no real
                            API key or network access needed).
```

`types_generated.go` and everything else are a deliberate split: the
generated file never carries hand-written logic, and hand-written code
never duplicates a type the spec already defines. If you need to add a
field, fix the spec (upstream, in the backend repo) and regenerate — don't
hand-edit `types_generated.go`.

## Common tasks

```bash
go build ./...                  # Compile everything
go test ./...                   # Run the unit test suite (mocked HTTP, no credentials needed)
go test ./... -cover            # With coverage
go vet ./...                    # Static analysis
gofmt -l .                      # List any file that isn't gofmt-clean (should print nothing)
gofmt -w .                      # Format in place
go generate ./...               # Regenerate types_generated.go from openapi/openapi.json
go run ./scripts/check-spec-sync.go   # Compare the vendored spec against the backend's copy
```

## Updating the SDK when the API changes

The vendored spec at `openapi/openapi.json` is a copy of the backend's
`docs/openapi.json`. When the backend adds or changes an endpoint:

1. Copy the updated spec in:
   ```bash
   cp ../scaluto/docs/openapi.json openapi/openapi.json
   # or, to check first whether it's actually out of date:
   SCALUTO_BACKEND_OPENAPI_PATH=../scaluto/docs/openapi.json go run ./scripts/check-spec-sync.go
   ```
2. Regenerate the types:
   ```bash
   go generate ./...
   ```
3. Review the diff in `types_generated.go`. `scripts/generate-types.go` is a
   small, purpose-built generator (see its own doc comment) — it only ever
   produces types from `components.schemas`, never resource methods, and a
   few of its choices are intentionally overridden by hand afterward for Go
   ergonomics (promoting a repeated inline object to a named type, for
   example). A genuinely new field or endpoint needs matching hand-written
   support in the relevant resource file, added by hand following the
   pattern of the existing ones. A handful of request/response shapes that
   are inline on a path operation rather than a named schema (e.g.
   `ConnectionTestResult`, `TriggerWorkflowRequest`) are never produced by
   the generator at all — they're defined directly in their resource file,
   same as everything else hand-written there.
4. Run `go build ./... && go vet ./... && go test ./...`. A removed/renamed
   field will surface as a compile error in whichever resource file used it.
5. Update `CHANGELOG.md` and bump the module version per semver (see below).

Per the API's own compatibility promise, `/v1` only ever adds fields,
endpoints, and enum values — it never removes or renames anything. That
means a regenerate should, in practice, only ever be additive; if a diff
looks like a removal, double-check the spec before assuming it's correct.

## Supported Go versions

This module targets Go 1.22+ (set in `go.mod`). It deliberately does not
use a Go 1.23 range-over-func (`iter.Seq`) auto-paginating iterator, so it
stays usable on slightly older toolchains — pagination is the manual,
page-at-a-time `Page[T]`/`NextPage`/`CollectAll` API instead. CI runs
against the two most recent Go minor versions; see `.github/workflows/ci.yml`.

## Versioning and releases

This module follows [Semantic Versioning](https://semver.org/):

- **Patch** (`0.1.x`): bug fixes, doc fixes, internal refactors.
- **Minor** (`0.x.0`): new resources, new optional parameters, new
  non-breaking fields — including routine spec regenerations.
- **Major** (`x.0.0`): anything that changes a public function/method
  signature or removes something. Given the API's own `/v1` compatibility
  promise, this should be rare and SDK-side (e.g. dropping support for an
  old Go version).

**Releases are never automated from every merge.** A Go module "releases"
simply by pushing a semver git tag (`v0.1.0`, ...) — there is no separate
publish/registry step the way npm or PyPI need. Because of that, it would be
easy for a tag to slip out automatically; this repo deliberately does not do
that. `.github/workflows/tag-release.yml` only ever runs when a maintainer
manually triggers it from the GitHub Actions UI (`workflow_dispatch`) — it
is never triggered by a push, a merge, or a schedule. When run, it verifies
the test suite passes and then creates and pushes the tag and a GitHub
Release. Tagging is always a deliberate, human-triggered action.

## Pull requests

- Add or update tests for any behavior change.
- Run `gofmt -l . && go vet ./... && go test ./... && go build ./...` before
  opening a PR — CI runs the same checks, across two Go versions.
- Keep hand-written code in the resource files, the core transport
  (`client.go`, `http.go`, `pagination.go`, `polling.go`,
  `request_options.go`, `errors.go`) and `signature/`; never commit edits to
  `types_generated.go` directly — regenerate it instead, so it never drifts
  from `openapi/openapi.json`.
