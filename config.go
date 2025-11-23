package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type Item struct {
	Name string
	URL  string
}

func loadItems(filename string) ([]Item, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var items []Item
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse line: format can be "URL" or "Name,URL"
		parts := strings.SplitN(line, ",", 2)

		var item Item
		if len(parts) == 2 {
			item.Name = strings.TrimSpace(parts[0])
			item.URL = strings.TrimSpace(parts[1])
		} else {
			item.URL = strings.TrimSpace(parts[0])
			item.Name = extractNameFromURL(item.URL)
		}

		if item.URL == "" {
			return nil, fmt.Errorf("invalid URL on line %d", lineNum)
		}

		items = append(items, item)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return items, nil
}

func extractNameFromURL(url string) string {
	// Extract a meaningful name from URL path
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "https://")

	// Split by / to get path components
	parts := strings.Split(url, "/")

	// Try to find product name in path (usually after /products/ or similar)
	for i, part := range parts {
		// Look for common product path indicators
		if part == "products" || part == "product" || part == "p" || part == "dp" || part == "item" {
			if i+1 < len(parts) && parts[i+1] != "" {
				productSlug := parts[i+1]
				// Remove query parameters
				if idx := strings.Index(productSlug, "?"); idx != -1 {
					productSlug = productSlug[:idx]
				}
				// Clean up the slug: remove ID suffixes and format nicely
				return cleanProductName(productSlug)
			}
		}
	}

	// Fallback: try the last meaningful path component
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "" && !strings.Contains(parts[i], "?") {
			return cleanProductName(parts[i])
		}
	}

	// Last resort: use domain
	if len(parts) > 0 {
		return parts[0]
	}
	return "Unknown"
}

func cleanProductName(slug string) string {
	// Remove common ID patterns (e.g., -h12194, -12345)
	re := regexp.MustCompile(`-[a-z]?\d+$`)
	slug = re.ReplaceAllString(slug, "")

	// Replace hyphens and underscores with spaces
	slug = strings.ReplaceAll(slug, "-", " ")
	slug = strings.ReplaceAll(slug, "_", " ")

	// Capitalize first letter of each word
	words := strings.Fields(slug)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " ")
}
