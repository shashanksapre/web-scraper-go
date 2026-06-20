package internal

import (
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

type Crawler struct {
	Pages              map[string]PageData
	BaseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	Wg                 *sync.WaitGroup
	maxPages           int
}

func normalizeURL(urlString string) (string, error) {
	parsedURL, err := url.Parse(urlString)

	if err != nil {
		return "", err
	}

	return parsedURL.Host + parsedURL.Path, nil
}

func getHeadingFromHTML(html string) string {
	document, err := goquery.NewDocumentFromReader(strings.NewReader(html))

	if err != nil {
		return ""
	}

	h1Selection := document.Find("h1")
	h1Content := h1Selection.Text()

	if h1Content == "" {
		h2Selection := document.Find("h2")
		h2Content := h2Selection.Text()
		return h2Content
	} else {
		return h1Content
	}
}

func getFirstParagraphFromHTML(html string) string {
	document, err := goquery.NewDocumentFromReader(strings.NewReader(html))

	if err != nil {
		return ""
	}

	mainSelection := document.Find("main")

	if mainSelection.Length() != 0 {
		return strings.TrimSpace(mainSelection.Find("p").First().Text())
	} else {
		return strings.TrimSpace(document.Find("p").First().Text())
	}
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	document, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))

	if err != nil {
		return nil, err
	}

	urls := make([]string, 0)
	anchors := document.Find("a[href]")

	if anchors.Length() == 0 {
		return urls, nil
	}

	anchors.Each(func(_ int, s *goquery.Selection) {
		link, ok := s.Attr("href")

		if ok {
			resolvedURL, err := baseURL.Parse(link)

			if err == nil {
				urls = append(urls, resolvedURL.String())
			}
		}
	})

	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	document, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))

	if err != nil {
		return nil, err
	}

	imageURLs := make([]string, 0)
	images := document.Find("img")

	if images.Length() == 0 {
		return imageURLs, nil
	}

	images.Each(func(_ int, s *goquery.Selection) {
		link, ok := s.Attr("src")

		if ok {
			resolvedURL, err := baseURL.Parse(link)

			if err == nil {
				imageURLs = append(imageURLs, resolvedURL.String())
			}
		}
	})

	return imageURLs, nil
}

func extractPageData(html, pageURL string) PageData {
	page := PageData{
		URL:            pageURL,
		Heading:        "",
		FirstParagraph: "",
		OutgoingLinks:  nil,
		ImageURLs:      nil,
	}

	parsedURL, err := url.Parse(pageURL)

	if err != nil {
		return page
	}

	page.Heading = getHeadingFromHTML(html)
	page.FirstParagraph = getFirstParagraphFromHTML(html)

	if anchorLinks, err := getURLsFromHTML(html, parsedURL); err == nil {
		page.OutgoingLinks = anchorLinks
	}

	if imageLinks, err := getImagesFromHTML(html, parsedURL); err == nil {
		page.ImageURLs = imageLinks
	}

	return page
}

func getHTML(rawURL string) (string, error) {
	req, err := http.NewRequest("GET", rawURL, nil)

	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "BootCrawler/1.0")
	client := http.Client{}
	res, err := client.Do(req)

	if err != nil {
		return "", err
	}

	if res.StatusCode != 200 {
		return "", errors.New("Non-success status code received")
	}

	if !strings.HasPrefix(res.Header.Get("content-type"), "text/html") {
		return "", errors.New("Non-html content received")
	}

	data, err := io.ReadAll(res.Body)

	if err != nil {
		return "", err
	}

	return string(data), nil
}

func (crwlr *Crawler) addPageVisit(normalizedURL string) (isFirst bool) {
	crwlr.mu.Lock()
	defer crwlr.mu.Unlock()
	_, ok := crwlr.Pages[normalizedURL]

	if ok {
		return false
	} else {
		crwlr.Pages[normalizedURL] = PageData{}
		return true
	}
}

func (crwlr *Crawler) CrawlPage(rawCurrentURL string) {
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

func NewCrawler(baseURL *url.URL, pages map[string]PageData, concurrencyLimit int, pagesLimit int) *Crawler {
	return &Crawler{
		BaseURL:            baseURL,
		Pages:              pages,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, concurrencyLimit),
		Wg:                 &sync.WaitGroup{},
		maxPages:           pagesLimit,
	}
}
