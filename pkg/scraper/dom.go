package scraper

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ExtractPriceWithDOM uses DOM parsing for accurate, context-aware price extraction
func ExtractPriceWithDOM(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		// Fallback to regex-based extraction
		return ExtractPrice(html)
	}

	// Strategy 0a: For sites with variant selection (hash/fragment in URL), look for selected price first
	// These sites often have JavaScript-updated price displays
	if strings.Contains(html, "#/") || strings.Contains(html, "variant") {
		price := findSelectedVariantPrice(doc)
		if price != "" {
			fmt.Printf("[DEBUG] Found selected variant price: %s\n", price)
			return price
		}
	}

	// Strategy 0b: Find product title, then find price near it (MOST ACCURATE for static pages)
	// This mimics how a human would find the price
	price := findPriceNearProductTitle(doc, html)
	if price != "" {
		return price
	}

	// Strategy 1: Look for price within product/item context
	price = findPriceInProductContext(doc)
	if price != "" {
		return price
	}

	// Strategy 2: Look for price in common e-commerce structures
	price = findPriceInEcommerceStructure(doc)
	if price != "" {
		return price
	}

	// Strategy 3: Find the most prominent price on the page
	price = findMostProminentPrice(doc)
	if price != "" {
		return price
	}

	// No DOM-based extraction worked
	return ""
}

// findSelectedVariantPrice looks for currently selected/displayed price (for variant-based products)
func findSelectedVariantPrice(doc *goquery.Document) string {
	// Selectors for currently selected/active price elements
	selectedPriceSelectors := []string{
		// Current/selected price (highest priority)
		".current-price",
		".selected-price",
		".active-price",
		"[data-selected-price]",
		// Product price in main display area
		".product-price-container .price",
		".product__price .price",
		"#product-price .price",
		// Price with "current" or "final" in class name
		"[class*='current'][class*='price']",
		"[class*='final'][class*='price']",
		// Common e-commerce patterns
		".price--current",
		".price_current",
		".finalPrice",
		".final-price",
	}

	for _, selector := range selectedPriceSelectors {
		var foundPrice string
		doc.Find(selector).Each(func(i int, s *goquery.Selection) {
			if i == 0 { // Take the first match only
				// Try content attribute first
				if content, exists := s.Attr("content"); exists && content != "" {
					cleaned := cleanPrice(content)
					if cleaned != "" && isReasonablePrice(cleaned) {
						foundPrice = "$" + cleaned
						fmt.Printf("[DEBUG] Found price in selector '%s' (content attribute): %s\n", selector, foundPrice)
						return
					}
				}

				// Try data-price attribute
				if dataPrice, exists := s.Attr("data-price"); exists && dataPrice != "" {
					cleaned := cleanPrice(dataPrice)
					if cleaned != "" && isReasonablePrice(cleaned) {
						foundPrice = "$" + cleaned
						fmt.Printf("[DEBUG] Found price in selector '%s' (data-price): %s\n", selector, foundPrice)
						return
					}
				}

				// Try text content
				text := strings.TrimSpace(s.Text())
				if len(text) < 50 { // Price text should be short
					price := extractPriceFromText(text)
					if price != "" && isReasonablePrice(strings.TrimPrefix(price, "$")) {
						foundPrice = price
						fmt.Printf("[DEBUG] Found price in selector '%s' (text): %s\n", selector, foundPrice)
						return
					}
				}
			}
		})

		if foundPrice != "" {
			return foundPrice
		}
	}

	return ""
}

// findPriceNearProductTitle finds the product by title, then finds the price near it
// This is the most accurate approach as it mimics human reasoning
func findPriceNearProductTitle(doc *goquery.Document, html string) string {
	// Extract product name from URL or page title
	productName := extractProductNameFromPage(doc, html)
	if productName == "" {
		fmt.Println("[DEBUG] No product name extracted, skipping title-based matching")
		return ""
	}

	// Find the element containing the product title
	var priceNearTitle string
	foundTitle := false

	fmt.Printf("[DEBUG] Looking for product name: '%s'\n", productName)
	fmt.Println("[DEBUG] Searching for title elements...")

	doc.Find("h1, h2, h3, .product-title, .product-name, [class*='product'][class*='title'], [class*='product'][class*='name']").Each(func(i int, s *goquery.Selection) {
		titleText := strings.TrimSpace(s.Text())
		class, _ := s.Attr("class")

		fmt.Printf("[DEBUG] Found element %d: class='%s', text='%s'\n", i, class, titleText)

		// Check if this element contains the product name
		if strings.Contains(strings.ToLower(titleText), strings.ToLower(productName)) ||
			isSimilarProductName(titleText, productName) {

			fmt.Printf("[DEBUG] ✓ Found matching product title element: '%s'\n", titleText)
			foundTitle = true

			// Found the product title! Now find the price near it
			// Strategy 1: Look in siblings (most common pattern)
			price := findPriceInSiblings(s)
			if price != "" {
				fmt.Printf("[DEBUG] Found price in siblings: %s\n", price)
				priceNearTitle = price
				return
			}

			// Strategy 2: Look in parent's children
			price = findPriceInParentChildren(s)
			if price != "" {
				fmt.Printf("[DEBUG] Found price in parent's children: %s\n", price)
				priceNearTitle = price
				return
			}

			// Strategy 3: Look in ancestors (up to 3 levels)
			price = findPriceInAncestors(s, 3)
			if price != "" {
				fmt.Printf("[DEBUG] Found price in ancestors: %s\n", price)
				priceNearTitle = price
				return
			}

			fmt.Println("[DEBUG] No price found near this product title")
		}
	})

	if !foundTitle {
		fmt.Println("[DEBUG] No matching product title element found on page")
	}

	return priceNearTitle
}

// extractProductNameFromPage tries to extract the product name from the page
func extractProductNameFromPage(doc *goquery.Document, html string) string {
	// Try to get from URL first
	urlPattern := regexp.MustCompile(`https?://[^/]+/[^?#]*`)
	if match := urlPattern.FindString(html); match != "" {
		// Extract from URL path
		parts := strings.Split(match, "/")
		for i := len(parts) - 1; i >= 0; i-- {
			if parts[i] != "" && !strings.Contains(parts[i], ".") {
				// Clean the slug - remove product ID after colon
				productSlug := parts[i]
				if colonIdx := strings.Index(productSlug, ":"); colonIdx > 0 {
					productSlug = productSlug[:colonIdx]
				}

				// Clean the slug
				name := strings.ReplaceAll(productSlug, "-", " ")
				name = strings.ReplaceAll(name, "_", " ")
				// Remove numbers/IDs at the end
				name = regexp.MustCompile(`\s+\d+$`).ReplaceAllString(name, "")
				if len(name) > 3 {
					fmt.Printf("[DEBUG] Extracted product name from URL: '%s'\n", name)
					return name
				}
			}
		}
	}

	// Try to get from h1 tag
	h1Text := ""
	doc.Find("h1").Each(func(i int, s *goquery.Selection) {
		if i == 0 {
			h1Text = strings.TrimSpace(s.Text())
		}
	})
	if h1Text != "" && len(h1Text) < 100 {
		return h1Text
	}

	// Try to get from title tag
	title := doc.Find("title").First().Text()
	if title != "" {
		// Clean up common patterns like "Product Name | Store Name"
		parts := strings.Split(title, "|")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}

	return ""
}

// isSimilarProductName checks if two product names are similar
func isSimilarProductName(a, b string) bool {
	a = strings.ToLower(strings.TrimSpace(a))
	b = strings.ToLower(strings.TrimSpace(b))

	// Extract key words (ignore common words)
	commonWords := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true,
		"in": true, "on": true, "at": true, "to": true, "for": true,
		"of": true, "with": true, "by": true,
	}

	extractKeyWords := func(s string) []string {
		words := strings.Fields(s)
		var keyWords []string
		for _, word := range words {
			cleaned := strings.Trim(word, ".,!?;:")
			if !commonWords[cleaned] && len(cleaned) > 2 {
				keyWords = append(keyWords, cleaned)
			}
		}
		return keyWords
	}

	wordsA := extractKeyWords(a)
	wordsB := extractKeyWords(b)

	// If most key words match, consider them similar
	matches := 0
	for _, wa := range wordsA {
		for _, wb := range wordsB {
			if wa == wb {
				matches++
				break
			}
		}
	}

	// Need at least 70% match of the shorter list
	minLen := len(wordsA)
	if len(wordsB) < minLen {
		minLen = len(wordsB)
	}

	if minLen == 0 {
		return false
	}

	return float64(matches)/float64(minLen) >= 0.7
}

// findPriceInSiblings looks for price in sibling elements
func findPriceInSiblings(s *goquery.Selection) string {
	// Check next siblings
	for i := 0; i < 5; i++ {
		next := s.Next()
		if next.Length() == 0 {
			break
		}
		price := findPriceInElement(next)
		if price != "" {
			return price
		}
		s = next
	}

	// Check previous siblings
	s = s.Prev()
	for i := 0; i < 5; i++ {
		prev := s.Prev()
		if prev.Length() == 0 {
			break
		}
		price := findPriceInElement(prev)
		if price != "" {
			return price
		}
		s = prev
	}

	return ""
}

// findPriceInParentChildren looks in parent's children
func findPriceInParentChildren(s *goquery.Selection) string {
	parent := s.Parent()
	if parent.Length() == 0 {
		return ""
	}

	// Look through all children for price
	var foundPrice string
	parent.Children().Each(func(i int, child *goquery.Selection) {
		if foundPrice != "" {
			return
		}
		price := findPriceInElement(child)
		if price != "" {
			foundPrice = price
		}
	})

	return foundPrice
}

// findPriceInAncestors looks in ancestor elements
func findPriceInAncestors(s *goquery.Selection, maxLevels int) string {
	current := s.Parent()

	for level := 0; level < maxLevels && current.Length() > 0; level++ {
		// Look in this ancestor's direct children
		var foundPrice string
		current.Children().Each(func(i int, child *goquery.Selection) {
			if foundPrice != "" {
				return
			}
			price := findPriceInElement(child)
			if price != "" {
				foundPrice = price
			}
		})

		if foundPrice != "" {
			return foundPrice
		}

		current = current.Parent()
	}

	return ""
}

// findPriceInElement finds price within a single element
func findPriceInElement(s *goquery.Selection) string {
	// Check if element itself has price-related class/attribute
	class, _ := s.Attr("class")
	id, _ := s.Attr("id")

	classAndId := strings.ToLower(class + " " + id)
	isPriceElement := strings.Contains(classAndId, "price") ||
		strings.Contains(classAndId, "cost") ||
		strings.Contains(classAndId, "amount")

	if isPriceElement {
		// Try content attribute first
		if content, exists := s.Attr("content"); exists && content != "" {
			cleaned := cleanPrice(content)
			if cleaned != "" && isReasonablePrice(cleaned) {
				return "$" + cleaned
			}
		}

		// Try data-price attribute
		if dataPrice, exists := s.Attr("data-price"); exists && dataPrice != "" {
			cleaned := cleanPrice(dataPrice)
			if cleaned != "" && isReasonablePrice(cleaned) {
				return "$" + cleaned
			}
		}

		// Try text content
		text := strings.TrimSpace(s.Text())
		if len(text) < 50 { // Price should be short
			price := extractPriceFromText(text)
			if price != "" && isReasonablePrice(strings.TrimPrefix(price, "$")) {
				return price
			}
		}
	}

	// Look for price in children
	var foundPrice string
	s.Find(".price, [class*='price'], [itemprop='price'], [data-price]").Each(func(i int, priceEl *goquery.Selection) {
		if i == 0 { // Take first match
			// Try content attribute
			if content, exists := priceEl.Attr("content"); exists && content != "" {
				cleaned := cleanPrice(content)
				if cleaned != "" && isReasonablePrice(cleaned) {
					foundPrice = "$" + cleaned
					return
				}
			}

			// Try text
			text := strings.TrimSpace(priceEl.Text())
			if len(text) < 50 {
				price := extractPriceFromText(text)
				if price != "" && isReasonablePrice(strings.TrimPrefix(price, "$")) {
					foundPrice = price
				}
			}
		}
	})

	return foundPrice
}

// isReasonablePrice validates if a price is in a reasonable range
func isReasonablePrice(priceStr string) bool {
	cleaned := strings.ReplaceAll(priceStr, ",", "")
	var val float64
	n := regexp.MustCompile(`^(\d+(?:\.\d{1,2})?)$`).FindStringSubmatch(cleaned)
	if len(n) > 1 {
		fmt.Sscanf(n[1], "%f", &val)
		// Reasonable range for most products: $10 to $50,000
		return val >= 10 && val <= 50000
	}
	return false
}

// findPriceInProductContext looks for prices within product-related containers
func findPriceInProductContext(doc *goquery.Document) string {
	// Common product container selectors
	productContainers := []string{
		".product",
		".product-info",
		".product-details",
		".product-price-section",
		"#product",
		"[itemtype*='Product']",
		".item",
		".product-container",
	}

	for _, container := range productContainers {
		doc.Find(container).Each(func(i int, s *goquery.Selection) {
			// Within the product container, look for price elements
			price := findPriceInSelection(s)
			if price != "" {
				return
			}
		})
	}

	return ""
}

// findPriceInEcommerceStructure looks for prices in standard e-commerce HTML patterns
func findPriceInEcommerceStructure(doc *goquery.Document) string {
	// Priority selectors for price elements
	priceSelectors := []string{
		// Semantic HTML with itemprop
		"[itemprop='price']",
		"[itemprop='lowPrice']",
		// Common price class patterns
		".product-price",
		".price",
		".product-price-value",
		".sale-price",
		".current-price",
		".regular-price",
		"span.price[content]", // With content attribute
		// ID-based
		"#product-price",
		"#price",
		// Data attributes
		"[data-price]",
		"[data-product-price]",
	}

	for _, selector := range priceSelectors {
		var foundPrice string
		doc.Find(selector).Each(func(i int, s *goquery.Selection) {
			if i == 0 { // Take the first match
				// First try to get from content attribute
				if content, exists := s.Attr("content"); exists && content != "" {
					cleaned := cleanPrice(content)
					if cleaned != "" {
						foundPrice = "$" + cleaned
						return
					}
				}

				// Then try text content
				text := s.Text()
				if price := extractPriceFromText(text); price != "" {
					foundPrice = price
					return
				}
			}
		})

		if foundPrice != "" {
			return foundPrice
		}
	}

	return ""
}

// findMostProminentPrice finds the largest/most prominent price
func findMostProminentPrice(doc *goquery.Document) string {
	priceRegex := regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)

	type priceMatch struct {
		price      string
		size       float64
		inHeading  bool
		prominence int
	}

	var matches []priceMatch

	// Scan all text nodes for prices
	doc.Find("*").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())

		// Skip if text is too long (likely not a price element)
		if len(text) > 200 {
			return
		}

		if priceRegex.MatchString(text) {
			price := priceRegex.FindString(text)

			// Calculate prominence score
			prominence := 0

			// Higher score for being in headings
			tagName := goquery.NodeName(s)
			if tagName == "h1" || tagName == "h2" {
				prominence += 10
			}

			// Higher score for being in a price-related class
			if class, exists := s.Attr("class"); exists {
				if strings.Contains(strings.ToLower(class), "price") {
					prominence += 20
				}
				if strings.Contains(strings.ToLower(class), "product") {
					prominence += 10
				}
			}

			// Higher score for larger font size (if we can detect it)
			// For now, just use element hierarchy depth as proxy
			depth := 0
			s.Parents().Each(func(i int, parent *goquery.Selection) {
				depth++
			})
			prominence += (30 - depth) // Shallower = more prominent

			matches = append(matches, priceMatch{
				price:      price,
				prominence: prominence,
			})
		}
	})

	// Return the most prominent price
	if len(matches) > 0 {
		bestMatch := matches[0]
		for _, m := range matches[1:] {
			if m.prominence > bestMatch.prominence {
				bestMatch = m
			}
		}
		return bestMatch.price
	}

	return ""
}

// findPriceInSelection extracts price from a goquery selection
func findPriceInSelection(s *goquery.Selection) string {
	// Try common price selectors within this selection
	priceSelectors := []string{
		".price",
		"[itemprop='price']",
		".product-price",
		"span.price",
	}

	for _, selector := range priceSelectors {
		price := ""
		s.Find(selector).Each(func(i int, priceEl *goquery.Selection) {
			if i == 0 {
				if content, exists := priceEl.Attr("content"); exists {
					price = "$" + cleanPrice(content)
				} else {
					price = extractPriceFromText(priceEl.Text())
				}
			}
		})
		if price != "" {
			return price
		}
	}

	return ""
}

// extractPriceFromText extracts price from plain text
func extractPriceFromText(text string) string {
	priceRegex := regexp.MustCompile(`\$\d{1,3}(?:,\d{3})*(?:\.\d{2})?`)
	if match := priceRegex.FindString(text); match != "" {
		return match
	}
	return ""
}

// cleanPrice removes non-numeric characters except decimal point
func cleanPrice(price string) string {
	cleaned := regexp.MustCompile(`[^\d.]+`).ReplaceAllString(price, "")
	return cleaned
}
