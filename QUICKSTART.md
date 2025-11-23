# Quick Start Guide

## Setup (One-time)

1. Add your URLs to `items.txt`:
   ```
   # Add your product URLs here
   Gaming Mouse,https://www.amazon.com/gaming-mouse/dp/B08EXAMPLE
   Laptop,https://www.bestbuy.com/laptop-example
   ```

2. Make sure the executable has run permissions:
   ```bash
   chmod +x price-tracker
   ```

## Running the Tracker

### Option 1: Run in Foreground
```bash
./price-tracker
```
Press `Ctrl+C` to stop.

### Option 2: Run in Background
```bash
nohup ./price-tracker > tracker.log 2>&1 &
```

To stop:
```bash
ps aux | grep price-tracker
kill <PID>
```

### Option 3: Run as a Service (macOS)
Create a LaunchAgent for automatic startup:

1. Create file `~/Library/LaunchAgents/com.pricetracker.plist`:
```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.pricetracker</string>
    <key>ProgramArguments</key>
    <array>
        <string>/Users/sahuja4/go/src/price-tracker/price-tracker</string>
    </array>
    <key>WorkingDirectory</key>
    <string>/Users/sahuja4/go/src/price-tracker</string>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>/Users/sahuja4/go/src/price-tracker/output.log</string>
    <key>StandardErrorPath</key>
    <string>/Users/sahuja4/go/src/price-tracker/error.log</string>
</dict>
</plist>
```

2. Load and start:
```bash
launchctl load ~/Library/LaunchAgents/com.pricetracker.plist
```

3. To stop:
```bash
launchctl unload ~/Library/LaunchAgents/com.pricetracker.plist
```

## Checking Results

Results are saved in CSV files named `prices_YYYY-MM-DD.csv`:
```bash
cat prices_2025-11-23.csv
```

Or open in Excel/Numbers/Google Sheets for better viewing.

## Testing

Before running for real, test with a simple URL that definitely has a price:
```
Test Product,https://example.com/product-with-price
```

Check the output CSV to see if the price was extracted correctly.

## Notes

- First price check runs immediately
- Subsequent checks every 3 hours
- Results append to the same CSV file throughout the day
- New CSV file created each day
- Errors are logged in the CSV
- **You can edit `items.txt` while the tracker is running - it will auto-reload!**
