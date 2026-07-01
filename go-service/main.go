package main

import (
	"log"
	"net/http"

	"seo-service/internal/crawler"
	"seo-service/internal/routes"
)

func main() {
	c := crawler.NewCrawler(30000)
	router := routes.SetupRoutes(c)

	log.Println("SEO service listening on http://localhost:8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
