package fetcher

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

// EbayItem holds the parsed title, price (verbatim, e.g. "US $129.99"), and
// rendered HTML of a single eBay listing page. The HTML is captured so
// callers can reuse the existing parser.ExtractEPYCModels / ExtractXeonModels
// functions without a second network round-trip.
type EbayItem struct {
	Title string
	Price string
	HTML  string
}

// ((?s) flag lets the regex span newlines; non-greedy capture handles
// nested <span> elements eBay wraps the title and price in).
var (
	ebayTitleRe  = regexp.MustCompile(`(?s)<h1[^>]*x-item-title__mainTitle[^>]*>(.*?)</h1>`)
	ebayPriceRe  = regexp.MustCompile(`(?s)<div[^>]*x-price-primary[^>]*>(.*?)</div>`)
	ebayTagRe    = regexp.MustCompile(`<[^>]+>`)
	ebaySpacesRe = regexp.MustCompile(`\s+`)
)

// ScrapeEbayItem fetches an eBay listing page with headless Chrome (plain
// HTTP returns 403) and returns the title, price, and rendered HTML.
func ScrapeEbayItem(rawURL string, timeout time.Duration) (*EbayItem, error) {
	if err := ValidateURL(rawURL); err != nil {
		return nil, err
	}

	if timeout == 0 {
		timeout = 60 * time.Second
	}

	ctx, cancel := newBrowserContext(timeout,
		browserOpts(chromedp.WindowSize(1440, 900))...)
	defer cancel()

	var html string
	err := chromedp.Run(ctx,
		chromedp.Navigate(rawURL),
		chromedp.WaitReady("body"),
		chromedp.Sleep(3*time.Second),
		chromedp.OuterHTML("html", &html),
	)
	if err != nil {
		return nil, fmt.Errorf("ebay fetch failed: %w", err)
	}

	title, price := parseEbayItem(html)
	return &EbayItem{Title: title, Price: price, HTML: html}, nil
}

// parseEbayItem extracts the title and price from rendered eBay item HTML.
// Pure function for unit testing without chromedp. Returns empty strings for
// missing fields; never panics.
func parseEbayItem(html string) (title, price string) {
	if m := ebayTitleRe.FindStringSubmatch(html); len(m) > 1 {
		title = strings.TrimSpace(ebayTagRe.ReplaceAllString(m[1], ""))
		title = ebaySpacesRe.ReplaceAllString(title, " ")
	}
	if m := ebayPriceRe.FindStringSubmatch(html); len(m) > 1 {
		price = strings.TrimSpace(ebayTagRe.ReplaceAllString(m[1], ""))
		price = ebaySpacesRe.ReplaceAllString(price, " ")
	}
	return title, price
}