package internal

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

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

func extractPageData(html, pageURL string) pageData {
	page := pageData{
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
