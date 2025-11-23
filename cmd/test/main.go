package main

import (
	"fmt"
	"os"

	"price-tracker/pkg/scraper"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: test <URL> [--variants]")
		fmt.Println("\nExample:")
		fmt.Println("  test https://www.example.com/product")
		fmt.Println("  test https://www.example.com/product --variants  # Discover all sizes/colors")
		fmt.Println("\nNote: Now uses browser automation + smart DOM parsing for better accuracy")
		os.Exit(1)
	}

	url := os.Args[1]
	checkVariants := len(os.Args) > 2 && os.Args[2] == "--variants"

	fmt.Printf("Testing price scraper for: %s\n", url)

	if checkVariants {
		fmt.Println("Discovering all product variants (sizes/colors)...\n")
		variants, err := scraper.FetchAllVariantPrices(url)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\n✅ Found %d variant(s):\n\n", len(variants))
		for _, v := range variants {
			fmt.Printf("  %s: %s\n", v.Variant, v.Price)
		}

		fmt.Printf("\nSummary: %s\n", scraper.FormatVariantPrices(variants))
		return
	}

	// Try simple HTTP extraction first (fast)
	fmt.Println("Attempting fast HTTP extraction...")
	price, err := scraper.FetchPrice(url)
	if err == nil && price != "" {
		fmt.Printf("✅ Found price (HTTP): %s\n", price)
		return
	}
	fmt.Printf("HTTP extraction failed: %v\n", err)

	// Fallback to browser automation for JavaScript-heavy sites
	fmt.Println("\nFalling back to browser automation + smart DOM parsing...")
	price, err = scraper.FetchPriceWithSmartDOM(url)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Found price (Browser): %s\n", price)
}
