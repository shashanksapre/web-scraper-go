package internal

import (
	"net/url"
	"sync"
)

// PageData holds everything extracted from a single crawled page.
type pageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

// Crawler tracks crawl state and enforces concurrency/page limits.
type crawler struct {
	Pages              map[string]pageData
	BaseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	Wg                 *sync.WaitGroup
	maxPages           int
}
