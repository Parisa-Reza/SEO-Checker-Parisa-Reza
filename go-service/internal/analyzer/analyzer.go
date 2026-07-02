package analyzer

import (
	"net/url"
	"strings"

	"seo-service/internal/models"
)

// AnalysisRuleResult describes a single SEO rule evaluation.
type AnalysisRuleResult struct {
	Category        string   `json:"category"`
	CheckName       string   `json:"check_name"`
	Status          string   `json:"status"`
	Message         string   `json:"message"`
	Element         string   `json:"element,omitempty"`
	Location        string   `json:"location,omitempty"`
	Recommendations []string `json:"recommendations,omitempty"`
}

// Analyzer runs SEO rule checks against crawl output.
type Analyzer struct {
	BaseURL *url.URL
}

// NewAnalyzer creates a new analyzer for the given base URL.
func NewAnalyzer(baseURL string) (*Analyzer, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	return &Analyzer{BaseURL: parsed}, nil
}

// Analyze evaluates the crawl result against SEO checks.
func (a *Analyzer) Analyze(crawl *models.CrawlResult) []models.AuditResult {
	var results []models.AuditResult

	results = append(results, a.checkTitle(crawl))
	results = append(results, a.checkMetaDescription(crawl))
	results = append(results, a.checkCanonical(crawl))
	results = append(results, a.checkHeadings(crawl))
	results = append(results, a.checkImageAlts(crawl))
	results = append(results, a.checkOpenGraph(crawl))
	results = append(results, a.checkTwitterCards(crawl))
	results = append(results, a.checkSchemaOrg(crawl))
	results = append(results, a.checkLinks(crawl))
	results = append(results, a.checkRobotsMeta(crawl))
	results = append(results, a.checkAccessibility(crawl))
	results = append(results, a.checkBrokenLinks(crawl))
	results = append(results, a.checkPerformanceMetrics(crawl))
	results = append(results, a.checkLighthouseSEO(crawl))

	return results
}

func (a *Analyzer) checkTitle(crawl *models.CrawlResult) models.AuditResult {
	status := "fail"
	message := "Page title is missing or empty."
	recommendations := []string{"Add a descriptive <title> tag to the page."}
	if strings.TrimSpace(crawl.Title) != "" {
		status = "pass"
		message = "Page title is present."
		recommendations = nil
	}
	return models.AuditResult{
		Category:        "title",
		CheckName:       "page_title",
		Status:          status,
		Message:         message,
		Element:         "title",
		Location:        "head",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkMetaDescription(crawl *models.CrawlResult) models.AuditResult {
	var desc string
	for _, tag := range crawl.MetaTags {
		if strings.EqualFold(tag.Name, "description") {
			desc = strings.TrimSpace(tag.Content)
			break
		}
	}

	status := "fail"
	message := "Meta description is missing."
	recommendations := []string{"Add a meta description using <meta name=\"description\" content=\"...\">."}
	if desc != "" {
		status = "pass"
		message = "Meta description is present."
		recommendations = nil
		if len(desc) < 50 {
			status = "warning"
			message = "Meta description is too short."
			recommendations = []string{"Make the meta description more descriptive and at least 50 characters long."}
		}
	}

	return models.AuditResult{
		Category:        "meta",
		CheckName:       "meta_description",
		Status:          status,
		Message:         message,
		Element:         "meta[name=description]",
		Location:        "head",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkCanonical(crawl *models.CrawlResult) models.AuditResult {
	status := "warning"
	message := "Canonical URL is missing or invalid."
	recommendations := []string{"Add a canonical URL using <link rel=\"canonical\" href=\"...\">."}
	if crawl.CanonicalURL != "" {
		status = "pass"
		message = "Canonical URL is present."
		recommendations = nil
	}
	return models.AuditResult{
		Category:        "canonical",
		CheckName:       "canonical_url",
		Status:          status,
		Message:         message,
		Element:         "link[rel=canonical]",
		Location:        "head",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkHeadings(crawl *models.CrawlResult) models.AuditResult {
	h1Count := 0
	for _, item := range crawl.Headings {
		if item.Level == 1 {
			h1Count++
		}
	}

	status := "pass"
	message := "Heading structure looks reasonable."
	recommendations := []string{}
	if h1Count == 0 {
		status = "fail"
		message = "No H1 heading found."
		recommendations = []string{"Include one H1 heading to describe the main page topic."}
	} else if h1Count > 1 {
		status = "warning"
		message = "Multiple H1 headings found."
		recommendations = []string{"Use a single H1 heading and move secondary headings to H2 or lower."}
	}

	return models.AuditResult{
		Category:        "headings",
		CheckName:       "heading_hierarchy",
		Status:          status,
		Message:         message,
		Element:         "h1",
		Location:        "body",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkImageAlts(crawl *models.CrawlResult) models.AuditResult {
	missing := 0
	for _, image := range crawl.Images {
		if strings.TrimSpace(image.Alt) == "" {
			missing++
		}
	}

	status := "pass"
	message := "All images have alt attributes."
	recommendations := []string{}
	if missing > 0 {
		status = "warning"
		message = "Some images are missing alt attributes."
		recommendations = []string{"Add meaningful alt text to images for better accessibility and SEO."}
	}

	return models.AuditResult{
		Category:        "images",
		CheckName:       "image_alt_attributes",
		Status:          status,
		Message:         message,
		Element:         "img",
		Location:        "body",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkOpenGraph(crawl *models.CrawlResult) models.AuditResult {
	hasOG := false
	for _, tag := range crawl.MetaTags {
		if strings.HasPrefix(strings.ToLower(tag.Property), "og:") {
			hasOG = true
			break
		}
	}

	status := "warning"
	message := "Open Graph metadata is missing."
	recommendations := []string{"Add Open Graph tags such as og:title, og:description, and og:image."}
	if hasOG {
		status = "pass"
		message = "Open Graph metadata is present."
		recommendations = nil
	}

	return models.AuditResult{
		Category:        "open_graph",
		CheckName:       "open_graph_metadata",
		Status:          status,
		Message:         message,
		Element:         "meta[property^=og:]",
		Location:        "head",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkTwitterCards(crawl *models.CrawlResult) models.AuditResult {
	hasTwitter := false
	for _, tag := range crawl.MetaTags {
		if strings.HasPrefix(strings.ToLower(tag.Name), "twitter:") {
			hasTwitter = true
			break
		}
	}

	status := "warning"
	message := "Twitter Card metadata is missing."
	recommendations := []string{"Add Twitter Card tags such as twitter:card and twitter:title."}
	if hasTwitter {
		status = "pass"
		message = "Twitter Card metadata is present."
		recommendations = nil
	}

	return models.AuditResult{
		Category:        "twitter_cards",
		CheckName:       "twitter_card_metadata",
		Status:          status,
		Message:         message,
		Element:         "meta[name^=twitter:]",
		Location:        "head",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkSchemaOrg(crawl *models.CrawlResult) models.AuditResult {
	status := "warning"
	message := "Schema.org structured data is missing."
	recommendations := []string{"Add schema.org JSON-LD markup inside <script type=\"application/ld+json\">."}
	if len(crawl.SchemaJSON) > 0 {
		status = "pass"
		message = "Schema.org structured data is present."
		recommendations = nil
	}

	return models.AuditResult{
		Category:        "structured_data",
		CheckName:       "schema_org",
		Status:          status,
		Message:         message,
		Element:         "script[type=application/ld+json]",
		Location:        "head",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkLinks(crawl *models.CrawlResult) models.AuditResult {
	internal := 0
	external := 0
	for _, link := range crawl.Links {
		if link.Href == "" {
			continue
		}
		parsed, err := url.Parse(link.Href)
		if err != nil {
			continue
		}
		if parsed.Host == "" || parsed.Host == a.BaseURL.Host {
			internal++
		} else {
			external++
		}
	}

	status := "pass"
	message := "Links are present on the page."
	if internal == 0 {
		status = "warning"
		message = "No internal links detected."
	} else if external == 0 {
		status = "warning"
		message = "No external links detected."
	}

	return models.AuditResult{
		Category:        "links",
		CheckName:       "internal_external_links",
		Status:          status,
		Message:         message,
		Element:         "a",
		Location:        "body",
		Recommendations: []string{"Include both internal and external links when appropriate for SEO."},
	}
}

func (a *Analyzer) checkRobotsMeta(crawl *models.CrawlResult) models.AuditResult {
	status := "warning"
	message := "Robots meta tag is missing."
	recommendations := []string{"Add <meta name=\"robots\" content=\"index,follow\"> if the page should be indexed."}
	if crawl.RobotsMeta != "" {
		status = "pass"
		message = "Robots meta tag is present."
		recommendations = nil
	}

	return models.AuditResult{
		Category:        "robots",
		CheckName:       "robots_meta",
		Status:          status,
		Message:         message,
		Element:         "meta[name=robots]",
		Location:        "head",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkAccessibility(crawl *models.CrawlResult) models.AuditResult {
	missing := 0
	for _, image := range crawl.Images {
		if strings.TrimSpace(image.Alt) == "" {
			missing++
		}
	}

	status := "pass"
	message := "Accessibility checks related to images passed."
	if missing > 0 {
		status = "warning"
		message := "Some images are missing alt text, which impacts accessibility."
		_ = message
	}

	return models.AuditResult{
		Category:        "accessibility",
		CheckName:       "image_alt_accessibility",
		Status:          status,
		Message:         message,
		Element:         "img",
		Location:        "body",
		Recommendations: []string{"Provide alt text for all meaningful images to improve accessibility."},
	}
}

func (a *Analyzer) checkBrokenLinks(crawl *models.CrawlResult) models.AuditResult {
	broken := 0
	for _, link := range crawl.Links {
		href := strings.TrimSpace(link.Href)
		if href == "" {
			continue
		}
		if strings.HasPrefix(href, "#") || strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "tel:") {
			continue
		}
		parsed, err := url.Parse(href)
		if err != nil {
			broken++
			continue
		}
		if parsed.Host == "" {
			continue
		}
		if parsed.Host != a.BaseURL.Host {
			continue
		}
		if strings.Contains(strings.ToLower(link.Text), "broken") {
			broken++
		}
	}

	status := "pass"
	message := "No obvious broken-link indicators were found."
	if broken > 0 {
		status = "warning"
		message = "Some links may be broken or unresolved."
	}

	return models.AuditResult{
		Category:        "links",
		CheckName:       "broken_links",
		Status:          status,
		Message:         message,
		Element:         "a",
		Location:        "body",
		Recommendations: []string{"Validate internal links and remove or fix any dead URLs."},
	}
}

func (a *Analyzer) checkPerformanceMetrics(crawl *models.CrawlResult) models.AuditResult {
	status := "warning"
	message := "Performance metrics are not available from the crawl output."
	recommendations := []string{"Optimize page size, compress images, and reduce render-blocking resources."}
	if crawl.HTML != "" {
		status = "warning"
		message = "Basic performance signals are available, but full Lighthouse data is not included in the crawl."
		recommendations = []string{"Improve page speed by compressing images, reducing scripts, and enabling caching."}
	}

	return models.AuditResult{
		Category:        "performance",
		CheckName:       "performance_metrics",
		Status:          status,
		Message:         message,
		Element:         "html",
		Location:        "page",
		Recommendations: recommendations,
	}
}

func (a *Analyzer) checkLighthouseSEO(crawl *models.CrawlResult) models.AuditResult {
	status := "warning"
	message := "Lighthouse SEO best practices were not fully evaluated in this crawl."
	recommendations := []string{"Add title, meta description, canonical, and structured data to improve Lighthouse SEO scores."}
	if crawl.Title != "" && crawl.CanonicalURL != "" && len(crawl.SchemaJSON) > 0 {
		status = "pass"
		message = "Basic Lighthouse-style SEO best practices appear to be in place."
		recommendations = nil
	}

	return models.AuditResult{
		Category:        "lighthouse",
		CheckName:       "lighthouse_seo_best_practices",
		Status:          status,
		Message:         message,
		Element:         "head",
		Location:        "page",
		Recommendations: recommendations,
	}
}
