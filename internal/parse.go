package internal

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	URL            string
	Heading        string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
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

func CrawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	baseURL, err := url.Parse(rawBaseURL)

	if err != nil {
		fmt.Printf("Error: parsing baseURL failed, %v\n", err)
		return
	}

	currentURL, err := url.Parse(rawCurrentURL)

	if err != nil {
		fmt.Printf("Error: parsing currentURL failed, %v\n", err)
		return
	}

	if baseURL.Host != currentURL.Host {
		fmt.Printf("base and current are not on same domain (%s), skipping.\n", baseURL.Host)
		return
	}

	normalizedCurrentURl, err := normalizeURL(rawCurrentURL)

	if err != nil {
		fmt.Printf("Error: normalising currentURL failed, %v\n", err)
		return
	}

	fmt.Printf("moving to %s.\n", rawCurrentURL)

	_, ok := pages[normalizedCurrentURl]

	if ok {
		pages[normalizedCurrentURl]++
		return
	} else {
		pages[normalizedCurrentURl] = 1
	}

	html, err := getHTML(rawCurrentURL)

	if err != nil {
		fmt.Printf("Error: parsing html from currentURL failed, %v\n", err)
		return
	}

	fmt.Printf("retrieved html from %s\n", rawCurrentURL)

	links, err := getURLsFromHTML(html, currentURL)

	fmt.Printf("retrieved links from currentURL. %v\n", links)

	if err != nil {
		fmt.Printf("Error: getting URLs from currentURL failed, %v\n", err)
		return
	}

	for _, link := range links {
		CrawlPage(rawBaseURL, link, pages)
	}
}
