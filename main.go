package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/zephyrPr1me/lol_wikipedia/wiki"
	"log"
	"os"
	"strings"
)

func main() {
	lang := flag.String("lang", "en", "Wikipedia language code")
	format := flag.String("format", "text", "output format: text or json")
	skipTail := flag.Bool("skip-tail", false, "omit tail sections (See also, References, External links, ...)")
	sectionsArg := flag.String("sections", "", "comma-separated section slugs to include (e.g. lead,history)")
	flag.Parse()

	title := "Whistling"
	if flag.NArg() > 0 {
		title = flag.Arg(0)
	}

	client := wiki.New(*lang)
	raw, err := client.Fetch(context.Background(), title)
	if err != nil {
		log.Fatalf("fetch: %v", err)
	}

	article := wiki.FinalizeArticle(title, wiki.Parse(raw))
	if *sectionsArg != "" {
		article = article.SelectSections(strings.Split(*sectionsArg, ",")...)
	}

	switch *format {
	case "json":
		out, err := article.ToJSON()
		if err != nil {
			log.Fatalf("json: %v", err)
		}
		fmt.Println(string(out))
	case "text":
		fmt.Println(article.PlainText(*skipTail))
	default:
		fmt.Fprintf(os.Stderr, "unknown format %q (expected text or json)\n", *format)
		os.Exit(2)
	}
}
