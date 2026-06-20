package main

import (
	"fmt"
	"os"

	"github.com/shashanksapre/web-scraper-go/internal"
)

func main() {
	argsWithoutProg := os.Args[1:]

	if len(argsWithoutProg) == 0 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	if len(argsWithoutProg) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	fmt.Printf("starting crawl of: %s\n", argsWithoutProg[0])

	pages := make(map[string]int)

	internal.CrawlPage(argsWithoutProg[0], argsWithoutProg[0], pages)

	fmt.Printf("finished crawling.\n")

	for key, value := range pages {
		fmt.Printf("%s: %d\n", key, value)
	}
}
