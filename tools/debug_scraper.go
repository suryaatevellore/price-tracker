package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run debug_scraper.go <URL>")
	}

	url := os.Args[1]
	fmt.Printf("Debugging price scraper for: %s\n\n", url)

	// Create HTTP client
	client := &http.Client{Timeout: 30 * time.Second}

	// Fetch the page
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Failed to fetch: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Failed to read response: %v", err)
	}

	html := string(body)

	fmt.Println("=== PAGE ANALYSIS ===\n")

	// 1. Check for JSON-LD schema
	fmt.Println("1. JSON-LD Schema Check:")
	schemaPattern := regexp.MustCompile(`<script[^>]*type="application/ld\+json"[^>]*>(.*?)</script>`)
	schemas := schemaPattern.FindAllStringSubmatch(html, -1)
	if len(schemas) > 0 {
		fmt.Printf("   Found %d JSON-LD schemas\n", len(schemas))
		for i, schema := range schemas {
			if len(schema) > 1 {
				jsonData := schema[1]
				if strings.Contains(jsonData, "Product") {
					fmt.Printf("   Schema %d contains Product data:\n", i+1)
					// Show relevant parts
					lines := strings.Split(jsonData, "\n")
					for _, line := range lines {
						if strings.Contains(line, "price") || strings.Contains(line, "Price") {
							fmt.Printf("     %s\n", strings.TrimSpace(line))
						}
					}
				}
			}
		}
	} else {
		fmt.Println("   ❌ No JSON-LD schemas found")
	}

	// 2. Look for price range patterns
	fmt.Println("\n2. Price Range Pattern Check:")
	rangePattern := regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?\s*[-–—]\s*\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)
	ranges := rangePattern.FindAllString(html, -1)
	if len(ranges) > 0 {
		fmt.Printf("   Found %d price ranges:\n", len(ranges))
		seen := make(map[string]bool)
		for _, r := range ranges {
			if !seen[r] {
				fmt.Printf("     %s\n", r)
				seen[r] = true
			}
		}
	} else {
		fmt.Println("   ❌ No price range patterns found")
	}

	// 3. Look for all price-like values
	fmt.Println("\n3. All Price-like Values Found:")
	pricePattern := regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)
	allPrices := pricePattern.FindAllString(html, -1)
	if len(allPrices) > 0 {
		seen := make(map[string]int)
		for _, p := range allPrices {
			seen[p]++
		}
		fmt.Printf("   Found %d price values (showing unique):\n", len(allPrices))
		for price, count := range seen {
			fmt.Printf("     %s (appears %d times)\n", price, count)
		}
	} else {
		fmt.Println("   ❌ No $ prices found at all!")
	}

	// 4. Check for price-related classes/IDs
	fmt.Println("\n4. Price-related HTML Elements:")
	classIdPattern := regexp.MustCompile(`(?i)(class|id)="[^"]*price[^"]*"`)
	priceElements := classIdPattern.FindAllString(html, -1)
	if len(priceElements) > 0 {
		seen := make(map[string]bool)
		fmt.Printf("   Found %d price-related elements:\n", len(priceElements))
		for _, elem := range priceElements {
			if !seen[elem] && len(seen) < 20 { // Show first 20 unique
				fmt.Printf("     %s\n", elem)
				seen[elem] = true
			}
		}
	} else {
		fmt.Println("   ❌ No price-related class/id attributes found")
	}

	// 5. Save HTML to file for manual inspection
	filename := "debug_page.html"
	if err := os.WriteFile(filename, body, 0644); err != nil {
		fmt.Printf("\n⚠️  Could not save HTML: %v\n", err)
	} else {
		fmt.Printf("\n💾 Full HTML saved to: %s\n", filename)
		fmt.Println("   Open this file to inspect the page structure manually")
	}
}

func mustRequest(url string) *http.Request {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	return req
}

func mustReadAll(r io.Reader) []byte {
	body, err := io.ReadAll(r)
	if err != nil {
		log.Fatalf("Failed to read response: %v", err)
	}
	return body
}
