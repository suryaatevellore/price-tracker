package scraper

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

// VariantPrice represents a price for a specific product variant
type VariantPrice struct {
	Variant string  // e.g., "6' x 9'", "Large", "Red"
	Price   string  // e.g., "$549"
}

// FetchAllVariantPrices discovers and fetches prices for all product variants
func FetchAllVariantPrices(url string) ([]VariantPrice, error) {
	// Launch headless browser
	path, _ := launcher.LookPath()
	u := launcher.New().Bin(path).Headless(true).MustLaunch()

	browser := rod.New().ControlURL(u).MustConnect()
	defer browser.MustClose()

	page := browser.Timeout(BrowserTimeout).MustPage(url)
	page.MustWaitLoad()

	// Wait longer for JavaScript to fully render variants
	log.Println("Waiting for JavaScript to load variants...")
	time.Sleep(3 * time.Second)
	page.MustWaitIdle()

	// Additional wait to ensure all dynamic content is loaded
	time.Sleep(2 * time.Second)

	// Comprehensive variant selector patterns
	selectors := []struct {
		selector string
		sType    string
	}{
		// Specific product-variant pattern (Diffusione and similar sites) - try most specific first
		{`div.product-variant[data-variant-option-value-id]`, "div"},
		{`div[class="product-variant"]`, "div"},
		{`div.product-variants div.product-variant`, "div"},
		{`div[class*="product-variant"]`, "div"},
		// Select dropdowns
		{`select[name*="size" i]`, "select"},
		{`select[id*="size" i]`, "select"},
		{`select[name*="variant" i]`, "select"},
		{`select[class*="variant" i]`, "select"},
		{`select[name*="option" i]`, "select"},
		// Radio buttons (common in Shopify)
		{`input[type="radio"][name*="size" i]`, "radio"},
		{`input[type="radio"][name*="Size" i]`, "radio"},
		{`input[type="radio"][name*="option" i]`, "radio"},
		// Buttons with variant data
		{`button[data-variant-id]`, "button"},
		{`button[data-variant]`, "button"},
		{`div[class*="variant"] button`, "button"},
		{`div[class*="size"] button`, "button"},
		// Labels for radio inputs (styled as buttons)
		{`label[for*="size" i]`, "label"},
		{`label[for*="variant" i]`, "label"},
		// Clickable divs/spans
		{`div[data-variant-value]`, "div"},
		{`span[data-variant-value]`, "div"},
		{`div[data-variant-option-value-id]`, "div"},
	}

	var variantElements []*rod.Element
	var selectorType string

	// Find the first matching variant selector
	for _, sel := range selectors {
		els, err := page.Timeout(2 * time.Second).Elements(sel.selector)
		if err == nil && len(els) > 0 {
			variantElements = els
			selectorType = sel.sType
			log.Printf("Found %d variant elements using selector: %s (type: %s)", len(els), sel.selector, sel.sType)

			// Don't break immediately - continue checking for better matches
			// Prefer selectors that find more specific variant elements
			if len(els) > 2 || strings.Contains(sel.selector, "data-variant") {
				break
			}
		}
	}

	if len(variantElements) == 0 {
		log.Println("No variant selectors found, trying to get single price")
		// No variants found, just get the single price
		html, _ := page.HTML()
		price := ExtractPrice(html)
		if price == "" {
			return nil, fmt.Errorf("no price found")
		}
		return []VariantPrice{{Variant: "default", Price: price}}, nil
	}

	// Handle different selector types
	switch selectorType {
	case "select":
		return handleSelectVariants(page, variantElements[0])
	case "radio":
		return handleRadioVariants(page, variantElements)
	case "button":
		return handleButtonVariants(page, variantElements)
	case "label":
		return handleLabelVariants(page, variantElements)
	case "div":
		return handleDivVariants(page, variantElements)
	}

	return nil, fmt.Errorf("unsupported variant type")
}

func handleSelectVariants(page *rod.Page, selectElement *rod.Element) ([]VariantPrice, error) {
	options, err := selectElement.Elements("option")
	if err != nil || len(options) == 0 {
		html, _ := page.HTML()
		price := ExtractPrice(html)
		return []VariantPrice{{Variant: "default", Price: price}}, nil
	}

	log.Printf("Found %d options in select", len(options))
	var variantPrices []VariantPrice

	for i, option := range options {
		variantName, _ := option.Text()
		variantName = strings.TrimSpace(variantName)

		if variantName == "" || strings.Contains(strings.ToLower(variantName), "select") {
			continue
		}

		log.Printf("Checking option %d/%d: %s", i+1, len(options), variantName)

		err := option.MustClick()
		if err != nil {
			log.Printf("  Failed to click: %v", err)
			continue
		}

		time.Sleep(1500 * time.Millisecond)
		page.MustWaitIdle()

		html, _ := page.HTML()
		price := ExtractPrice(html)

		if price != "" {
			variantPrices = append(variantPrices, VariantPrice{
				Variant: variantName,
				Price:   price,
			})
			log.Printf("  Found price: %s", price)
		}
	}

	return variantPrices, nil
}

func handleRadioVariants(page *rod.Page, radioElements []*rod.Element) ([]VariantPrice, error) {
	log.Printf("Processing %d radio buttons", len(radioElements))
	var variantPrices []VariantPrice

	for i, radio := range radioElements {
		// Get variant name from value or label
		variantNamePtr, _ := radio.Attribute("value")
		variantName := ""
		if variantNamePtr != nil {
			variantName = *variantNamePtr
		}

		if variantName == "" {
			dataVariant, _ := radio.Attribute("data-variant-value")
			if dataVariant != nil {
				variantName = *dataVariant
			}
		}

		// If still empty, try to find associated label
		if variantName == "" {
			idPtr, _ := radio.Attribute("id")
			if idPtr != nil && *idPtr != "" {
				label, err := page.Element(fmt.Sprintf(`label[for="%s"]`, *idPtr))
				if err == nil {
					labelText, _ := label.Text()
					variantName = labelText
				}
			}
		}

		variantName = strings.TrimSpace(variantName)
		log.Printf("Checking radio %d/%d: %s", i+1, len(radioElements), variantName)

		// Click the radio button
		radio.MustClick()

		time.Sleep(1500 * time.Millisecond)
		page.MustWaitIdle()

		html, _ := page.HTML()
		price := ExtractPrice(html)

		if price != "" && variantName != "" {
			variantPrices = append(variantPrices, VariantPrice{
				Variant: variantName,
				Price:   price,
			})
			log.Printf("  Found price: %s", price)
		}
	}

	return variantPrices, nil
}

func handleButtonVariants(page *rod.Page, buttonElements []*rod.Element) ([]VariantPrice, error) {
	log.Printf("Processing %d buttons", len(buttonElements))
	var variantPrices []VariantPrice

	for i, button := range buttonElements {
		variantName, _ := button.Text()
		variantName = strings.TrimSpace(variantName)

		if variantName == "" {
			dataVariant, _ := button.Attribute("data-variant")
			if dataVariant != nil {
				variantName = *dataVariant
			}
		}
		if variantName == "" {
			dataValue, _ := button.Attribute("data-variant-value")
			if dataValue != nil {
				variantName = *dataValue
			}
		}

		log.Printf("Checking button %d/%d: %s", i+1, len(buttonElements), variantName)

		button.MustClick()

		time.Sleep(1500 * time.Millisecond)
		page.MustWaitIdle()

		html, _ := page.HTML()
		price := ExtractPrice(html)

		if price != "" && variantName != "" {
			variantPrices = append(variantPrices, VariantPrice{
				Variant: variantName,
				Price:   price,
			})
			log.Printf("  Found price: %s", price)
		}
	}

	return variantPrices, nil
}

func handleLabelVariants(page *rod.Page, labelElements []*rod.Element) ([]VariantPrice, error) {
	log.Printf("Processing %d labels", len(labelElements))
	var variantPrices []VariantPrice

	for i, label := range labelElements {
		variantName, _ := label.Text()
		variantName = strings.TrimSpace(variantName)

		log.Printf("Checking label %d/%d: %s", i+1, len(labelElements), variantName)

		label.MustClick()

		time.Sleep(1500 * time.Millisecond)
		page.MustWaitIdle()

		html, _ := page.HTML()
		price := ExtractPrice(html)

		if price != "" && variantName != "" {
			variantPrices = append(variantPrices, VariantPrice{
				Variant: variantName,
				Price:   price,
			})
			log.Printf("  Found price: %s", price)
		}
	}

	return variantPrices, nil
}

func handleDivVariants(page *rod.Page, divElements []*rod.Element) ([]VariantPrice, error) {
	log.Printf("Processing %d divs/spans", len(divElements))
	var variantPrices []VariantPrice

	for i, div := range divElements {
		// Strategy: Get variant name from multiple sources
		variantName := ""

		// Method 1: Check for inner span or text elements with the actual color/variant name
		// Many sites use structure like: <div class="product-variant"><span>Brass</span></div>
		innerSpan, _ := div.Element("span")
		if innerSpan != nil {
			spanText, _ := innerSpan.Text()
			if strings.TrimSpace(spanText) != "" {
				variantName = strings.TrimSpace(spanText)
			}
		}

		// Method 2: Try direct text content
		if variantName == "" {
			textContent, _ := div.Text()
			textContent = strings.TrimSpace(textContent)
			if textContent != "" {
				variantName = textContent
			}
		}

		// Method 3: Try title attribute
		if variantName == "" {
			titleAttr, _ := div.Attribute("title")
			if titleAttr != nil && *titleAttr != "" {
				variantName = *titleAttr
			}
		}

		// Method 4: Try data-original-title
		if variantName == "" {
			originalTitleAttr, _ := div.Attribute("data-original-title")
			if originalTitleAttr != nil && *originalTitleAttr != "" {
				variantName = *originalTitleAttr
			}
		}

		// Method 5: Try aria-label
		if variantName == "" {
			ariaLabel, _ := div.Attribute("aria-label")
			if ariaLabel != nil && *ariaLabel != "" {
				variantName = *ariaLabel
			}
		}

		// Method 6: Try data-variant-value
		if variantName == "" {
			dataValue, _ := div.Attribute("data-variant-value")
			if dataValue != nil && *dataValue != "" {
				variantName = *dataValue
			}
		}

		// Skip if still no name found
		if variantName == "" {
			dataID, _ := div.Attribute("data-variant-option-value-id")
			if dataID != nil && *dataID != "" {
				log.Printf("Skipping div %d/%d: no readable name, only ID %s", i+1, len(divElements), *dataID)
			} else {
				log.Printf("Skipping div %d/%d: no variant name found", i+1, len(divElements))
			}
			continue
		}

		log.Printf("Checking div %d/%d: %s", i+1, len(divElements), variantName)

		div.MustClick()

		// Wait for price update after clicking variant
		time.Sleep(2000 * time.Millisecond)
		page.MustWaitIdle()

		html, _ := page.HTML()
		price := ExtractPrice(html)

		if price != "" {
			variantPrices = append(variantPrices, VariantPrice{
				Variant: variantName,
				Price:   price,
			})
			log.Printf("  Found price: %s", price)
		} else {
			log.Printf("  No price found for variant: %s", variantName)
		}
	}

	return variantPrices, nil
}

// FormatVariantPrices creates a summary string from variant prices
func FormatVariantPrices(variants []VariantPrice) string {
	if len(variants) == 0 {
		return ""
	}

	if len(variants) == 1 {
		return variants[0].Price
	}

	// Create a summary showing all variants
	var parts []string
	for _, v := range variants {
		parts = append(parts, fmt.Sprintf("%s: %s", v.Variant, v.Price))
	}

	return strings.Join(parts, " | ")
}
