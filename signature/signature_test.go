package signature

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
)

func sign(secret string, timestamp int64, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.%s", timestamp, body)))
	return hex.EncodeToString(mac.Sum(nil))
}

func header(timestamp int64, sigs ...string) string {
	h := fmt.Sprintf("t=%d", timestamp)
	for _, s := range sigs {
		h += ",v1=" + s
	}
	return h
}

func TestVerifyRenderWebhook_Valid(t *testing.T) {
	const apiKey = "scl_live_abc"
	const body = `{"id":"rnd_1","status":"completed"}`
	now := time.Now().Unix()
	sig := sign(apiKey, now, body)

	if err := VerifyRenderWebhook([]byte(body), header(now, sig), apiKey); err != nil {
		t.Fatalf("expected a valid signature to verify, got: %v", err)
	}
}

func TestVerifyRenderWebhook_TamperedBody(t *testing.T) {
	const apiKey = "scl_live_abc"
	now := time.Now().Unix()
	sig := sign(apiKey, now, `{"id":"rnd_1","status":"completed"}`)

	tampered := `{"id":"rnd_1","status":"failed"}`
	if err := VerifyRenderWebhook([]byte(tampered), header(now, sig), apiKey); err == nil {
		t.Fatal("expected a tampered body to fail verification")
	}
}

func TestVerifyRenderWebhook_WrongKey(t *testing.T) {
	const body = `{"id":"rnd_1"}`
	now := time.Now().Unix()
	sig := sign("scl_live_correct", now, body)

	if err := VerifyRenderWebhook([]byte(body), header(now, sig), "scl_live_wrong"); err == nil {
		t.Fatal("expected verification against the wrong key to fail")
	}
}

func TestVerifyRenderWebhook_StaleTimestamp(t *testing.T) {
	const apiKey = "scl_live_abc"
	const body = `{"id":"rnd_1"}`
	old := time.Now().Add(-10 * time.Minute).Unix()
	sig := sign(apiKey, old, body)

	err := VerifyRenderWebhook([]byte(body), header(old, sig), apiKey)
	if err == nil {
		t.Fatal("expected a stale timestamp (outside the default 300s tolerance) to fail")
	}

	// A caller who explicitly widens the tolerance should accept the same signature.
	if err := VerifyRenderWebhook([]byte(body), header(old, sig), apiKey, WithTolerance(1*time.Hour)); err != nil {
		t.Fatalf("expected a widened tolerance to accept the same signature, got: %v", err)
	}
}

func TestVerifyRenderWebhook_MalformedHeader(t *testing.T) {
	cases := []string{
		"",
		"t=not-a-number,v1=abc",
		"v1=abc",  // missing t
		"t=12345", // missing v1
		"garbage",
	}
	now := time.Now().Unix()
	for _, h := range cases {
		h := h
		t.Run(h, func(t *testing.T) {
			err := VerifyRenderWebhook([]byte("{}"), h, "key")
			if err == nil {
				t.Errorf("expected header %q to be rejected", h)
			}
			_ = now
		})
	}
}

func TestVerifyEndpointWebhook_Valid(t *testing.T) {
	const secret = "whsec_abc123"
	const body = `{"type":"render.completed"}`
	now := time.Now().Unix()
	sig := sign(secret, now, body)

	if err := VerifyEndpointWebhook([]byte(body), header(now, sig), []string{secret}); err != nil {
		t.Fatalf("expected a valid signature to verify, got: %v", err)
	}
}

func TestVerifyEndpointWebhook_WrongSecret(t *testing.T) {
	const body = `{"type":"render.completed"}`
	now := time.Now().Unix()
	sig := sign("whsec_correct", now, body)

	if err := VerifyEndpointWebhook([]byte(body), header(now, sig), []string{"whsec_wrong"}); err == nil {
		t.Fatal("expected verification against the wrong secret to fail")
	}
}

func TestVerifyEndpointWebhook_SecretRotationGraceWindow(t *testing.T) {
	const oldSecret = "whsec_old"
	const newSecret = "whsec_new"
	const body = `{"type":"render.completed"}`
	now := time.Now().Unix()

	// During the 24h grace window, the delivery may be signed with either
	// secret; the header can carry two v1 values (one per secret).
	oldSig := sign(oldSecret, now, body)
	newSig := sign(newSecret, now, body)
	twoSigHeader := header(now, oldSig, newSig)

	if err := VerifyEndpointWebhook([]byte(body), twoSigHeader, []string{newSecret, oldSecret}); err != nil {
		t.Fatalf("expected a match against either secret to verify, got: %v", err)
	}

	// Also works with a single v1 value signed by the old secret, as long as
	// both secrets are passed in to check against.
	oldOnlyHeader := header(now, oldSig)
	if err := VerifyEndpointWebhook([]byte(body), oldOnlyHeader, []string{newSecret, oldSecret}); err != nil {
		t.Fatalf("expected the old secret to still verify during the grace window, got: %v", err)
	}

	// A secret that isn't current or outgoing must not verify.
	if err := VerifyEndpointWebhook([]byte(body), oldOnlyHeader, []string{newSecret}); err == nil {
		t.Fatal("expected verification to fail when the matching secret isn't provided")
	}
}

func TestVerifyEndpointWebhook_TamperedBody(t *testing.T) {
	const secret = "whsec_abc"
	now := time.Now().Unix()
	sig := sign(secret, now, `{"a":1}`)

	if err := VerifyEndpointWebhook([]byte(`{"a":2}`), header(now, sig), []string{secret}); err == nil {
		t.Fatal("expected a tampered body to fail verification")
	}
}
