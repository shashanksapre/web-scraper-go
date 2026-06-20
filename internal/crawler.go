package internal

import (
	"log"
	"net/url"
	"sync"
)

func (crwlr *crawler) addPageVisit(normalizedURL string) (isFirst bool) {
	crwlr.mu.Lock()
	defer crwlr.mu.Unlock()
	_, ok := crwlr.Pages[normalizedURL]

	if ok {
		return false
	} else {
		crwlr.Pages[normalizedURL] = pageData{}
		return true
	}
}

func (crwlr *crawler) CrawlPage(rawCurrentURL string) {
	crwlr.concurrencyControl <- struct{}{}
	defer func() {
		<-crwlr.concurrencyControl
		crwlr.Wg.Done()
	}()

	crwlr.mu.Lock()
	pagesCount := len(crwlr.Pages)
	crwlr.mu.Unlock()

	if pagesCount >= crwlr.maxPages {
		return
	}

	currentURL, err := url.Parse(rawCurrentURL)

	if err != nil {
		log.Printf("Error: parsing currentURL failed, %v\n", err)
		return
	}

	if crwlr.BaseURL.Host != currentURL.Host {
		log.Printf("base and current are not on same domain (%s), skipping.\n", crwlr.BaseURL.Host)
		return
	}

	normalizedCurrentURl, err := normalizeURL(rawCurrentURL)

	if err != nil {
		log.Printf("Error: normalising currentURL failed, %v\n", err)
		return
	}

	log.Printf("moving to %s.\n", rawCurrentURL)

	isFirst := crwlr.addPageVisit(normalizedCurrentURl)

	if isFirst {
		html, err := getHTML(rawCurrentURL)

		if err != nil {
			log.Printf("Error: parsing html from currentURL failed, %v\n", err)
			return
		}

		page := extractPageData(html, rawCurrentURL)
		crwlr.mu.Lock()
		crwlr.Pages[normalizedCurrentURl] = page
		crwlr.mu.Unlock()

		for _, link := range page.OutgoingLinks {
			crwlr.Wg.Add(1)
			go crwlr.CrawlPage(link)
		}
	} else {
		return
	}
}

func NewCrawler(baseURL *url.URL, concurrencyLimit int, pagesLimit int) *crawler {
	pages := make(map[string]pageData)

	return &crawler{
		BaseURL:            baseURL,
		Pages:              pages,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, concurrencyLimit),
		Wg:                 &sync.WaitGroup{},
		maxPages:           pagesLimit,
	}
}
