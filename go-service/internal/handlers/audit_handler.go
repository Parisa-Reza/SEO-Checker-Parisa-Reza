package handlers

import (
	"encoding/json"
	"net/http"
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

	var req models.AuditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.URL) == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   "Invalid request payload",
			"details": []string{"Field 'url' is required"},
		})
		return
	}

	crawlResult, err := h.Crawler.Crawl(req.URL)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   "Validation failed",
			"details": []string{err.Error()},
		})
		return
	}

	analyzer, err := analyzer.NewAnalyzer(req.URL)
	if err != nil {
		http.Error(w, "invalid base url", http.StatusBadRequest)
		return
	}

	results := analyzer.Analyze(crawlResult)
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

	response := models.AuditResponse{
		Success:         true,
		URL:             req.URL,
		SEOScore:        0,
		Summary:         models.Summary{Pass: pass, Warning: warning, Fail: fail},
		Results:         results,
		Warnings:        []string{},
		Recommendations: []string{},
		Crawl:           crawlResult,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
