package main

import (
	"time"

	"price-tracker/pkg/scraper"
)

type PriceResult struct {
	Timestamp time.Time
	Name      string
	URL       string
	Price     string
	MinPrice  float64
	MaxPrice  float64
	Status    string
	Error     string
}

func fetchPrice(url string) (string, error) {
	// Try simple HTTP extraction first (fast and accurate for most sites)
	price, err := scraper.FetchPrice(url)
	if err == nil && price != "" {
		return price, nil
	}

	// Fallback to browser automation for JavaScript-heavy sites
	return scraper.FetchPriceWithSmartDOM(url)
}
