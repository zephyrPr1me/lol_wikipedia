package main

import (
	"context"
	"fmt"
	"log"
	"lol-wikipedia/wiki"
	"os"
)

func main() {
	client := wiki.New("en")
	ctx := context.Background()

	title := "Whistling"
	if len(os.Args) > 1 {
		title = os.Args[1]
	}

	raw, err := client.Fetch(ctx, title)
	if err != nil {
		log.Fatalf("fetch: %v", err)
	}

	sections := wiki.Parse(raw)

	fmt.Printf("title: %s\n", title)
	fmt.Printf("raw size: %d bytes\n", len(raw))
	fmt.Printf("sections: %d\n\n", len(sections))

	for i, s := range sections {
		if i > 15 {
			fmt.Printf("... (%d more)\n", len(sections)-15)
			break
		}
		fmt.Printf("[%2d] level=%d title=%-30q body=%d bytes\n",
			i, s.Level, s.Title, len(s.Raw))
	}

	if history := wiki.FindSection(sections, "History"); history != nil {
		fmt.Printf("\n--- History (first 200 chars of Raw) ---\n%.200s...\n", history.Raw)
	}
}
