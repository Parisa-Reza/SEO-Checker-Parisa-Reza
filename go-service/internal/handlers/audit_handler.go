package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"seo-service/internal/analyzer"
	"seo-service/internal/crawler"
	"seo-service/internal/models"
)

// AuditHandler handles POST /audit requests.
type AuditHandler struct {
	Crawler *crawler.Crawler
}

// NewAuditHandler creates a new audit handler.
func NewAuditHandler(c *crawler.Crawler) *AuditHandler {
	return &AuditHandler{Crawler: c}
}

// Handle processes the incoming audit request.
func (h *AuditHandler) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "" && !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		h.writeError(w, http.StatusUnsupportedMediaType, "Unsupported media type", []string{"Content-Type must be application/json"})
		return
	}

	var req models.AuditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid JSON body", []string{"Request body must be valid JSON"})
		return
	}

	if err := validateURL(req.URL); err != nil {
		h.writeError(w, http.StatusUnprocessableEntity, "Validation failed", []string{err.Error()})
		return
	}

	crawlResult, err := h.Crawler.Crawl(req.URL)
	if err != nil {
		h.writeError(w, http.StatusBadGateway, "Crawler failed", []string{fmt.Sprintf("Unable to crawl the requested URL: %s", err.Error())})
		return
	}

	analyzerService, err := analyzer.NewAnalyzer(req.URL)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid base URL", []string{"The provided URL could not be parsed"})
		return
	}

	results := analyzerService.Analyze(crawlResult)
	pass, warning, fail := 0, 0, 0
	for _, item := range results {
		switch item.Status {
		case "pass":
			pass++
		case "warning":
			warning++
		case "fail":
			fail++
		}
	}

	warnings := make([]string, 0)
	recommendations := make([]string, 0)
	for _, item := range results {
		if item.Status == "warning" {
			warnings = append(warnings, item.Message)
		}
		if len(item.Recommendations) > 0 {
			recommendations = append(recommendations, item.Recommendations...)
		}
	}

	response := models.AuditResponse{
		Success:         true,
		URL:             req.URL,
		SEOScore:        calculateScore(pass, warning, fail),
		Summary:         models.Summary{Pass: pass, Warning: warning, Fail: fail},
		Results:         results,
		Warnings:        warnings,
		Recommendations: recommendations,
		Crawl:           crawlResult,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

func validateURL(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fmt.Errorf("field 'url' is required")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("the provided URL is not valid")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("the URL scheme must be http or https")
	}
	return nil
}

func calculateScore(pass, warning, fail int) int {
	total := pass + warning + fail
	if total == 0 {
		return 0
	}
	weighted := pass*100 + warning*50 + fail*0
	return weighted / total
}

func (h *AuditHandler) writeError(w http.ResponseWriter, status int, errMsg string, details []string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": false,
		"error":   errMsg,
		"details": details,
	})
}
