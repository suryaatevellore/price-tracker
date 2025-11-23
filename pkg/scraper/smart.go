package scraper

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
// FetchPriceWithSmartDOM uses browser automation with smart element waiting
func FetchPriceWithSmartDOM(url string) (string, error) {
	// Launch browser with stealth settings to avoid bot detection
	path, _ := launcher.LookPath()
	u, err := launcher.New().
		Bin(path).
		Headless(true).
		Set("disable-blink-features", "AutomationControlled"). // Hide automation
		Launch()
	if err != nil {
		return "", fmt.Errorf("failed to launch browser: %v", err)
	}

	browser := rod.New().ControlURL(u)
	if err := browser.Connect(); err != nil {
		return "", fmt.Errorf("failed to connect to browser: %v", err)
	}
	defer browser.Close()

	page, err := browser.Page(proto.TargetCreateTarget{URL: url})
	if err != nil {
		return "", fmt.Errorf("failed to create page: %v", err)
	}

	// Set realistic user agent and viewport
	err = page.SetUserAgent(&proto.NetworkSetUserAgentOverride{
		UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	})
	if err != nil {
		log.Printf("Warning: could not set user agent: %v", err)
	}

	// Set realistic viewport size
	err = page.SetViewport(&proto.EmulationSetDeviceMetricsOverride{
		Width:  1920,
		Height: 1080,
		DeviceScaleFactor: 1,
		Mobile: false,
	})
	if err != nil {
		log.Printf("Warning: could not set viewport: %v", err)
	}

	// Hide webdriver property to avoid detection
	_, err = page.Eval(`() => {
		Object.defineProperty(navigator, 'webdriver', {
			get: () => false
		});
	}`)
	if err != nil {
		log.Printf("Warning: could not hide webdriver property: %v", err)
	}

	if err := page.Timeout(BrowserTimeout).WaitLoad(); err != nil {
		return "", fmt.Errorf("failed to load page: %v", err)
	}

	log.Println("Page loaded, waiting for JavaScript to execute...")

	// Check if we got blocked
	html, _ := page.HTML()
	if strings.Contains(html, "Access Denied") ||
	   strings.Contains(html, "access denied") ||
	   strings.Contains(html, "Forbidden") ||
	   strings.Contains(html, "blocked") {
		return "", fmt.Errorf("access denied - website blocked the browser (bot detection)")
	}

	// Wait progressively and try to find price at each stage
	waitTimes := []time.Duration{2 * time.Second, 3 * time.Second, 2 * time.Second}

	for i, waitTime := range waitTimes {
		time.Sleep(waitTime)
		// Don't panic if idle wait times out - some pages never become fully idle
		_ = page.WaitIdle(3 * time.Second)

		log.Printf("Attempt %d: Searching for price...", i+1)

		// Try direct element search
		price := findPriceElementDirectly(page)
		if price != "" {
			return price, nil
		}

		// Try pattern-based search
		price = findPriceByPattern(page)
		if price != "" {
			return price, nil
		}
	}

	// Final attempt: Get HTML and use DOM parsing
	log.Println("Direct searches failed, trying DOM parsing...")
	html, err = page.HTML()
	if err != nil {
		return "", fmt.Errorf("failed to get page HTML: %v", err)
	}
	price := ExtractPriceWithDOM(html)
	if price != "" {
		return price, nil
	}

	// Last resort: use regex-based extraction
	price = ExtractPrice(html)
	if price != "" {
		return price, nil
	}

	return "", fmt.Errorf("no price found on page after multiple attempts")
}

// findPriceElementDirectly uses rod to wait for and find price elements
// Uses the same strategy as DOM parsing: find product title, then find price near it
func findPriceElementDirectly(page *rod.Page) string {
	// First, get the HTML and use our proven DOM-based extraction
	html, err := page.HTML()
	if err == nil {
		// Use the DOM-based product title matching (proven to work for static sites)
		price := ExtractPriceWithDOM(html)
		if price != "" && !strings.Contains(price, " - ") {
			log.Printf("Found price using DOM-based product matching: %s", price)
			return price
		}
	}

	// Fallback: Try direct selectors if DOM parsing didn't work
	return findPriceBySelectors(page)
}

// findPriceBySelectors tries direct CSS selectors as a fallback
func findPriceBySelectors(page *rod.Page) string {
	// Comprehensive list of price selectors (most specific first)
	priceSelectors := []string{
		// Semantic/microdata (most reliable)
		`[itemprop="price"]`,
		`[itemprop="lowPrice"]`,
		// With content attribute (very reliable)
		`span.price[content]`,
		`div.price[content]`,
		// Specific product price classes
		`.product-price`,
		`.product-price-value`,
		`.product__price`,
		// General price classes
		`.price`,
		`span.price`,
		`div.price`,
		// Sale/current price
		`.sale-price`,
		`.current-price`,
		`.regular-price`,
		`.offer-price`,
		// ID-based
		`#product-price`,
		`#price`,
		// Data attributes
		`[data-product-price]`,
		`[data-price]`,
		// Shopify specific
		`.price__regular`,
		`.price--sold-out`,
	}

	for _, selector := range priceSelectors {
		// Use rod's Element which waits for element to exist
		el, err := page.Timeout(5 * time.Second).Element(selector)
		if err != nil || el == nil {
			continue
		}

		log.Printf("Found price element with selector: %s", selector)

		// Try content attribute first (most accurate)
		content, err := el.Attribute("content")
		if err == nil && content != nil && *content != "" {
			if price := formatAndValidatePrice(*content); price != "" {
				log.Printf("  Extracted from content attribute: %s", price)
				return price
			}
		}

		// Try data-price attribute
		dataPrice, err := el.Attribute("data-price")
		if err == nil && dataPrice != nil && *dataPrice != "" {
			if price := formatAndValidatePrice(*dataPrice); price != "" {
				log.Printf("  Extracted from data-price: %s", price)
				return price
			}
		}

		// Try text content (use safe Text() not MustText())
		text, err := el.Text()
		if err != nil {
			log.Printf("  Warning: could not get text from element (element may have changed): %v", err)
			continue
		}

		if text != "" {
			// Only extract if it's a clean price (not a sentence)
			text = strings.TrimSpace(text)
			if len(text) < 50 { // Price text should be short
				if price := extractPriceFromString(text); price != "" {
					// Validate it's a reasonable single product price
					if isReasonableProductPrice(price) {
						log.Printf("  Extracted from text: %s", price)
						return price
					} else {
						log.Printf("  Rejected price (too high/low): %s", price)
					}
				}
			}
		}
	}

	return ""
}

// formatAndValidatePrice formats and validates a price string
func formatAndValidatePrice(s string) string {
	// Remove everything except digits and decimal point
	cleaned := regexp.MustCompile(`[^\d.]+`).ReplaceAllString(s, "")
	if cleaned == "" {
		return ""
	}

	// Validate format
	if matched, _ := regexp.MatchString(`^\d+(?:\.\d{1,2})?$`, cleaned); !matched {
		return ""
	}

	price := "$" + cleaned

	// Validate it's a reasonable product price (not a total or fee)
	if !isReasonableProductPrice(price) {
		return ""
	}

	return price
}

// isReasonableProductPrice checks if price is in reasonable range for a single product
func isReasonableProductPrice(price string) bool {
	cleaned := strings.ReplaceAll(strings.TrimPrefix(price, "$"), ",", "")
	var val float64
	if n, _ := fmt.Sscanf(cleaned, "%f", &val); n == 1 {
		// Reasonable range: $10 to $10,000 for most products
		// Filters out shipping fees (too low) and cart totals (too high)
		return val >= 10 && val <= 10000
	}
	return false
}

// findPriceByPattern searches for price patterns in visible text
func findPriceByPattern(page *rod.Page) string {
	// Look for elements that contain price-like text
	pricePattern := `\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`

	// Search in product-specific containers first (more accurate)
	containers := []string{
		".product-info",
		".product-details",
		".product",
		"[itemtype*='Product']",
		"#product",
		".product-container",
		"main",
	}

	for _, container := range containers {
		el, err := page.Timeout(2 * time.Second).Element(container)
		if err == nil && el != nil {
			html, _ := el.HTML()
			re := regexp.MustCompile(pricePattern)
			matches := re.FindAllString(html, -1)

			if len(matches) > 0 {
				// Find the most reasonable price (prefer middle range, avoid extremes)
				validPrices := []string{}
				for _, match := range matches {
					if isReasonableProductPrice(match) {
						validPrices = append(validPrices, match)
					}
				}

				if len(validPrices) > 0 {
					// Return the first valid price found
					log.Printf("Found price in %s: %s", container, validPrices[0])
					return validPrices[0]
				}
			}
		}
	}

	return ""
}

// cleanPriceString standardizes price format
func cleanPriceString(s string) string {
	// Remove everything except digits and decimal point
	cleaned := regexp.MustCompile(`[^\d.]+`).ReplaceAllString(s, "")
	if cleaned == "" {
		return ""
	}

	// Validate it looks like a price
	if matched, _ := regexp.MatchString(`^\d+(?:\.\d{2})?$`, cleaned); matched {
		price := "$" + cleaned
		if isReasonableProductPrice(price) {
			return price
		}
	}

	return ""
}

// extractPriceFromString finds price in a string
func extractPriceFromString(s string) string {
	priceRegex := regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)
	if match := priceRegex.FindString(s); match != "" {
		if isReasonableProductPrice(match) {
			return match
		}
	}

	// Try to find just numbers and format as price
	numRegex := regexp.MustCompile(`\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)
	if match := numRegex.FindString(s); match != "" {
		price := "$" + match
		if isReasonableProductPrice(price) {
			return price
		}
	}

	return ""
}

// filterValidPrice is deprecated - use isReasonableProductPrice instead
func filterValidPrice(price string) string {
	if isReasonableProductPrice(price) {
		return price
	}
	return ""
}
