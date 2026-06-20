package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/shashanksapre/web-scraper-go/internal"
)

func SetLogging(enabled bool) {
	if enabled {
		log.SetOutput(os.Stderr)
	} else {
		log.SetOutput(io.Discard)
	}
}

func main() {
	SetLogging(false)

	argsWithoutProg := os.Args[1:]

	if len(argsWithoutProg) == 0 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	if len(argsWithoutProg) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	start := time.Now()

	defer func() {
		elapsed := time.Since(start)
		fmt.Printf("Time taken: %s\n", elapsed)
	}()

	baseURL := argsWithoutProg[0]

	pages := make(map[string]internal.PageData)

	crawler, err := internal.NewCrawler(baseURL, pages, 10)

	if err != nil {
		fmt.Printf("Error: parsing url failed. %v\n", err)
	}

	fmt.Printf("starting crawl of: %s\n", baseURL)

	crawler.Wg.Add(1)
	go crawler.CrawlPage(baseURL)
	crawler.Wg.Wait()

	for key, value := range crawler.Pages {
		log.Printf("%s: %s\n", key, value.Heading)
	}

	fmt.Printf("finished crawling. %d pages\n", len(crawler.Pages))
}
