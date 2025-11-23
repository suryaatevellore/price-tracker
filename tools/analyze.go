package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
)

type PriceRecord struct {
	Timestamp time.Time
	Name      string
	URL       string
	Price     string
	MinPrice  float64
	MaxPrice  float64
	Status    string
	Error     string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run analyze.go <csv_file_or_pattern> [product_name]")
		fmt.Println("\nExample:")
		fmt.Println("  go run analyze.go prices_2025-11-23.csv")
		fmt.Println("  go run analyze.go 'prices_*.csv'  # All price files")
		fmt.Println("  go run analyze.go prices_2025-11-23.csv \"Stowe Side Table\"")
		os.Exit(1)
	}

	pattern := os.Args[1]
	var productFilter string
	if len(os.Args) > 2 {
		productFilter = os.Args[2]
	}

	// Find matching files
	var csvFiles []string
	if matches, err := filepath.Glob(pattern); err == nil && len(matches) > 0 {
		csvFiles = matches
	} else {
		// Not a pattern, treat as single file
		csvFiles = []string{pattern}
	}

	fmt.Printf("Loading %d CSV file(s)...\n", len(csvFiles))

	// Load all CSV data
	var allRecords []PriceRecord
	for _, csvFile := range csvFiles {
		records, err := loadCSV(csvFile)
		if err != nil {
			log.Printf("Warning: Failed to load %s: %v", csvFile, err)
			continue
		}
		fmt.Printf("  Loaded %d records from %s\n", len(records), csvFile)
		allRecords = append(allRecords, records...)
	}

	if len(allRecords) == 0 {
		log.Fatal("No records loaded from any files")
	}

	fmt.Printf("\nTotal: %d records for %d products\n\n", len(allRecords), countUniqueProducts(allRecords))

	// Filter by product if specified
	if productFilter != "" {
		allRecords = filterByProduct(allRecords, productFilter)
		if len(allRecords) == 0 {
			log.Fatalf("No records found for product: %s", productFilter)
		}
		fmt.Printf("Filtered to %d records for: %s\n\n", len(allRecords), productFilter)
	}

	// Print statistics
	printStatistics(allRecords)

	// Generate charts
	fmt.Println("\nGenerating interactive HTML charts...")

	if err := generateCharts(allRecords, productFilter); err != nil {
		log.Fatalf("Failed to generate charts: %v", err)
	}

	fmt.Println("✅ Analysis complete!")
	fmt.Println("\nOpen price_analysis.html in your browser to view the charts")
}

func loadCSV(filename string) ([]PriceRecord, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("CSV file is empty or has no data rows")
	}

	var records []PriceRecord
	for i, row := range rows {
		if i == 0 {
			// Skip header
			continue
		}

		// Support both old (5 columns) and new (8 columns) format
		if len(row) < 5 {
			continue
		}

		timestamp, _ := time.Parse("2006-01-02 15:04:05", row[0])

		var minPrice, maxPrice float64
		var status, errorMsg string

		// New format with 8 columns
		if len(row) >= 8 {
			fmt.Sscanf(row[4], "%f", &minPrice)
			fmt.Sscanf(row[5], "%f", &maxPrice)
			status = row[6]
			errorMsg = row[7]
		} else {
			// Old format with 5 columns - parse price from string
			status = "success"
			if len(row) > 4 {
				errorMsg = row[4]
				if errorMsg != "" {
					status = "error"
				}
			}
			// Parse price from the Price column
			minPrice, maxPrice = parsePriceString(row[3])
		}

		record := PriceRecord{
			Timestamp: timestamp,
			Name:      row[1],
			URL:       row[2],
			Price:     row[3],
			MinPrice:  minPrice,
			MaxPrice:  maxPrice,
			Status:    status,
			Error:     errorMsg,
		}

		records = append(records, record)
	}

	return records, nil
}

// parsePriceString extracts min and max price from a price string
func parsePriceString(price string) (float64, float64) {
	// Remove currency symbols and clean
	price = stripNonNumeric(price)

	// Check if it's a range (e.g., "199 - 358")
	if idx := indexOf(price, "-"); idx != -1 {
		parts := []string{price[:idx], price[idx+1:]}
		if len(parts) == 2 {
			var min, max float64
			fmt.Sscanf(trim(parts[0]), "%f", &min)
			fmt.Sscanf(trim(parts[1]), "%f", &max)
			return min, max
		}
	}

	// Single price
	var priceVal float64
	fmt.Sscanf(price, "%f", &priceVal)
	return priceVal, priceVal
}

func stripNonNumeric(s string) string {
	result := ""
	for _, r := range s {
		if (r >= '0' && r <= '9') || r == '.' || r == '-' || r == ' ' {
			result += string(r)
		}
	}
	return result
}

func indexOf(s, substr string) int {
	for i := 0; i < len(s); i++ {
		if i+len(substr) <= len(s) && s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func trim(s string) string {
	start := 0
	end := len(s)
	for start < end && s[start] == ' ' {
		start++
	}
	for end > start && s[end-1] == ' ' {
		end--
	}
	return s[start:end]
}

func countUniqueProducts(records []PriceRecord) int {
	products := make(map[string]bool)
	for _, r := range records {
		products[r.Name] = true
	}
	return len(products)
}

func filterByProduct(records []PriceRecord, productName string) []PriceRecord {
	var filtered []PriceRecord
	for _, r := range records {
		if r.Name == productName {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

func printStatistics(records []PriceRecord) {
	fmt.Println("=== Price Statistics ===\n")

	// Group by product
	byProduct := make(map[string][]PriceRecord)
	for _, r := range records {
		if r.Status == "success" {
			byProduct[r.Name] = append(byProduct[r.Name], r)
		}
	}

	// Print stats for each product
	for name, productRecords := range byProduct {
		if len(productRecords) == 0 {
			continue
		}

		sort.Slice(productRecords, func(i, j int) bool {
			return productRecords[i].Timestamp.Before(productRecords[j].Timestamp)
		})

		minPrice := productRecords[0].MinPrice
		maxPrice := productRecords[0].MaxPrice
		var avgMin float64

		for _, r := range productRecords {
			if r.MinPrice < minPrice {
				minPrice = r.MinPrice
			}
			if r.MaxPrice > maxPrice {
				maxPrice = r.MaxPrice
			}
			avgMin += r.MinPrice
		}
		avgMin /= float64(len(productRecords))

		latest := productRecords[len(productRecords)-1]

		fmt.Printf("%s:\n", name)
		fmt.Printf("  Checks: %d\n", len(productRecords))
		fmt.Printf("  Min Price: $%.2f\n", minPrice)
		fmt.Printf("  Max Price: $%.2f\n", maxPrice)
		fmt.Printf("  Avg Min: $%.2f\n", avgMin)
		fmt.Printf("  Latest: %s\n", latest.Price)
		fmt.Printf("  Last Checked: %s\n", latest.Timestamp.Format("2006-01-02 15:04:05"))
		fmt.Println()
	}
}

func generateCharts(records []PriceRecord, productFilter string) error {
	page := components.NewPage()
	page.SetLayout(components.PageFlexLayout)

	// Generate price trends chart
	trendsChart := createPriceTrendsChart(records)
	page.AddCharts(trendsChart)

	// Generate price comparison chart (only if multiple products)
	if productFilter == "" && countUniqueProducts(records) > 1 {
		comparisonChart := createPriceComparisonChart(records)
		page.AddCharts(comparisonChart)
	}

	// Save to HTML file
	f, err := os.Create("price_analysis.html")
	if err != nil {
		return err
	}
	defer f.Close()

	return page.Render(f)
}

func createPriceTrendsChart(records []PriceRecord) *charts.Line {
	line := charts.NewLine()
	line.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{
			Title:    "Price Trends Over Time",
			Subtitle: "Track price changes for your products",
		}),
		charts.WithTooltipOpts(opts.Tooltip{Show: opts.Bool(true)}),
		charts.WithLegendOpts(opts.Legend{Show: opts.Bool(true)}),
		charts.WithDataZoomOpts(opts.DataZoom{
			Type:  "slider",
			Start: 0,
			End:   100,
		}),
	)

	// Group by product
	byProduct := make(map[string][]PriceRecord)
	for _, r := range records {
		if r.Status == "success" {
			byProduct[r.Name] = append(byProduct[r.Name], r)
		}
	}

	// Sort each product's records by timestamp
	for name := range byProduct {
		sort.Slice(byProduct[name], func(i, j int) bool {
			return byProduct[name][i].Timestamp.Before(byProduct[name][j].Timestamp)
		})
	}

	// Prepare X-axis (timestamps)
	var xAxis []string
	allTimestamps := make(map[string]bool)
	for _, productRecords := range byProduct {
		for _, r := range productRecords {
			ts := r.Timestamp.Format("01/02 15:04")
			allTimestamps[ts] = true
		}
	}

	for ts := range allTimestamps {
		xAxis = append(xAxis, ts)
	}
	sort.Strings(xAxis)

	line.SetXAxis(xAxis)

	// Add series for each product
	for name, productRecords := range byProduct {
		minPriceData := make([]opts.LineData, 0)
		maxPriceData := make([]opts.LineData, 0)

		timestampMap := make(map[string]PriceRecord)
		for _, r := range productRecords {
			ts := r.Timestamp.Format("01/02 15:04")
			timestampMap[ts] = r
		}

		hasRange := false
		for _, r := range productRecords {
			if r.MinPrice != r.MaxPrice {
				hasRange = true
				break
			}
		}

		for _, ts := range xAxis {
			if r, ok := timestampMap[ts]; ok {
				minPriceData = append(minPriceData, opts.LineData{Value: r.MinPrice})
				if hasRange {
					maxPriceData = append(maxPriceData, opts.LineData{Value: r.MaxPrice})
				}
			} else {
				minPriceData = append(minPriceData, opts.LineData{Value: "-"})
				if hasRange {
					maxPriceData = append(maxPriceData, opts.LineData{Value: "-"})
				}
			}
		}

		line.AddSeries(name+" (Min)", minPriceData).
			SetSeriesOptions(
				charts.WithLineChartOpts(opts.LineChart{Smooth: opts.Bool(true)}),
				charts.WithMarkPointNameTypeItemOpts(
					opts.MarkPointNameTypeItem{Name: "Min", Type: "min"},
					opts.MarkPointNameTypeItem{Name: "Max", Type: "max"},
				),
			)

		if hasRange {
			line.AddSeries(name+" (Max)", maxPriceData).
				SetSeriesOptions(
					charts.WithLineChartOpts(opts.LineChart{
						Smooth:       opts.Bool(true),
						ConnectNulls: opts.Bool(true),
					}),
					charts.WithLineStyleOpts(opts.LineStyle{Type: "dashed"}),
				)
		}
	}

	return line
}

func createPriceComparisonChart(records []PriceRecord) *charts.Bar {
	bar := charts.NewBar()
	bar.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{
			Title:    "Latest Price Comparison",
			Subtitle: "Compare current prices across products",
		}),
		charts.WithTooltipOpts(opts.Tooltip{Show: opts.Bool(true)}),
		charts.WithLegendOpts(opts.Legend{Show: opts.Bool(true)}),
	)

	// Get latest price for each product
	byProduct := make(map[string]PriceRecord)
	for _, r := range records {
		if r.Status == "success" {
			if existing, ok := byProduct[r.Name]; !ok || r.Timestamp.After(existing.Timestamp) {
				byProduct[r.Name] = r
			}
		}
	}

	// Prepare data
	var products []string
	var minPrices []opts.BarData
	var maxPrices []opts.BarData

	for name, r := range byProduct {
		products = append(products, name)
		minPrices = append(minPrices, opts.BarData{Value: r.MinPrice})
		maxPrices = append(maxPrices, opts.BarData{Value: r.MaxPrice})
	}

	bar.SetXAxis(products)
	bar.AddSeries("Min Price", minPrices)
	bar.AddSeries("Max Price", maxPrices)

	return bar
}
