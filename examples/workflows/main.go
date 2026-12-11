// Example: creating a workflow and triggering a run.
//
// Run with: SCALUTO_API_KEY=scl_live_... go run ./examples/workflows -template tpl_abc123
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/Scaluto/scaluto-go"
)

func main() {
	templateID := flag.String("template", "", "the template's tpl_... id")
	flag.Parse()
	if *templateID == "" {
		log.Fatal("usage: workflows -template tpl_...")
	}

	client, err := scaluto.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	wf, err := client.Workflows.Create(ctx, scaluto.SaveWorkflowRequest{
		Name:                  "Daily leaderboard image (example)",
		TemplateID:            *templateID,
		Trigger:               scaluto.WorkflowTriggerManual,
		DestinationWebhookURL: "https://example.com/hooks/leaderboard",
	}, scaluto.WithIdempotencyKey("example-workflow-create"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created workflow %s (enabled=%v)\n", wf.ID, wf.Enabled)

	run, err := client.Workflows.Runs.TriggerAndPoll(ctx, wf.ID, scaluto.TriggerWorkflowRequest{
		Data: map[string]string{"player": "ada"},
	}, scaluto.PollOptions{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Run %s finished with status %s\n", run.ID, run.Status)

	if err := client.Workflows.Delete(ctx, wf.ID); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Cleaned up example workflow")
}
