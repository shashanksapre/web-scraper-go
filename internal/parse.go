package internal

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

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
		pSelection := document.Find("p")
		return pSelection.FilterFunction(func(i int, s *goquery.Selection) bool {
			return s.Parent().Is("main")
		}).First().Text()
	} else {
		return ""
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
			if strings.HasPrefix(link, "/") {
				urls = append(urls, baseURL.String()+link)
			} else {
				urls = append(urls, link)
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
			if strings.HasPrefix(link, "/") {
				imageURLs = append(imageURLs, baseURL.String()+link)
			} else {
				imageURLs = append(imageURLs, link)
			}
		}
	})

	return imageURLs, nil
}
