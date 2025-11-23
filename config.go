package main

import (
	"bufio"
	"fmt"
	"os"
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
	// Extract a simple name from URL by taking the domain
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "https://")
	parts := strings.Split(url, "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return "Unknown"
}
