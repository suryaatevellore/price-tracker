package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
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

var (
	// Common price patterns
	pricePatterns = []*regexp.Regexp{
		// $XX.XX or $X,XXX.XX format
		regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`),
		// €XX.XX or €X,XXX.XX format
		regexp.MustCompile(`€\d{1,3}(?:,\d{3})*(?:\.\d{2})?`),
		// £XX.XX or £X,XXX.XX format
		regexp.MustCompile(`£\d{1,3}(?:,\d{3})*(?:\.\d{2})?`),
		// XX.XX USD/EUR/GBP format
		regexp.MustCompile(`\d{1,3}(?:,\d{3})*(?:\.\d{2})?\s*(?:USD|EUR|GBP|CAD|AUD)`),
		// Plain numbers with 2 decimals (assumes price)
		regexp.MustCompile(`\b\d{1,3}(?:,\d{3})*\.\d{2}\b`),
	}

	// HTTP client with timeout
	httpClient = &http.Client{
		Timeout: 30 * time.Second,
	}
)

func fetchPrice(url string) (string, error) {
	// Create request with user agent to avoid blocking
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("received status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// Extract price from HTML
	price := extractPrice(string(body))
	if price == "" {
		return "", fmt.Errorf("no price found on page")
	}

	return price, nil
}

func extractPrice(html string) string {
	// Priority 1: Extract from window.__INITIAL_STATE__ (for sites like West Elm)
	if price := extractPriceFromWindowState(html); price != "" {
		return price
	}

	// Priority 2: Look for structured data (JSON-LD schema.org markup) - most reliable
	if price := extractPriceFromSchema(html); price != "" {
		return price
	}

	// Priority 3: Look for price range patterns (common in furniture sites)
	if price := extractPriceRange(html); price != "" {
		return price
	}

	// Priority 4: Try high-priority product price selectors
	highPrioritySelectors := []string{
		`product-price`, `productPrice`, `product_price`,
		`price-range`, `priceRange`, `price_range`,
		`sale-price`, `salePrice`, `sale_price`,
		`current-price`, `currentPrice`, `current_price`,
		`offer-price`, `offerPrice`, `offer_price`,
	}

	for _, selector := range highPrioritySelectors {
		// Look for price in class or id attributes with more context
		classPattern := regexp.MustCompile(fmt.Sprintf(`class="[^"]*%s[^"]*"[^>]*>([^<]{0,500})</`, selector))
		if matches := classPattern.FindStringSubmatch(html); len(matches) > 1 {
			if price := findPriceInText(matches[1]); price != "" {
				return price
			}
		}

		idPattern := regexp.MustCompile(fmt.Sprintf(`id="[^"]*%s[^"]*"[^>]*>([^<]{0,500})</`, selector))
		if matches := idPattern.FindStringSubmatch(html); len(matches) > 1 {
			if price := findPriceInText(matches[1]); price != "" {
				return price
			}
		}
	}

	// Priority 5: Try standard price selectors
	standardSelectors := []string{
		`price`, `Price`, `amount`, `cost`,
	}

	for _, selector := range standardSelectors {
		classPattern := regexp.MustCompile(fmt.Sprintf(`class="[^"]*%s[^"]*"[^>]*>([^<]{0,500})</`, selector))
		if matches := classPattern.FindStringSubmatch(html); len(matches) > 1 {
			content := strings.TrimSpace(matches[1])
			// For "amount" class, try to parse as plain number first
			if selector == "amount" {
				if plainPrice := extractPlainNumber(content); plainPrice != "" {
					return plainPrice
				}
			}
			if price := findPriceInText(content); price != "" {
				return price
			}
		}

		idPattern := regexp.MustCompile(fmt.Sprintf(`id="[^"]*%s[^"]*"[^>]*>([^<]{0,500})</`, selector))
		if matches := idPattern.FindStringSubmatch(html); len(matches) > 1 {
			content := strings.TrimSpace(matches[1])
			// For "amount" id, try to parse as plain number first
			if selector == "amount" {
				if plainPrice := extractPlainNumber(content); plainPrice != "" {
					return plainPrice
				}
			}
			if price := findPriceInText(content); price != "" {
				return price
			}
		}
	}

	// Priority 6: Fallback - return empty if nothing found (don't guess)
	return ""
}

func findPriceInText(text string) string {
	// Clean up HTML entities and extra whitespace
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&#36;", "$")
	text = strings.ReplaceAll(text, "&euro;", "€")
	text = strings.ReplaceAll(text, "&pound;", "£")

	// Try each pattern in order of specificity
	for _, pattern := range pricePatterns {
		if match := pattern.FindString(text); match != "" {
			return strings.TrimSpace(match)
		}
	}

	return ""
}

// extractPlainNumber extracts a plain number (like "199" or "199.99") and formats it as a price
func extractPlainNumber(text string) string {
	// Match plain numbers (integers or decimals)
	plainNumberPattern := regexp.MustCompile(`^\s*(\d{1,5}(?:\.\d{1,2})?)\s*$`)
	if match := plainNumberPattern.FindStringSubmatch(text); len(match) > 1 {
		return "$" + match[1]
	}
	return ""
}

// extractPriceFromWindowState extracts prices from JavaScript window state (e.g., window.__INITIAL_STATE__)
func extractPriceFromWindowState(html string) string {
	// Look for window.__INITIAL_STATE__ or similar patterns
	statePatterns := []string{
		`window\.__INITIAL_STATE__\s*=\s*`,
		`window\.__NEXT_DATA__\s*=\s*`,
		`window\.__APP_STATE__\s*=\s*`,
	}

	for _, pattern := range statePatterns {
		re := regexp.MustCompile(pattern)
		if match := re.FindStringIndex(html); match != nil {
			// Extract a large chunk after the match (100KB should be enough)
			startIdx := match[1]
			endIdx := startIdx + 100000
			if endIdx > len(html) {
				endIdx = len(html)
			}
			jsonChunk := html[startIdx:endIdx]

			// First, try to find explicit price range in the JSON
			priceRangePattern := regexp.MustCompile(`"priceRange"\s*:\s*"?\$?(\d+)\s*-\s*\$?(\d+)"?`)
			if rangeMatch := priceRangePattern.FindStringSubmatch(jsonChunk); len(rangeMatch) > 2 {
				return "$" + rangeMatch[1] + " - $" + rangeMatch[2]
			}

			// Look for minPrice and maxPrice
			minPricePattern := regexp.MustCompile(`"(?:minPrice|lowPrice)"\s*:\s*(\d+(?:\.\d{1,2})?)`)
			maxPricePattern := regexp.MustCompile(`"(?:maxPrice|highPrice)"\s*:\s*(\d+(?:\.\d{1,2})?)`)

			minMatch := minPricePattern.FindStringSubmatch(jsonChunk)
			maxMatch := maxPricePattern.FindStringSubmatch(jsonChunk)

			if len(minMatch) > 1 && len(maxMatch) > 1 {
				return "$" + minMatch[1] + " - $" + maxMatch[1]
			}

			// Look for regularPrice fields within selected SKU context
			// Try to find prices that are part of the main product (not related items)
			selectedSkuPattern := regexp.MustCompile(`"selectedSku"[^}]*"regularPrice"\s*:\s*(\d+(?:\.\d{1,2})?)`)
			if skuMatch := selectedSkuPattern.FindStringSubmatch(jsonChunk); len(skuMatch) > 1 {
				return "$" + skuMatch[1]
			}

			// Look for all regularPrice fields within a product subset context
			subsetPattern := regexp.MustCompile(`"subset":\s*\[`)
			if subsetIdx := subsetPattern.FindStringIndex(jsonChunk); subsetIdx != nil {
				// Extract up to 20KB after finding the subset array
				subsetStart := subsetIdx[1]
				subsetEnd := subsetStart + 20000
				if subsetEnd > len(jsonChunk) {
					subsetEnd = len(jsonChunk)
				}
				subsetData := jsonChunk[subsetStart:subsetEnd]

				pricePattern := regexp.MustCompile(`"regularPrice"\s*:\s*(\d+(?:\.\d{1,2})?)`)
				allPrices := pricePattern.FindAllStringSubmatch(subsetData, -1)

				if len(allPrices) > 0 {
					priceMap := make(map[int]bool)
					for _, priceMatch := range allPrices {
						if len(priceMatch) > 1 {
							var price int
							fmt.Sscanf(priceMatch[1], "%d", &price)
							if price > 0 {
								priceMap[price] = true
							}
						}
					}

					var prices []int
					for price := range priceMap {
						prices = append(prices, price)
					}

					if len(prices) > 0 {
						// Sort prices
						for i := 0; i < len(prices); i++ {
							for j := i + 1; j < len(prices); j++ {
								if prices[i] > prices[j] {
									prices[i], prices[j] = prices[j], prices[i]
								}
							}
						}

						// Filter out outliers (prices that are too different from the median)
						if len(prices) > 2 {
							median := prices[len(prices)/2]
							var filtered []int
							for _, p := range prices {
								// Keep prices within 50% of median
								if p >= median/2 && p <= median*2 {
									filtered = append(filtered, p)
								}
							}
							if len(filtered) > 0 {
								prices = filtered
							}
						}

						if len(prices) == 1 {
							return fmt.Sprintf("$%d", prices[0])
						} else if len(prices) > 1 {
							return fmt.Sprintf("$%d - $%d", prices[0], prices[len(prices)-1])
						}
					}
				}
			}

			// Fallback: Look for price field with numeric value
			simplePricePattern := regexp.MustCompile(`"price"\s*:\s*"?\$?(\d+(?:\.\d{2})?)"?`)
			if priceMatch := simplePricePattern.FindStringSubmatch(jsonChunk); len(priceMatch) > 1 {
				return "$" + priceMatch[1]
			}
		}
	}

	return ""
}

// extractPriceFromSchema looks for structured data in JSON-LD schema.org format
func extractPriceFromSchema(html string) string {
	// Look for JSON-LD script tags with Product schema
	schemaPattern := regexp.MustCompile(`<script[^>]*type="application/ld\+json"[^>]*>(.*?)</script>`)
	matches := schemaPattern.FindAllStringSubmatch(html, -1)

	for _, match := range matches {
		if len(match) > 1 {
			jsonData := match[1]
			// Look for price in the JSON
			if strings.Contains(jsonData, `"@type":"Product"`) || strings.Contains(jsonData, `"@type": "Product"`) {
				// Try to find price field
				pricePattern := regexp.MustCompile(`"price"\s*:\s*"?(\d+(?:\.\d{2})?)"?`)
				if priceMatch := pricePattern.FindStringSubmatch(jsonData); len(priceMatch) > 1 {
					return "$" + priceMatch[1]
				}

				// Try lowPrice for price ranges
				lowPricePattern := regexp.MustCompile(`"lowPrice"\s*:\s*"?(\d+(?:\.\d{2})?)"?`)
				if priceMatch := lowPricePattern.FindStringSubmatch(jsonData); len(priceMatch) > 1 {
					// Also try to get highPrice
					highPricePattern := regexp.MustCompile(`"highPrice"\s*:\s*"?(\d+(?:\.\d{2})?)"?`)
					if highMatch := highPricePattern.FindStringSubmatch(jsonData); len(highMatch) > 1 {
						return "$" + priceMatch[1] + " - $" + highMatch[1]
					}
					return "$" + priceMatch[1]
				}
			}
		}
	}

	return ""
}

// extractPriceRange looks for explicit price range patterns in the HTML
func extractPriceRange(html string) string {
	// Look for price range patterns like "$199 - $358" or "$199-$358"
	rangePattern := regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?\s*[-–—]\s*\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)
	if match := rangePattern.FindString(html); match != "" {
		return strings.TrimSpace(match)
	}

	// Look for patterns like "From $199 to $358"
	fromToPattern := regexp.MustCompile(`(?i)from\s+\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?\s+to\s+\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)
	if match := fromToPattern.FindString(html); match != "" {
		// Extract just the numbers
		prices := regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`).FindAllString(match, -1)
		if len(prices) == 2 {
			return prices[0] + " - " + prices[1]
		}
	}

	return ""
}
