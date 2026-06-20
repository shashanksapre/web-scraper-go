package internal

import (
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
