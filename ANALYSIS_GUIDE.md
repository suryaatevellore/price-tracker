# Price Analysis with Go

## 📊 Improved CSV Format for Analysis

The price tracker now outputs CSV files optimized for data analysis:

### CSV Columns
| Column | Type | Purpose | Example |
|--------|------|---------|---------|
| Timestamp | DateTime | When checked | 2025-11-23 10:00:00 |
| Name | String | Product name | Stowe Side Table |
| URL | String | Product URL | https://... |
| Price | String | Human-readable price | $199 - $358 |
| **MinPrice** | Float | Numeric minimum (for graphing) | 199.00 |
| **MaxPrice** | Float | Numeric maximum (for graphing) | 358.00 |
| Status | String | success/error | success |
| Error | String | Error message if any | |

## 🚀 Using the Go Analysis Tool

### Quick Start

1. **Run price tracker and collect data:**
   ```bash
   cd ~/go/src/price-tracker
   ./price-tracker
   ```

2. **Analyze the data:**
   ```bash
   go run tools/analyze.go prices_2025-11-23.csv
   ```

3. **View results:**
   - Statistics printed to terminal
   - Open `price_analysis.html` in your browser

### Analysis Features

**Terminal Output:**
```
Loaded 15 records for 3 products

=== Price Statistics ===

Stowe Side Table:
  Checks: 5
  Min Price: $189.00
  Max Price: $358.00
  Avg Min: $195.40
  Latest: $199 - $358
  Last Checked: 2025-11-23 16:30:00
```

**Interactive HTML Charts:**
- ✅ **Price Trends Chart** - Line graph showing price changes over time
- ✅ **Price Comparison Chart** - Bar chart comparing latest prices
- ✅ **Interactive Controls** - Zoom, pan, hover tooltips
- ✅ **Min/Max Tracking** - Separate lines for price ranges

### Advanced Usage

**Analyze specific product:**
```bash
go run tools/analyze.go prices_2025-11-23.csv "Stowe Side Table"
```

**Combine multiple days:**
```bash
# Merge CSV files first
cat prices_*.csv | sort -u > all_prices.csv
go run tools/analyze.go all_prices.csv
```

## 📈 Chart Features

### Price Trends Chart
- **Smooth lines** showing price evolution
- **Dashed lines** for max prices (when range exists)
- **Mark points** highlighting min/max values
- **Zoom slider** to focus on time periods
- **Legend** to show/hide products

### Price Comparison Chart
- **Side-by-side bars** for min/max prices
- **Latest prices only** - current state
- **Easy comparison** across products

## 💡 Analysis Tips

### Track Price Drops
Watch the MinPrice column in CSV or use the trends chart to spot when prices decrease.

### Compare Product Ranges
Products with price ranges (MinPrice ≠ MaxPrice) likely have multiple variants/sizes.

### Identify Patterns
Run for several days/weeks to see:
- Weekly price cycles
- Seasonal changes
- Flash sales

### Export Data
The CSV format works with:
- Excel/Google Sheets - Direct import
- Tableau/PowerBI - Data visualization
- SQL databases - Price history analysis
- Custom Go programs - Build your own tools

## 🛠️ Customization

### Modify Charts
Edit `tools/analyze.go`:
- Change chart colors
- Add more chart types
- Customize tooltips
- Add price alerts

### Build Standalone Tool
```bash
cd tools
go build -o analyze analyze.go
./analyze ../prices_2025-11-23.csv
```

Now you have a portable analysis tool!

## 📊 Example Workflow

```bash
# 1. Start tracking (runs continuously)
./price-tracker

# 2. Add items while running
echo "Desk Lamp,https://example.com/lamp" >> items.txt

# 3. Let it run for a day or more

# 4. Analyze results
go run tools/analyze.go prices_2025-11-23.csv

# 5. Open price_analysis.html in browser
open price_analysis.html  # macOS
# or
xdg-open price_analysis.html  # Linux
```

## 🎯 Why This Format is Great

✅ **Numeric columns** - MinPrice/MaxPrice ready for math operations
✅ **Handles ranges** - Products with multiple sizes/colors
✅ **Status tracking** - Filter out errors easily
✅ **Time-series ready** - Perfect for trend analysis
✅ **Tool-agnostic** - Works with any CSV reader
✅ **Go-native** - Fast processing, no dependencies

Enjoy tracking and analyzing your prices! 🚀
