// Example: rendering a multi-page template as an async document job (PDF
// and/or per-page images), and polling it to completion.
//
// Run with: SCALUTO_API_KEY=scl_live_... go run ./examples/generate_document -template 45
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/Scaluto/scaluto-go"
)

func main() {
	templateID := flag.Int("template", 0, "a multi-page template's number")
	flag.Parse()
	if *templateID == 0 {
		log.Fatal("usage: generate_document -template <number>")
	}

	client, err := scaluto.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	doc, err := client.Documents.CreateAndPoll(ctx, scaluto.CreateDocumentRequest{
		TemplateID: *templateID,
		Variables: &scaluto.DocumentVariables{
			Global: map[string]any{"brand": "Acme Co."},
		},
		Output: scaluto.DocumentOutputRequest{Modes: []string{"pdf", "images"}},
	}, scaluto.PollOptions{Interval: 2 * time.Second, Timeout: 2 * time.Minute})
	if err != nil {
		log.Fatal(err)
	}

	switch doc.Status {
	case "succeeded":
		fmt.Printf("Document %s succeeded. PDF: %v, images: %d\n", doc.ID, doc.Outputs.PDFURL, len(doc.Outputs.Images))
	case "partial":
		fmt.Printf("Document %s partially succeeded; retrying failed pages\n", doc.ID)
		doc, err = client.Documents.Retry(ctx, doc.ID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Retry queued, new status: %s\n", doc.Status)
	case "failed":
		log.Fatalf("document failed: %+v", doc.Error)
	}
}
