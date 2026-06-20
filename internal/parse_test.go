package internal

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name          string
		inputURL      string
		expected      string
		errorContains string // Empty string means no error expected
	}{
		{
			name:     "remove scheme",
			inputURL: "https://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:          "invalid url",
			inputURL:      "://invalid-url",
			expected:      "",
			errorContains: "missing protocol scheme",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)

			// Handle error cases
			if tc.errorContains != "" {
				if err == nil {
					t.Errorf("Test %v - '%s' FAIL: expected error containing '%s', got nil", i, tc.name, tc.errorContains)
					return
				}
				if !strings.Contains(err.Error(), tc.errorContains) {
					t.Errorf("Test %v - '%s' FAIL: expected error to contain '%s', got '%v'", i, tc.name, tc.errorContains, err)
					return
				}
				return // Error was expected and received, test passes for this case
			}

			// Handle success cases
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}

			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetHeadingFromHTML(t *testing.T) {
	tests := []struct {
		name          string
		inputHTML     string
		expected      string
		errorContains string // Empty string means no error expected
	}{
		{
			name: "extract heading 1",
			inputHTML: `<html>
							<body>
								<h1>Welcome to Boot.dev</h1>
								<main>
									<p>Learn to code by building real projects.</p>
									<p>This is the second paragraph.</p>
								</main>
							</body>
						</html>`,
			expected: "Welcome to Boot.dev",
		},
		{
			name: "extract heading 2",
			inputHTML: `<html>
							<body>
								<h2>Welcome to Boot.dev</h2>
								<main>
									<p>Learn to code by building real projects.</p>
									<p>This is the second paragraph.</p>
								</main>
							</body>
						</html>`,
			expected: "Welcome to Boot.dev",
		},
		{
			name:      "missing header",
			inputHTML: "<html/>",
			expected:  "",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getHeadingFromHTML(tc.inputHTML)

			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name          string
		inputHTML     string
		expected      string
		errorContains string // Empty string means no error expected
	}{
		{
			name: "extract first paragraph",
			inputHTML: `<html>
							<body>
								<h1>Welcome to Boot.dev</h1>
								<main>
									<p>Learn to code by building real projects.</p>
									<p>This is the second paragraph.</p>
								</main>
							</body>
						</html>`,
			expected: "Learn to code by building real projects.",
		},
		{
			name:      "missing paragraph",
			inputHTML: "<html/>",
			expected:  "",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.inputHTML)

			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLsFromHTMLAbsolute(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><a href="https://crawler-test.com"><span>Boot.dev</span></a></body></html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
		t.Errorf("couldn't parse input URL: %v", err)
		return
	}

	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLRelative(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><a href="/blog"><span>Blog</span></a></body></html>`

	baseURL, err := url.Parse(inputURL)

	if err != nil {
		t.Errorf("couldn't parse input URL: %v", err)
		return
	}

	actual, err := getURLsFromHTML(inputBody, baseURL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com/blog"}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLEmpty(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><span>Hello There!</span></body></html>`

	baseURL, err := url.Parse(inputURL)

	if err != nil {
		t.Errorf("couldn't parse input URL: %v", err)
		return
	}

	actual, err := getURLsFromHTML(inputBody, baseURL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLRelative(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><img src="/logo.png" alt="Logo"></body></html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
		t.Errorf("couldn't parse input URL: %v", err)
		return
	}

	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://crawler-test.com/logo.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLAbsolulte(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body><img src="https://avatars.com/logo.png" alt="Logo"></body></html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
		t.Errorf("couldn't parse input URL: %v", err)
		return
	}

	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://avatars.com/logo.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLEmpty(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>Too broke for images</body></html>`

	baseURL, err := url.Parse(inputURL)
	if err != nil {
		t.Errorf("couldn't parse input URL: %v", err)
		return
	}

	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestExtractPageData(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com",
		Heading:        "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{"https://crawler-test.com/link1"},
		ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}
