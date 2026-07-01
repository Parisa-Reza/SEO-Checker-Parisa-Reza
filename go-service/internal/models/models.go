package models

// AuditRequest represents the incoming JSON body for the audit endpoint.
type AuditRequest struct {
	URL string `json:"url"`
}

// AuditResponse is the JSON payload returned by the Go service.
type AuditResponse struct {
	Success         bool          `json:"success"`
	URL             string        `json:"url"`
	SEOScore        int           `json:"seo_score"`
	Summary         Summary       `json:"summary"`
	Results         []AuditResult `json:"results"`
	Warnings        []string      `json:"warnings"`
	Recommendations []string      `json:"recommendations"`
	Crawl           *CrawlResult  `json:"crawl,omitempty"`
}

// Summary summarizes the number of checks by status.
type Summary struct {
	Pass    int `json:"pass"`
	Warning int `json:"warning"`
	Fail    int `json:"fail"`
}

// AuditResult describes a single SEO check result.
type AuditResult struct {
	Category        string   `json:"category"`
	CheckName       string   `json:"check_name"`
	Status          string   `json:"status"`
	Message         string   `json:"message"`
	Element         string   `json:"element,omitempty"`
	Location        string   `json:"location,omitempty"`
	Recommendations []string `json:"recommendations,omitempty"`
}

// CrawlResult contains the HTML and extracted page structure.
type CrawlResult struct {
	URL          string    `json:"url"`
	FinalURL     string    `json:"final_url"`
	Title        string    `json:"title"`
	HTML         string    `json:"html"`
	StatusCode   int       `json:"status_code"`
	MetaTags     []MetaTag `json:"meta_tags"`
	CanonicalURL string    `json:"canonical_url"`
	RobotsMeta   string    `json:"robots_meta"`
	SchemaJSON   []string  `json:"schema_json"`
	Headings     []Heading `json:"headings"`
	Images       []Image   `json:"images"`
	Links        []Link    `json:"links"`
	Loaded       bool      `json:"loaded"`
}

// MetaTag stores metadata extracted from the page.
type MetaTag struct {
	Name     string `json:"name,omitempty"`
	Property string `json:"property,omitempty"`
	Content  string `json:"content,omitempty"`
}

// Heading stores an extracted heading and its level.
type Heading struct {
	Level int    `json:"level"`
	Text  string `json:"text"`
}

// Image stores an image discovered on the page.
type Image struct {
	Src string `json:"src"`
	Alt string `json:"alt"`
}

// Link stores an anchor link discovered on the page.
type Link struct {
	Href string `json:"href"`
	Text string `json:"text"`
}
