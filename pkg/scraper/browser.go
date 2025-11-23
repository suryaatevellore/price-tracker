package scraper

import (
	"fmt"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

var (
	// UseBrowser controls whether to use headless browser mode
	UseBrowser = false

	// BrowserTimeout controls how long to wait for page load
	BrowserTimeout = 30 * time.Second
)

// FetchPriceWithBrowser uses headless Chrome for JavaScript-heavy sites
func FetchPriceWithBrowser(url string) (string, error) {
	// Launch headless browser
	path, _ := launcher.LookPath()
	u := launcher.New().Bin(path).Headless(true).MustLaunch()

	browser := rod.New().ControlURL(u).MustConnect()
	defer browser.MustClose()

	// Navigate to page and wait for it to load
	page := browser.Timeout(BrowserTimeout).MustPage(url)

	// Wait for network to be idle (all resources loaded)
	page.MustWaitLoad()

	// Additional wait for JavaScript to execute and variants to update
	// Many sites update prices via JavaScript after initial render
	time.Sleep(2 * time.Second)
	page.MustWaitIdle()

	// Give extra time for any variant-based price updates
	time.Sleep(1 * time.Second)

	// Get the fully rendered HTML
	html, err := page.HTML()
	if err != nil {
		return "", fmt.Errorf("failed to get HTML: %w", err)
	}

	// Use existing extraction logic on rendered HTML
	price := ExtractPrice(html)
	if price == "" {
		return "", fmt.Errorf("no price found on page")
	}

	return price, nil
}

// FetchPriceWithRetry tries HTTP first, then falls back to browser if needed
func FetchPriceWithRetry(url string) (string, error) {
	// First attempt: Fast HTTP request
	price, err := FetchPrice(url)
	if err == nil && price != "" {
		return price, nil
	}

	// Second attempt: Headless browser for JavaScript-heavy sites
	return FetchPriceWithBrowser(url)
}

// AutoDetectAndFetch intelligently chooses the best method
func AutoDetectAndFetch(url string) (string, error) {
	// Force browser mode if configured
	if UseBrowser {
		return FetchPriceWithBrowser(url)
	}

	// Try HTTP first (fast), fallback to browser
	return FetchPriceWithRetry(url)
}
