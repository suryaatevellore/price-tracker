package main

import (
	"fmt"
	"log"
	"os"
)

// Simple test utility to debug price scraping for a specific URL
// Usage: go run test_scraper.go config.go scraper.go <URL>
func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run test_scraper.go config.go scraper.go <URL>")
	}

	url := os.Args[1]
	fmt.Printf("Testing price scraper for: %s\n\n", url)

	price, err := fetchPrice(url)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
	} else {
		fmt.Printf("✅ Found price: %s\n", price)
	}
}
