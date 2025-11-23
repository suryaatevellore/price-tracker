package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

var (
	itemsMutex sync.RWMutex
	currentItems []Item
)

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}


func main() {
	// Define command-line flags
	refreshInterval := flag.Duration("interval", 3*time.Hour, "Price check interval (e.g., 1h, 30m, 2h30m)")
	flag.Parse()


	log.Println("Price Tracker Starting...")
	log.Printf("Check interval: %v\n", *refreshInterval)

	// Load configuration
	items, err := loadItems("items.txt")
	if err != nil {
		log.Fatalf("Failed to load items: %v", err)
	}

	if len(items) == 0 {
		log.Fatal("No items found in items.txt. Please add URLs to track.")
	}

	log.Printf("Loaded %d items to track\n", len(items))

	// Initialize current items
	itemsMutex.Lock()
	currentItems = items
	itemsMutex.Unlock()

	// Set up file watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatalf("Failed to create file watcher: %v", err)
	}
	defer watcher.Close()

	// Watch the current directory to handle atomic writes (editors like vim, vscode)
	err = watcher.Add(".")
	if err != nil {
		log.Fatalf("Failed to watch directory: %v", err)
	}
	log.Println("Watching items.txt for changes...")

	// Run first check immediately
	runPriceCheck(getCurrentItems())

	// Set up ticker with user-specified interval
	ticker := time.NewTicker(*refreshInterval)
	defer ticker.Stop()

	log.Printf("Price tracker running. Will check prices every %v. Press Ctrl+C to stop.\n", *refreshInterval)

	// Main event loop
	for {
		select {
		case <-ticker.C:
			runPriceCheck(getCurrentItems())

		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			// Only reload if items.txt was modified
			if event.Name == "items.txt" || event.Name == "./items.txt" {
				// Watch for write, create, or rename events (handles atomic writes)
				if event.Op&fsnotify.Write == fsnotify.Write ||
				   event.Op&fsnotify.Create == fsnotify.Create ||
				   event.Op&fsnotify.Rename == fsnotify.Rename {
					log.Println("items.txt modified, reloading...")
					// Small delay to ensure file write is complete
					time.Sleep(100 * time.Millisecond)
					if err := reloadItems(); err != nil {
						log.Printf("Error reloading items: %v\n", err)
					} else {
						log.Printf("Successfully reloaded %d items\n", len(getCurrentItems()))
					}
				}
			}

		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Printf("File watcher error: %v\n", err)
		}
	}
}

func getCurrentItems() []Item {
	itemsMutex.RLock()
	defer itemsMutex.RUnlock()
	// Return a copy to avoid race conditions
	items := make([]Item, len(currentItems))
	copy(items, currentItems)
	return items
}

func reloadItems() error {
	items, err := loadItems("items.txt")
	if err != nil {
		return err
	}

	if len(items) == 0 {
		return fmt.Errorf("no items found in items.txt")
	}

	itemsMutex.Lock()
	currentItems = items
	itemsMutex.Unlock()

	return nil
}

// parsePriceRange extracts min and max price from a price string
func parsePriceRange(price string) (float64, float64) {
	// Remove currency symbols and clean the string
	cleaned := strings.ReplaceAll(price, "$", "")
	cleaned = strings.ReplaceAll(cleaned, "€", "")
	cleaned = strings.ReplaceAll(cleaned, "£", "")
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	cleaned = strings.TrimSpace(cleaned)

	// Check if it's a range (e.g., "199 - 358")
	if strings.Contains(cleaned, "-") {
		parts := strings.Split(cleaned, "-")
		if len(parts) == 2 {
			var min, max float64
			fmt.Sscanf(strings.TrimSpace(parts[0]), "%f", &min)
			fmt.Sscanf(strings.TrimSpace(parts[1]), "%f", &max)
			return min, max
		}
	}

	// Single price
	var priceVal float64
	fmt.Sscanf(cleaned, "%f", &priceVal)
	return priceVal, priceVal
}

func runPriceCheck(items []Item) {
	log.Println("Starting price check...")

	results := make([]PriceResult, 0, len(items))

	for _, item := range items {
		log.Printf("Checking price for: %s\n", item.Name)
		price, err := fetchPrice(item.URL)

		result := PriceResult{
			Timestamp: time.Now(),
			Name:      item.Name,
			URL:       item.URL,
		}

		if err != nil {
			log.Printf("Error fetching price for %s: %v\n", item.Name, err)
			result.Price = "Error"
			result.Status = "error"
			result.Error = err.Error()
			result.MinPrice = 0
			result.MaxPrice = 0
		} else {
			result.Price = price
			result.Status = "success"
			result.MinPrice, result.MaxPrice = parsePriceRange(price)
			log.Printf("Found price for %s: %s\n", item.Name, price)
		}

		results = append(results, result)
	}

	// Save results to CSV
	if err := saveResults(results); err != nil {
		log.Printf("Error saving results: %v\n", err)
	} else {
		log.Println("Results saved successfully")
	}
}

func saveResults(results []PriceResult) error {
	// Create filename with current date
	filename := fmt.Sprintf("prices_%s.csv", time.Now().Format("2006-01-02"))

	log.Printf("Saving %d results to %s\n", len(results), filename)

	// Check if file exists to determine if we need to write headers
	fileExists := false
	if _, err := os.Stat(filename); err == nil {
		fileExists = true
	}

	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header if file is new
	if !fileExists {
		log.Printf("Creating new CSV file with headers\n")
		if err := writer.Write([]string{"Timestamp", "Name", "URL", "Price", "MinPrice", "MaxPrice", "Status", "Error"}); err != nil {
			return fmt.Errorf("failed to write header: %w", err)
		}
	}

	// Write results
	for _, result := range results {
		record := []string{
			result.Timestamp.Format("2006-01-02 15:04:05"),
			result.Name,
			result.URL,
			result.Price,
			fmt.Sprintf("%.2f", result.MinPrice),
			fmt.Sprintf("%.2f", result.MaxPrice),
			result.Status,
			result.Error,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	// Explicitly flush and sync to ensure data is written
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("failed to flush CSV writer: %w", err)
	}

	if err := file.Sync(); err != nil {
		return fmt.Errorf("failed to sync file to disk: %w", err)
	}

	log.Printf("Successfully wrote %d records to %s\n", len(results), filename)
	return nil
}
