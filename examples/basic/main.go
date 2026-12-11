// Example: initializing the client and making the simplest possible call
// (the connection test a Zapier/n8n/Make integration runs, GET /v1/me).
//
// Run with: SCALUTO_API_KEY=scl_live_... go run ./examples/basic
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Scaluto/scaluto-go"
)

func main() {
	// NewClient reads SCALUTO_API_KEY from the environment when
	// scaluto.WithAPIKey isn't passed explicitly.
	client, err := scaluto.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	me, err := client.Account.Me(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Connected to workspace %q as key %q, plan %s, %d credits remaining\n",
		me.Workspace.Name, me.Key.Name, me.Plan, me.CreditsRemaining)
}
