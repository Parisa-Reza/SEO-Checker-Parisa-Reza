package crawler

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"
	"golang.org/x/net/html"

	"seo-service/internal/models"
)

// Crawler handles loading a page and extracting SEO-relevant content.
type Crawler struct {
	TimeoutMS int
}

// NewCrawler creates a crawler with the specified timeout in milliseconds.
func NewCrawler(timeoutMS int) *Crawler {
	if timeoutMS <= 0 {
		timeoutMS = 30000
	}
	return &Crawler{TimeoutMS: timeoutMS}
}

// Crawl opens the URL, waits for the page to load, and extracts HTML structure.
func (c *Crawler) Crawl(rawURL string) (*models.CrawlResult, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, fmt.Errorf("url is required")
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return nil, fmt.Errorf("invalid url: %s", rawURL)
	}

	result, playwrightErr := c.crawlWithPlaywright(rawURL)
	if playwrightErr == nil {
		return result, nil
	}

	result, httpErr := c.crawlWithHTTP(rawURL)
	if httpErr == nil {
		return result, nil
	}

	return nil, fmt.Errorf("playwright crawl failed: %w; http fallback failed: %v", playwrightErr, httpErr)
}

func (c *Crawler) crawlWithPlaywright(rawURL string) (*models.CrawlResult, error) {
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to start playwright: %w", err)
	}
	defer pw.Stop()

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{Headless: playwright.Bool(true)})
	if err != nil {
		return nil, fmt.Errorf("failed to launch browser: %w", err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		return nil, fmt.Errorf("failed to create page: %w", err)
	}

	response, err := page.Goto(rawURL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
		Timeout:   playwright.Float(float64(c.TimeoutMS)),
	})
	if err != nil {
		return nil, fmt.Errorf("page load failed: %w", err)
	}

	finalURL := page.URL()
	title, err := page.Title()
	if err != nil {
		title = ""
	}

	htmlContent, err := page.Content()
	if err != nil {
		return nil, fmt.Errorf("failed to read page content: %w", err)
	}

	statusCode := 0
	if response != nil {
		statusCode = response.Status()
	}

	return buildCrawlResult(rawURL, finalURL, title, htmlContent, statusCode), nil
}

func (c *Crawler) crawlWithHTTP(rawURL string) (*models.CrawlResult, error) {
	client := &http.Client{
		Timeout: time.Duration(c.TimeoutMS) * time.Millisecond,
	}

	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; SEO-Audit-Bot/1.0)")

	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	htmlContent := string(body)
	finalURL := rawURL
	if response.Request != nil && response.Request.URL != nil {
		finalURL = response.Request.URL.String()
	}

	title := ""
	if doc, err := html.Parse(strings.NewReader(htmlContent)); err == nil {
		title = extractTitle(doc)
	}

	return buildCrawlResult(rawURL, finalURL, title, htmlContent, response.StatusCode), nil
}

func buildCrawlResult(rawURL, finalURL, title, htmlContent string, statusCode int) *models.CrawlResult {
	result := &models.CrawlResult{
		URL:        rawURL,
		FinalURL:   finalURL,
		Title:      title,
		HTML:       htmlContent,
		StatusCode: statusCode,
		Loaded:     true,
	}

	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err == nil {
		result.MetaTags = extractMetaTags(doc)
		result.CanonicalURL = extractCanonicalURL(doc)
		result.RobotsMeta = extractRobotsMeta(doc)
		result.SchemaJSON = extractSchemaOrg(doc)
		result.Headings = extractHeadings(doc)
		result.Images = extractImages(doc)
		result.Links = extractLinks(doc)
	}

	return result
}

func extractTitle(doc *html.Node) string {
	var title string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if title != "" {
			return
		}
		if n.Type == html.ElementNode && n.Data == "title" {
			title = strings.TrimSpace(textContent(n))
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return title
}

func extractMetaTags(doc *html.Node) []models.MetaTag {
	var tags []models.MetaTag
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "meta" {
			var name, property, content string
			for _, attr := range n.Attr {
				switch attr.Key {
				case "name":
					name = attr.Val
				case "property":
					property = attr.Val
				case "content":
					content = attr.Val
				}
			}
			if name != "" || property != "" {
				tags = append(tags, models.MetaTag{Name: name, Property: property, Content: content})
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return tags
}

func extractHeadings(doc *html.Node) []models.Heading {
	var headings []models.Heading
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if strings.HasPrefix(n.Data, "h") && len(n.Data) == 2 {
				level, err := strconv.Atoi(strings.TrimPrefix(n.Data, "h"))
				if err == nil && level >= 1 && level <= 6 {
					text := textContent(n)
					headings = append(headings, models.Heading{Level: level, Text: strings.TrimSpace(text)})
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return headings
}

func extractImages(doc *html.Node) []models.Image {
	var images []models.Image
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "img" {
			var src, alt string
			for _, attr := range n.Attr {
				switch attr.Key {
				case "src":
					src = attr.Val
				case "alt":
					alt = attr.Val
				}
			}
			images = append(images, models.Image{Src: src, Alt: alt})
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return images
}

func extractLinks(doc *html.Node) []models.Link {
	var links []models.Link
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			var href string
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					href = attr.Val
					break
				}
			}
			links = append(links, models.Link{Href: href, Text: strings.TrimSpace(textContent(n))})
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return links
}

func extractCanonicalURL(doc *html.Node) string {
	var canonical string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "link" {
			var rel, href string
			for _, attr := range n.Attr {
				switch attr.Key {
				case "rel":
					rel = strings.ToLower(attr.Val)
				case "href":
					href = attr.Val
				}
			}
			if rel == "canonical" && href != "" {
				canonical = href
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return canonical
}

func extractRobotsMeta(doc *html.Node) string {
	var robots string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "meta" {
			var name, content string
			for _, attr := range n.Attr {
				switch attr.Key {
				case "name":
					name = strings.ToLower(attr.Val)
				case "content":
					content = attr.Val
				}
			}
			if name == "robots" {
				robots = content
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return robots
}

func extractSchemaOrg(doc *html.Node) []string {
	var scripts []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "script" {
			var typ string
			for _, attr := range n.Attr {
				if attr.Key == "type" {
					typ = strings.ToLower(attr.Val)
					break
				}
			}
			if typ == "application/ld+json" {
				scripts = append(scripts, strings.TrimSpace(textContent(n)))
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return scripts
}

func textContent(n *html.Node) string {
	var parts []string
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			parts = append(parts, node.Data)
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(parts, " ")
}
