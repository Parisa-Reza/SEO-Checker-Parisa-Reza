package routes

import (
	"net/http"

	"seo-service/internal/crawler"
	"seo-service/internal/handlers"
)

// SetupRoutes configures the HTTP routes for the SEO service.
func SetupRoutes(c *crawler.Crawler) http.Handler {
	mux := http.NewServeMux()
	auditHandler := handlers.NewAuditHandler(c)
	mux.HandleFunc("/audit", auditHandler.Handle)
	return mux
}
