package main

import (
	"log"
	"net/http"
	"os"

	"seo-service/internal/crawler"
	"seo-service/internal/routes"
)

func main() {
	c := crawler.NewCrawler(30000)
	router := routes.SetupRoutes(c)

	// Render provides the PORT environment variable.
	// Default to 8080 for local development.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("SEO service listening on :%s", port)

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
