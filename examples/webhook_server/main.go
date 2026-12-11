// Example: an net/http server verifying both of Scaluto's webhook signing
// schemes — render webhooks (output.webhook_url) on /render-webhook, and
// webhook endpoint deliveries (client.Webhooks.Create) on /webhook-endpoint.
//
// Run with:
//
//	SCALUTO_API_KEY=scl_live_... SCALUTO_WEBHOOK_SECRET=whsec_... go run ./examples/webhook_server
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/Scaluto/scaluto-go/signature"
)

func main() {
	apiKey := os.Getenv("SCALUTO_API_KEY")
	webhookSecret := os.Getenv("SCALUTO_WEBHOOK_SECRET")

	http.HandleFunc("/render-webhook", func(w http.ResponseWriter, r *http.Request) {
		rawBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "could not read body", http.StatusBadRequest)
			return
		}

		if err := signature.VerifyRenderWebhook(rawBody, r.Header.Get("X-Scaluto-Signature"), apiKey); err != nil {
			log.Printf("render webhook signature verification failed: %v", err)
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		log.Printf("render webhook: %s %s", r.Header.Get("X-Scaluto-Event"), string(rawBody))
		w.WriteHeader(http.StatusOK)
	})

	http.HandleFunc("/webhook-endpoint", func(w http.ResponseWriter, r *http.Request) {
		rawBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "could not read body", http.StatusBadRequest)
			return
		}

		// During a secret rotation's 24h grace window, pass both the current
		// and previous secret here — a match against either is accepted.
		if err := signature.VerifyEndpointWebhook(rawBody, r.Header.Get("X-Scaluto-Signature"), []string{webhookSecret}); err != nil {
			log.Printf("webhook endpoint signature verification failed: %v", err)
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		log.Printf("webhook delivery %s: %s %s", r.Header.Get("X-Scaluto-Delivery"), r.Header.Get("X-Scaluto-Event"), string(rawBody))
		w.WriteHeader(http.StatusOK)
	})

	addr := ":8080"
	fmt.Printf("listening on %s (POST /render-webhook, /webhook-endpoint)\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
