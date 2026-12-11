# Changelog

All notable changes to this module will be documented in this file. The
format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - Unreleased

Initial release.

### Added

- Full coverage of the `/v1` API surface documented in `openapi/openapi.json`:
  account, renders, documents, templates (+ versions, import, generate),
  assets, workflows (+ runs), bulk jobs, connections, projects, folders,
  fonts, events, and webhooks (+ deliveries), plus the signed file endpoint.
- Cursor-based pagination via `Page[T]`: manual page-walking with
  `NextPage(ctx)`, plus `CollectAll` for walking every page in a loop.
- `Idempotency-Key` support (`scaluto.WithIdempotencyKey`) on every creating
  `POST` the API documents.
- `CreateAndPoll` / `TriggerAndPoll` / `Poll*` helpers for renders,
  documents, and workflow runs, built on a generic `scaluto.Poll`.
- A typed `*scaluto.Error` for every documented error code, with
  `errors.As`-friendly predicates (`IsNotFoundError`, `IsRateLimitError`,
  ...), plus `*ConnectionError` and `*TimeoutError` for network failures.
- `github.com/Scaluto/scaluto-go/signature` for verifying both of the
  API's webhook signing schemes (render webhooks and webhook endpoint
  deliveries, including secret-rotation grace windows).
- A conservative automatic retry policy: only `GET`s, or writes sent with
  an explicit idempotency key, are ever retried automatically.
- Zero runtime dependencies — only the Go standard library.
