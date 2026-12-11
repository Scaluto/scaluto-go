// Package scaluto is the official Go SDK for the Scaluto API — render
// images from templates, manage templates and assets, run workflows and
// bulk jobs, read usage and billing, and subscribe to webhooks.
//
// Create a client with NewClient, then call methods on its resource fields:
//
//	client, err := scaluto.NewClient(scaluto.WithAPIKey(os.Getenv("SCALUTO_API_KEY")))
//	if err != nil {
//		log.Fatal(err)
//	}
//	render, err := client.Renders.Create(ctx, scaluto.CreateRenderRequest{TemplateID: 12})
//
// See https://scaluto.com/docs for the full API reference, and this
// package's README for a complete tour of the SDK.
package scaluto

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
)

// SDKVersion is this module's version, sent in the User-Agent header.
const SDKVersion = "0.1.0"

// DefaultBaseURL is the production API endpoint. Override with WithBaseURL
// if you self-host (API_BASE_URL in the Scaluto backend's own config).
const DefaultBaseURL = "https://api.scaluto.com/v1"

const (
	defaultTimeout    = 60 * time.Second
	defaultMaxRetries = 2
)

// Client is the Scaluto API client. Construct one with NewClient and reuse
// it: it holds no per-request state and is safe for concurrent use by
// multiple goroutines.
type Client struct {
	apiKey         string
	baseURL        string
	httpClient     *http.Client
	timeout        time.Duration
	maxRetries     int
	defaultHeaders http.Header
	userAgent      string

	Account     *Account
	Renders     *Renders
	Documents   *Documents
	Templates   *Templates
	Assets      *Assets
	Workflows   *Workflows
	BulkJobs    *BulkJobs
	Connections *Connections
	Projects    *Projects
	Folders     *Folders
	Fonts       *Fonts
	Events      *Events
	Webhooks    *Webhooks
	Files       *Files
}

type clientConfig struct {
	apiKey         string
	baseURL        string
	httpClient     *http.Client
	timeout        time.Duration
	maxRetries     int
	defaultHeaders http.Header
	userAgent      string
}

// Option configures a Client. Pass zero or more to NewClient.
type Option func(*clientConfig)

// WithAPIKey sets the scl_live_.../scl_test_... API key. Defaults to the
// SCALUTO_API_KEY environment variable when omitted. Create keys under
// API keys in the Scaluto app; a key belongs to one workspace.
func WithAPIKey(key string) Option {
	return func(c *clientConfig) { c.apiKey = key }
}

// WithBaseURL overrides the API base URL (default DefaultBaseURL). Point
// this at your own API_BASE_URL if you self-host.
func WithBaseURL(url string) Option {
	return func(c *clientConfig) { c.baseURL = strings.TrimRight(url, "/") }
}

// WithHTTPClient overrides the underlying *http.Client — mainly useful for
// tests (install a mock http.RoundTripper via its Transport) or to share a
// connection pool across multiple SDK clients. When set, this SDK does not
// modify the client's CheckRedirect; see the package-level comment on
// redirect handling in http.go for why that matters.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *clientConfig) { c.httpClient = hc }
}

// WithTimeout sets the default per-request timeout (default 60s — a sync
// render can itself wait up to 30s server-side). Override per call with
// WithRequestTimeout.
func WithTimeout(d time.Duration) Option {
	return func(c *clientConfig) { c.timeout = d }
}

// WithMaxRetries sets how many times to automatically retry a request
// (default 2). Only ever applied to GETs, or to a write sent with an
// Idempotency-Key — retrying any other write automatically would risk
// duplicating it. Override per call with WithRequestMaxRetries.
func WithMaxRetries(n int) Option {
	return func(c *clientConfig) { c.maxRetries = n }
}

// WithDefaultHeader adds a header sent on every request.
func WithDefaultHeader(key, value string) Option {
	return func(c *clientConfig) {
		if c.defaultHeaders == nil {
			c.defaultHeaders = make(http.Header)
		}
		c.defaultHeaders.Set(key, value)
	}
}

// WithUserAgent overrides the default User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *clientConfig) { c.userAgent = ua }
}

// NewClient builds a Scaluto API client. It returns a *ConfigError if no
// API key was provided and SCALUTO_API_KEY is not set — the only error
// this constructor can return.
func NewClient(opts ...Option) (*Client, error) {
	cfg := &clientConfig{
		baseURL:    DefaultBaseURL,
		timeout:    defaultTimeout,
		maxRetries: defaultMaxRetries,
		userAgent:  "scaluto-go/" + SDKVersion,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	if cfg.apiKey == "" {
		cfg.apiKey = os.Getenv("SCALUTO_API_KEY")
	}
	if cfg.apiKey == "" {
		return nil, &ConfigError{
			Message: "missing API key: pass scaluto.WithAPIKey(\"scl_live_...\") to NewClient, " +
				"or set the SCALUTO_API_KEY environment variable. Create a key under API keys in the Scaluto app.",
		}
	}

	httpClient := cfg.httpClient
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: stripSensitiveHeadersOnRedirect}
	}

	c := &Client{
		apiKey:         cfg.apiKey,
		baseURL:        strings.TrimRight(cfg.baseURL, "/"),
		httpClient:     httpClient,
		timeout:        cfg.timeout,
		maxRetries:     cfg.maxRetries,
		defaultHeaders: cfg.defaultHeaders,
		userAgent:      cfg.userAgent,
	}

	c.Account = &Account{client: c}
	c.Renders = &Renders{client: c}
	c.Documents = &Documents{client: c}
	c.Templates = &Templates{client: c, Versions: &TemplateVersions{client: c}}
	c.Assets = &Assets{client: c}
	c.Workflows = &Workflows{client: c, Runs: &WorkflowRuns{client: c}}
	c.BulkJobs = &BulkJobs{client: c}
	c.Connections = &Connections{client: c}
	c.Projects = &Projects{client: c}
	c.Folders = &Folders{client: c}
	c.Fonts = &Fonts{client: c}
	c.Events = &Events{client: c}
	c.Webhooks = &Webhooks{client: c, Deliveries: &WebhookDeliveries{client: c}}
	c.Files = &Files{client: c}

	return c, nil
}

// errMaxRedirects mirrors the stdlib's own "stopped after N redirects"
// behavior for the explicit CheckRedirect below.
var errMaxRedirects = errors.New("scaluto: stopped after 10 redirects")

// stripSensitiveHeadersOnRedirect is installed as the default http.Client's
// CheckRedirect. Go's net/http already strips Authorization (and a few
// other sensitive headers) automatically whenever a redirect changes host —
// see net/http's shouldCopyHeaderOnRedirect — so this is redundant with the
// standard library's own default behavior. We set it explicitly anyway, as
// defense in depth: it keeps this guarantee visible and under this SDK's
// control rather than resting entirely on an implementation detail of
// net/http that a future Go version could in principle change.
func stripSensitiveHeadersOnRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errMaxRedirects
	}
	if len(via) > 0 && req.URL.Host != via[0].URL.Host {
		req.Header.Del("Authorization")
		req.Header.Del("Idempotency-Key")
	}
	return nil
}
