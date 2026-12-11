// Example: starting a bulk render run from CSV text and reporting progress.
//
// Run with: SCALUTO_API_KEY=scl_live_... go run ./examples/bulk_generation -csv ./rows.csv -template tpl_abc123
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Scaluto/scaluto-go"
)

func main() {
	csvPath := flag.String("csv", "", "path to a CSV file, 1-500 data rows")
	templateID := flag.String("template", "", "the template's tpl_... id (leave empty for an inline design)")
	flag.Parse()
	if *csvPath == "" {
		log.Fatal("usage: bulk_generation -csv <path> [-template tpl_...]")
	}

	csv, err := os.ReadFile(*csvPath)
	if err != nil {
		log.Fatal(err)
	}

	client, err := scaluto.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	job, err := client.BulkJobs.Create(ctx, scaluto.CreateBulkJobRequest{
		TemplateID: *templateID,
		FileName:   *csvPath,
		CSV:        string(csv),
	}, scaluto.WithIdempotencyKey("example-bulk-generation"))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Started bulk job %s: %d rows registered, status %s\n", job.ID, job.TotalRecords, job.Status)

	// Bulk jobs are a tracking object, not a one-call pipeline: report
	// progress as you go by polling Get yourself (there's no PollJob
	// helper — bulk jobs don't have the render/document/workflow-run async
	// create+terminal-state shape).
	job, err = client.BulkJobs.Get(ctx, job.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Rendered so far: %d/%d, failed: %d\n", job.RenderedCount, job.TotalRecords, job.FailedCount)
}
