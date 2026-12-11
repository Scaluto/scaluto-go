// Example: rendering an image from a template, synchronously.
//
// Run with: SCALUTO_API_KEY=scl_live_... go run ./examples/render_image -template 12
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/Scaluto/scaluto-go"
)

func main() {
	templateID := flag.Int("template", 0, "the template's number, shown in the editor's API tab")
	flag.Parse()
	if *templateID == 0 {
		log.Fatal("usage: render_image -template <number>")
	}

	client, err := scaluto.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	render, err := client.Renders.Create(ctx, scaluto.CreateRenderRequest{
		TemplateID: *templateID,
		Modifications: map[string]any{
			"title": map[string]any{"text": "Launch day", "color": "#ffffff", "font_size": 64},
		},
		Output:     &scaluto.RenderOutputOptions{Format: "png"},
		ExternalID: "example-render-image",
	}, scaluto.WithIdempotencyKey("example-render-image-run"))
	if err != nil {
		log.Fatal(err)
	}

	// A sync request can still come back "processing" if the render hasn't
	// finished within the server's 30s wait — poll until it's done.
	if render.Status == "processing" {
		render, err = client.Renders.PollRender(ctx, render.ID, scaluto.PollOptions{})
		if err != nil {
			log.Fatal(err)
		}
	}

	if render.Status == "failed" {
		log.Fatalf("render failed: %+v", render.Error)
	}

	fmt.Printf("Rendered %s: %s (ignored: %v)\n", render.ID, *render.URL, render.IgnoredModifications)
}
