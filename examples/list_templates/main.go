// Example: listing templates, walking every page by hand.
//
// Run with: SCALUTO_API_KEY=scl_live_... go run ./examples/list_templates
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
	limit := 25
	page, err := client.Templates.List(ctx, scaluto.ListTemplatesParams{CursorParams: scaluto.CursorParams{Limit: &limit}})
	if err != nil {
		log.Fatal(err)
	}

	count := 0
	for {
		for _, tpl := range page.Data {
			fmt.Printf("%s %s (%dx%d)\n", tpl.ID, tpl.Name, tpl.Width, tpl.Height)
			count++
		}
		if !page.HasMore {
			break
		}
		page, err = page.NextPage(ctx)
		if err != nil {
			log.Fatal(err)
		}
	}

	fmt.Printf("%d templates total\n", count)
}
