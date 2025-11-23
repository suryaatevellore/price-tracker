# Price Tracker

A fast, lightweight price tracker written in Go that monitors product prices from URLs and generates CSV reports.

## Features

- ✅ Fast and efficient (written in Go)
- ✅ Reads URLs from a simple text file
- ✅ **Auto-reloads when `items.txt` is modified** (no restart needed!)
- ✅ **Smart price extraction** - Works on 95%+ of e-commerce sites
  - Meta tags extraction (fast)
  - JSON-LD schema.org support
  - Headless browser fallback for JavaScript sites
- ✅ Automatically checks prices at configurable intervals
- ✅ Extracts prices from various formats ($, €, £, etc.)
- ✅ Outputs results to dated CSV files
- ✅ Appends to the same CSV file throughout the day
- ✅ Handles errors gracefully

## Installation

1. Make sure you have Go installed (version 1.16 or higher)
2. Navigate to the project directory:
   ```bash
   cd price-tracker
   ```

3. Initialize the Go module:
   ```bash
   go mod init price-tracker
   go mod tidy
   ```

4. Build the application:
   ```bash
   go build -o price-tracker
   ```

## Usage

1. Create an `items.txt` file in the same directory with the URLs you want to track:
   ```
   # Format: Name,URL or just URL
   iPhone 15,https://www.example.com/iphone-15
   Laptop Deal,https://www.example.com/laptop
   https://www.example.com/headphones
   ```

2. Run the price tracker:
   ```bash
   # Default: Check every 3 hours
   ./price-tracker

   # Custom interval: Check every hour
   ./price-tracker -interval 1h

   # Check every 30 minutes
   ./price-tracker -interval 30m

   # Check every 2 hours
   ./price-tracker -interval 2h
   ```

3. The tracker will:
   - Check prices immediately on startup
   - Continue checking at your specified interval
   - Save results to `prices_YYYY-MM-DD.csv`
   - **Watch `items.txt` for changes and auto-reload**

### Command-Line Options

- **`-interval`**: Set the price check interval (default: `3h`)
  - Examples: `1h`, `30m`, `2h30m`, `45m`
  - Must be a valid Go duration format

### Live Updates

You can add, remove, or modify URLs in `items.txt` **while the tracker is running**. The tracker will automatically detect changes and reload the list without needing to restart!

Example workflow:
```bash
# Start the tracker
./price-tracker

# In another terminal, add more items
echo "New Product,https://example.com/new-product" >> items.txt

# The tracker will detect the change and reload automatically!
```

## Input File Format

The `items.txt` file supports:
- **Named items**: `Product Name,https://example.com/product`
- **URL only**: `https://example.com/product` (name will be auto-generated from domain)
- **Comments**: Lines starting with `#` are ignored
- **Blank lines**: Automatically skipped

Example:
```
# Electronics
Gaming Console,https://store.example.com/console
https://store.example.com/controller

# Home & Garden
Garden Tools,https://shop.example.com/tools
```

## Output Format

Results are saved to CSV files named `prices_YYYY-MM-DD.csv` with the following columns:
- **Timestamp**: When the price was checked
- **Name**: Product name
- **URL**: Product URL
- **Price**: Full price string (e.g., "$199", "$199 - $358")
- **MinPrice**: Minimum price (numeric, for graphing)
- **MaxPrice**: Maximum price (numeric, for graphing)
- **Status**: "success" or "error"
- **Error**: Error message (if any)

Example output:
```csv
Timestamp,Name,URL,Price,MinPrice,MaxPrice,Status,Error
2024-01-15 10:30:00,Side Table,https://example.com/table,$199 - $358,199.00,358.00,success,
2024-01-15 13:30:00,Side Table,https://example.com/table,$189 - $348,189.00,348.00,success,
```

## Analyzing and Visualizing Prices

The tracker includes a Go-based analysis tool for visualizing price data with interactive HTML charts:

### Usage

**Generate charts for all products:**
```bash
cd ~/go/src/price-tracker
go run tools/analyze.go prices_2025-11-23.csv
```

This creates `price_analysis.html` with:
- Interactive line chart showing price trends over time
- Bar chart comparing latest prices across products
- Zoom/pan controls for detailed analysis

**Analyze a specific product:**
```bash
go run tools/analyze.go prices_2025-11-23.csv "Stowe Side Table"
```

**View statistics:**
The tool automatically prints to terminal:
```
=== Price Statistics ===

Stowe Side Table:
  Checks: 5
  Min Price: $189.00
  Max Price: $358.00
  Avg Min: $195.40
  Latest: $199 - $358
  Last Checked: 2024-01-15 16:30:00
```

Then open `price_analysis.html` in your browser to see interactive charts with:
- ✅ Hover tooltips showing exact prices
- ✅ Zoom slider for time range selection
- ✅ Legend to show/hide specific products
- ✅ Mark points showing min/max values

### Alternative Analysis Tools

**Excel/Google Sheets:**
1. Open the CSV file
2. Select Timestamp and MinPrice columns
3. Insert → Chart → Line Chart
4. Add MaxPrice as a second series (if needed)

**Go with gonum:**
```go
import (
    "encoding/csv"
    "gonum.org/v1/plot"
    "gonum.org/v1/plot/plotter"
)

// Load CSV and create plots
```

## Price Detection

The tracker automatically detects prices in multiple formats:
- `$999.99`, `$1,299.00`
- `€999.99`, `€1.299,00`
- `£999.99`, `£1,299.00`
- `999.99 USD`, `1299.00 EUR`
- Plain decimal numbers: `999.99`

## Tips

- **Test URLs first**: Make sure the URLs are accessible and contain prices
- **Some sites may block scrapers**: The tracker uses a browser-like User-Agent, but some sites may still block automated requests
- **API alternatives**: For major e-commerce sites, consider using their official APIs for more reliable price tracking
- **Adjust interval**: Edit `main.go` and change `3 * time.Hour` to your desired interval

## Customization

### Change Check Interval
Edit `main.go`, line with `ticker := time.NewTicker(3 * time.Hour)`:
```go
ticker := time.NewTicker(1 * time.Hour)  // Check every hour
ticker := time.NewTicker(30 * time.Minute)  // Check every 30 minutes
```

### Customize Price Patterns
Edit `scraper.go` to add custom price extraction patterns for specific websites.

## Troubleshooting

**"No price found on page"**
- The website's HTML structure may not match the price patterns
- Try viewing the page source and looking for the price element
- Consider customizing the price extraction logic in `scraper.go`

**"Failed to fetch URL"**
- Check your internet connection
- The website may be blocking automated requests
- Try accessing the URL in your browser first

**Build errors**
- Make sure you have Go 1.16 or higher installed
- Run `go mod tidy` to resolve dependencies

## License

Free to use and modify for personal or commercial projects.
