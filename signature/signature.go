// Package signature verifies the two independent webhook signing schemes
// documented in docs/api.md:
//
//   - Render webhooks (output.webhook_url on a render or document) are
//     signed with the API key that created the render — see VerifyRenderWebhook.
//   - Webhook endpoint deliveries (from client.Webhooks.Create) are signed
//     with that endpoint's own whsec_... secret — see VerifyEndpointWebhook.
//
// Both schemes share the same header format and HMAC construction:
//
//	X-Scaluto-Signature: t=<unix seconds>,v1=<hex hmac-sha256>[,v1=<hex>]
//
// computed as hex(HMAC-SHA256(secret, "<t>.<raw body>")). A second v1 value
// appears only during a webhook endpoint's secret-rotation grace window;
// pass both the old and new secret to VerifyEndpointWebhook and a match
// against either is accepted.
package signature

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// defaultToleranceSeconds matches the 5-minute replay-protection window
// documented in docs/api.md's own reference implementation.
const defaultToleranceSeconds = 300

// Error is returned when a signature header is missing, malformed, outside
// the timestamp tolerance, or does not match any provided secret.
type Error struct {
	msg string
}

func (e *Error) Error() string { return "scaluto/signature: " + e.msg }

func newError(format string, args ...any) *Error {
	return &Error{msg: fmt.Sprintf(format, args...)}
}

// config holds the options collected from a Verify*'s trailing Option arguments.
type config struct {
	toleranceSeconds int
}

// Option customizes signature verification.
type Option func(*config)

// WithTolerance overrides the default 5-minute (300s) clock-skew tolerance
// used to reject a stale/replayed signature.
func WithTolerance(d time.Duration) Option {
	return func(c *config) { c.toleranceSeconds = int(d.Seconds()) }
}

// VerifyRenderWebhook verifies a render webhook delivery (output.webhook_url
// on POST /v1/renders or POST /v1/documents) — signed with the API key that
// created the render.
//
// rawBody must be the exact, unparsed request body bytes your server
// received — not json.Unmarshal'd and re-marshaled, since re-encoding can
// change whitespace and no longer match the signature byte-for-byte.
// header is the X-Scaluto-Signature header value. apiKey is the API key
// that created the render (you already hold it).
func VerifyRenderWebhook(rawBody []byte, header, apiKey string, opts ...Option) error {
	return verify(rawBody, header, []string{apiKey}, opts)
}

// VerifyEndpointWebhook verifies an event delivery sent to a webhook
// endpoint created with client.Webhooks.Create — signed with that
// endpoint's own whsec_... secret.
//
// During the 24-hour grace window after RotateSecret, pass both the old
// and new secret; the header may carry a signature for either one, and
// this accepts a match against any secret given.
//
// rawBody must be the exact, unparsed request body your server received.
// header is the X-Scaluto-Signature header value. secrets is the
// endpoint's whsec_... secret(s) — one, or two during a rotation.
func VerifyEndpointWebhook(rawBody []byte, header string, secrets []string, opts ...Option) error {
	return verify(rawBody, header, secrets, opts)
}

func verify(rawBody []byte, header string, secrets []string, opts []Option) error {
	cfg := config{toleranceSeconds: defaultToleranceSeconds}
	for _, opt := range opts {
		opt(&cfg)
	}

	timestamp, signatures, err := parseSignatureHeader(header)
	if err != nil {
		return err
	}

	age := time.Now().Unix() - timestamp
	if age < 0 {
		age = -age
	}
	if age > int64(cfg.toleranceSeconds) {
		return newError("signature timestamp is %ds old, outside the %ds tolerance", age, cfg.toleranceSeconds)
	}

	signedPayload := fmt.Sprintf("%d.%s", timestamp, rawBody)
	for _, secret := range secrets {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(signedPayload))
		expected := mac.Sum(nil)

		for _, sig := range signatures {
			decoded, decodeErr := hex.DecodeString(sig)
			if decodeErr != nil {
				continue
			}
			if hmac.Equal(decoded, expected) {
				return nil
			}
		}
	}

	return newError("no signature matched the expected HMAC for any provided secret")
}

func parseSignatureHeader(header string) (timestamp int64, signatures []string, err error) {
	var timestampSet bool

	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			n, parseErr := strconv.ParseInt(kv[1], 10, 64)
			if parseErr != nil {
				return 0, nil, newError("malformed X-Scaluto-Signature header: invalid %q: %q", "t", header)
			}
			timestamp = n
			timestampSet = true
		case "v1":
			if kv[1] != "" {
				signatures = append(signatures, kv[1])
			}
		}
	}

	if !timestampSet {
		return 0, nil, newError("malformed X-Scaluto-Signature header: missing %q: %q", "t", header)
	}
	if len(signatures) == 0 {
		return 0, nil, newError("malformed X-Scaluto-Signature header: no %q value: %q", "v1", header)
	}
	return timestamp, signatures, nil
}
