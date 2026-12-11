// Example: branching on every documented error type without string-matching.
//
// Run with: SCALUTO_API_KEY=scl_live_... go run ./examples/error_handling
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Scaluto/scaluto-go"
)

func main() {
	client, err := scaluto.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	_, err = client.Renders.Create(ctx, scaluto.CreateRenderRequest{TemplateID: "tpl_does_not_exist"})
	reportError(err)
}

func reportError(err error) {
	switch {
	case err == nil:
		fmt.Println("no error")
	case scaluto.IsNotFoundError(err):
		fmt.Println("template not found")
	case scaluto.IsInvalidRequestError(err):
		apiErr, _ := scaluto.IsAPIError(err)
		param := "(none)"
		if apiErr.Param != nil {
			param = *apiErr.Param
		}
		fmt.Printf("invalid request: %s (param: %s)\n", apiErr.Message, param)
	case scaluto.IsInsufficientCreditsError(err):
		fmt.Println("insufficient credits — nothing was charged")
	case scaluto.IsPermissionError(err):
		fmt.Println("the key or role lacks the needed scope")
	case scaluto.IsConflictError(err):
		fmt.Println("conflict — duplicate external_id, idempotency key reuse, or similar")
	case scaluto.IsRateLimitError(err):
		apiErr, _ := scaluto.IsAPIError(err)
		fmt.Printf("rate limited; retry after %v\n", apiErr.RetryAfter)
	case scaluto.IsServerError(err):
		fmt.Println("something broke on Scaluto's side, or the render itself failed/timed out")
	case scaluto.IsTimeoutError(err):
		fmt.Println("the request (or a Poll) exceeded its timeout")
	case scaluto.IsNetworkError(err):
		fmt.Println("never reached the API at all")
	default:
		if apiErr, ok := scaluto.IsAPIError(err); ok {
			fmt.Printf("some other documented error: code=%s status=%d\n", apiErr.Code, apiErr.StatusCode)
		} else {
			fmt.Printf("unexpected error: %v\n", err)
		}
	}
}
