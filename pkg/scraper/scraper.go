package scraper

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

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

// FetchPrice fetches and extracts the price from a URL
func FetchPrice(url string) (string, error) {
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
	price := ExtractPrice(string(body))
	if price == "" {
		return "", fmt.Errorf("no price found on page")
	}

	return price, nil
}

// ExtractPrice extracts price from HTML content
func ExtractPrice(html string) string {
	// Priority 0: Use DOM parsing with product title matching (MOST ACCURATE)
	// This approach finds the product title then locates the price near it
	price := ExtractPriceWithDOM(html)
	if price != "" && !strings.Contains(price, " - ") {
		// Only return if it's a single price, not a range
		return price
	}

	// Priority 1: Look for structured data (JSON-LD schema.org markup) - most reliable and standardized
	if price := extractPriceFromSchema(html); price != "" {
		return price
	}

	// Priority 2: Extract from window.__INITIAL_STATE__ (for sites like West Elm)
	if price := extractPriceFromWindowState(html); price != "" {
		return price
	}

	// Priority 3: Extract from meta tags (fast but can be unreliable)
	if price := extractPriceFromMeta(html); price != "" {
		return price
	}

	// Priority 4: Look for price range patterns (common in furniture sites)
	if price := extractPriceRange(html); price != "" {
		return price
	}

	// Priority 5: Try high-priority product price selectors with content attribute
	highPrioritySelectors := []string{
		`product-price`, `productPrice`, `product_price`,
		`price-range`, `priceRange`, `price_range`,
		`sale-price`, `salePrice`, `sale_price`,
		`current-price`, `currentPrice`, `current_price`,
		`offer-price`, `offerPrice`, `offer_price`,
		`regular-price`, `regularPrice`, `regular_price`,
		`price`, `Price`,
	}

	// First pass: Look for elements with content attribute (most reliable)
	for _, selector := range highPrioritySelectors {
		contentPattern := regexp.MustCompile(fmt.Sprintf(`class="[^"]*%s[^"]*"[^>]*content="([0-9.]+)"`, selector))
		if matches := contentPattern.FindStringSubmatch(html); len(matches) > 1 {
			return "$" + matches[1]
		}
	}

	// Second pass: Look for price in element text
	for _, selector := range highPrioritySelectors {
		// Look for price in class attributes with more context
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

func extractPlainNumber(text string) string {
	// Match plain numbers (integers or decimals)
	plainNumberPattern := regexp.MustCompile(`^\s*(\d{1,5}(?:\.\d{1,2})?)\s*$`)
	if match := plainNumberPattern.FindStringSubmatch(text); len(match) > 1 {
		return "$" + match[1]
	}
	return ""
}

// extractPriceFromMeta extracts price from meta tags (common in e-commerce)
func extractPriceFromMeta(html string) string {
	// Common meta tag patterns for e-commerce sites
	metaPatterns := []string{
		// Open Graph price tags
		`<meta[^>]*property="product:price:amount"[^>]*content="([^"]+)"`,
		`<meta[^>]*property="og:price:amount"[^>]*content="([^"]+)"`,
		`<meta[^>]*property="product:price"[^>]*content="([^"]+)"`,
		// Twitter card price
		`<meta[^>]*name="twitter:data1"[^>]*content="\$?([0-9,.]+)"`,
		// Generic price meta tags
		`<meta[^>]*name="price"[^>]*content="([^"]+)"`,
		`<meta[^>]*itemprop="price"[^>]*content="([^"]+)"`,
		// Shopify specific
		`<meta[^>]*property="shopify:price"[^>]*content="([^"]+)"`,
	}

	var foundPrices []float64
	var priceStrings []string

	for _, pattern := range metaPatterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindAllStringSubmatch(html, -1)
		for _, match := range matches {
			if len(match) > 1 {
				priceStr := strings.TrimSpace(match[1])
				if priceStr != "" {
					// Clean and parse the price
					cleaned := regexp.MustCompile(`[^\d.]+`).ReplaceAllString(priceStr, "")
					if cleaned != "" {
						var price float64
						if n, err := fmt.Sscanf(cleaned, "%f", &price); n == 1 && err == nil && price > 0 {
							// Filter out obvious non-product prices (shipping, fees, etc.)
							if price >= 10 && price <= 100000 {
								foundPrices = append(foundPrices, price)
								priceStrings = append(priceStrings, "$"+cleaned)
							}
						}
					}
				}
			}
		}
	}

	// If we found multiple prices, prefer the highest (likely the actual product price)
	// This helps avoid picking up shipping costs, discounts, etc.
	if len(foundPrices) > 0 {
		maxIdx := 0
		for i := 1; i < len(foundPrices); i++ {
			if foundPrices[i] > foundPrices[maxIdx] {
				maxIdx = i
			}
		}
		return priceStrings[maxIdx]
	}

	return ""
}

func extractPriceFromWindowState(html string) string {
	statePatterns := []string{
		`window\.__INITIAL_STATE__\s*=\s*`,
		`window\.__NEXT_DATA__\s*=\s*`,
		`window\.__APP_STATE__\s*=\s*`,
	}

	for _, pattern := range statePatterns {
		re := regexp.MustCompile(pattern)
		if match := re.FindStringIndex(html); match != nil {
			startIdx := match[1]
			endIdx := startIdx + 100000
			if endIdx > len(html) {
				endIdx = len(html)
			}
			jsonChunk := html[startIdx:endIdx]

			// PRIORITY 1: Look for selected/current SKU price (most accurate for product pages with variants)
			// This handles URLs with ?sku=XXX parameter where a specific variant is selected
			selectedPricePatterns := []string{
				`"selectedPrice"\s*:\s*(\d+(?:\.\d{1,2})?)`,
				`"currentPrice"\s*:\s*(\d+(?:\.\d{1,2})?)`,
				`"finalPrice"\s*:\s*(\d+(?:\.\d{1,2})?)`,
			}
			for _, pricePattern := range selectedPricePatterns {
				if priceMatch := regexp.MustCompile(pricePattern).FindStringSubmatch(jsonChunk); len(priceMatch) > 1 {
					return "$" + priceMatch[1]
				}
			}

			// PRIORITY 2: Try to find the price for the SKU in the URL query string
			// Extract SKU from URL if present (e.g., ?sku=SAAF18E)
			skuPattern := regexp.MustCompile(`[?&]sku=([^&]+)`)
			if skuMatch := skuPattern.FindStringSubmatch(html); len(skuMatch) > 1 {
				sku := skuMatch[1]
				// Look for this SKU's price in the JSON data
				// Pattern: "SAAF18E" ... "price":895 (within reasonable distance)
				skuPricePattern := regexp.MustCompile(fmt.Sprintf(`"%s"[^}]{0,500}"price"\s*:\s*(\d+(?:\.\d{1,2})?)`, regexp.QuoteMeta(sku)))
				if skuPriceMatch := skuPricePattern.FindStringSubmatch(jsonChunk); len(skuPriceMatch) > 1 {
					return "$" + skuPriceMatch[1]
				}
			}

			// PRIORITY 3: Price range pattern (less specific, only if no selected price found)
			priceRangePattern := regexp.MustCompile(`"priceRange"\s*:\s*"?\$?(\d+)\s*-\s*\$?(\d+)"?`)
			if rangeMatch := priceRangePattern.FindStringSubmatch(jsonChunk); len(rangeMatch) > 2 {
				return "$" + rangeMatch[1] + " - $" + rangeMatch[2]
			}

			minPricePattern := regexp.MustCompile(`"(?:minPrice|lowPrice)"\s*:\s*(\d+(?:\.\d{1,2})?)`)
			maxPricePattern := regexp.MustCompile(`"(?:maxPrice|highPrice)"\s*:\s*(\d+(?:\.\d{1,2})?)`)

			minMatch := minPricePattern.FindStringSubmatch(jsonChunk)
			maxMatch := maxPricePattern.FindStringSubmatch(jsonChunk)

			if len(minMatch) > 1 && len(maxMatch) > 1 {
				return "$" + minMatch[1] + " - $" + maxMatch[1]
			}

			selectedSkuPattern := regexp.MustCompile(`"selectedSku"[^}]*"regularPrice"\s*:\s*(\d+(?:\.\d{1,2})?)`)
			if skuMatch := selectedSkuPattern.FindStringSubmatch(jsonChunk); len(skuMatch) > 1 {
				return "$" + skuMatch[1]
			}

			subsetPattern := regexp.MustCompile(`"subset":\s*\[`)
			if subsetIdx := subsetPattern.FindStringIndex(jsonChunk); subsetIdx != nil {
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
						for i := 0; i < len(prices); i++ {
							for j := i + 1; j < len(prices); j++ {
								if prices[i] > prices[j] {
									prices[i], prices[j] = prices[j], prices[i]
								}
							}
						}

						if len(prices) > 2 {
							median := prices[len(prices)/2]
							var filtered []int
							for _, p := range prices {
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

			simplePricePattern := regexp.MustCompile(`"price"\s*:\s*"?\$?(\d+(?:\.\d{2})?)"?`)
			if priceMatch := simplePricePattern.FindStringSubmatch(jsonChunk); len(priceMatch) > 1 {
				return "$" + priceMatch[1]
			}
		}
	}

	return ""
}

func extractPriceFromSchema(html string) string {
	schemaPattern := regexp.MustCompile(`(?s)<script[^>]*type="application/ld\+json"[^>]*>(.*?)</script>`)
	matches := schemaPattern.FindAllStringSubmatch(html, -1)

	for _, match := range matches {
		if len(match) > 1 {
			jsonData := match[1]
			if strings.Contains(jsonData, `"@type":"Product"`) || strings.Contains(jsonData, `"@type": "Product"`) {
				pricePattern := regexp.MustCompile(`"price"\s*:\s*"?(\d+(?:\.\d{1,2})?)"?[,}\s]`)
				if priceMatch := pricePattern.FindStringSubmatch(jsonData); len(priceMatch) > 1 {
					return "$" + priceMatch[1]
				}

				lowPricePattern := regexp.MustCompile(`"lowPrice"\s*:\s*"?(\d+(?:\.\d{1,2})?)"?[,}\s]`)
				if priceMatch := lowPricePattern.FindStringSubmatch(jsonData); len(priceMatch) > 1 {
					highPricePattern := regexp.MustCompile(`"highPrice"\s*:\s*"?(\d+(?:\.\d{1,2})?)"?[,}\s]`)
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

func extractPriceRange(html string) string {
	rangePattern := regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?\s*[-–—]\s*\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)
	if match := rangePattern.FindString(html); match != "" {
		return strings.TrimSpace(match)
	}

	fromToPattern := regexp.MustCompile(`(?i)from\s+\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?\s+to\s+\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)
	if match := fromToPattern.FindString(html); match != "" {
		prices := regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`).FindAllString(match, -1)
		if len(prices) == 2 {
			return prices[0] + " - " + prices[1]
		}
	}

	return ""
}
