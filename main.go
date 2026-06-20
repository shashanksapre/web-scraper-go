package main

import (
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/shashanksapre/web-scraper-go/internal"
)

func setLogging(enabled bool) {
	if enabled {
		log.SetOutput(os.Stderr)
	} else {
		log.SetOutput(io.Discard)
	}
}

func showUsage() {
	fmt.Println("Usage: ./build/crawler <base_url> <max_concurrency> <max_pages>")
}

func main() {
	setLogging(false)

	argsWithoutProg := os.Args[1:]

	if len(argsWithoutProg) == 0 {
		fmt.Println("no website provided")
		showUsage()
		os.Exit(1)
	}

	if len(argsWithoutProg) > 3 {
		fmt.Println("too many arguments provided")
		showUsage()
		os.Exit(1)
	}

	baseURL, err := url.Parse(argsWithoutProg[0])

	if err != nil {
		fmt.Println("base_url should be a valid URL")
		showUsage()
	}

	maxConcurrency, err := strconv.Atoi(argsWithoutProg[1])

	if err != nil {
		fmt.Println("max_concurrency should be an integer")
		showUsage()
	}

	maxPages, err := strconv.Atoi(argsWithoutProg[2])

	if err != nil {
		fmt.Println("max_pages should be an integer")
		showUsage()
	}

	pages := make(map[string]internal.PageData)

	crawler := internal.NewCrawler(baseURL, pages, maxConcurrency, maxPages)

	start := time.Now()

	defer func() {
		elapsed := time.Since(start)
		fmt.Printf("Time taken: %s\n", elapsed)
	}()

	fmt.Printf("starting crawl of: %s\n", baseURL)

	crawler.Wg.Add(1)
	go crawler.CrawlPage(argsWithoutProg[0])
	crawler.Wg.Wait()

	for key, value := range crawler.Pages {
		log.Printf("%s: %s\n", key, value.Heading)
	}

	fmt.Printf("finished crawling %d pages. Generating report...\n", len(crawler.Pages))

	err = internal.WriteJSONReport(crawler.Pages, "report.json")

	if err != nil {
		fmt.Printf("Error generating reports. %v\n", err)
	}
}
