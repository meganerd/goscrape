package fetcher

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

// Variant holds a scraped product variant's label text and price.
type Variant struct {
	Label string // raw text from the variant button
	Price string // price string as displayed, e.g. "C$567.92"
}

// browserOpts returns the common chromedp allocator options with an optional
// extra set appended.
func browserOpts(extra ...chromedp.ExecAllocatorOption) []chromedp.ExecAllocatorOption {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.UserAgent(userAgent),
	)
	return append(opts, extra...)
}

// newBrowserContext creates a chromedp browser context with the given timeout.
// Returns the context and a cancel function that tears down everything.
func newBrowserContext(timeout time.Duration, opts ...chromedp.ExecAllocatorOption) (context.Context, context.CancelFunc) {
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, ctxCancel := chromedp.NewContext(allocCtx)
	ctx, timeCancel := context.WithTimeout(ctx, timeout)

	cancel := func() {
		timeCancel()
		ctxCancel()
		allocCancel()
	}
	return ctx, cancel
}

// FetchWithBrowser renders the page using a headless Chrome browser and returns
// the fully rendered HTML including JavaScript-generated content.
func FetchWithBrowser(rawURL string, timeout time.Duration) (string, error) {
	if err := ValidateURL(rawURL); err != nil {
		return "", err
	}

	if timeout == 0 {
		timeout = 60 * time.Second
	}

	ctx, cancel := newBrowserContext(timeout, browserOpts()...)
	defer cancel()

	var html string
	err := chromedp.Run(ctx,
		chromedp.Navigate(rawURL),
		chromedp.WaitReady("body"),
		chromedp.Sleep(3*time.Second),
		chromedp.OuterHTML("html", &html),
	)
	if err != nil {
		return "", fmt.Errorf("browser fetch failed: %w", err)
	}

	return html, nil
}

// ScrapeVariants navigates to a product page, clicks through each SKU variant
// button, and extracts the variant label and current price.
func ScrapeVariants(rawURL string, timeout time.Duration) ([]Variant, error) {
	if err := ValidateURL(rawURL); err != nil {
		return nil, err
	}

	if timeout == 0 {
		timeout = 120 * time.Second
	}

	ctx, cancel := newBrowserContext(timeout,
		browserOpts(chromedp.WindowSize(1440, 900))...)
	defer cancel()

	// Navigate and wait for page to render
	err := chromedp.Run(ctx,
		chromedp.Navigate(rawURL),
		chromedp.WaitReady("body"),
		chromedp.Sleep(3*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("variant scrape failed: %w", err)
	}

	// Count SKU variant buttons
	var count int
	err = chromedp.Run(ctx,
		chromedp.Evaluate(`document.querySelectorAll('div[class*="sku-item--text"]').length`, &count),
	)
	if err != nil || count == 0 {
		return nil, nil
	}

	variants := make([]Variant, 0, count)

	for i := 0; i < count; i++ {
		// Click the variant button via JavaScript (robust against DOM re-renders)
		err = chromedp.Run(ctx,
			chromedp.Evaluate(fmt.Sprintf(
				`document.querySelectorAll('div[class*="sku-item--text"]')[%d].click()`, i), nil),
			chromedp.Sleep(1500*time.Millisecond),
		)
		if err != nil {
			continue
		}

		// Extract the variant label text
		var label string
		err = chromedp.Run(ctx,
			chromedp.Evaluate(fmt.Sprintf(
				`(document.querySelectorAll('div[class*="sku-item--text"]')[%d] || {}).textContent || ""`, i), &label),
		)
		if err != nil {
			continue
		}
		label = strings.TrimSpace(label)

		// Extract the current price
		var price string
		err = chromedp.Run(ctx,
			chromedp.Evaluate(
				`(document.querySelector('span[class*="price-default--current"]') || {}).textContent || ""`, &price),
		)
		if err != nil {
			price = ""
		}
		price = strings.TrimSpace(price)

		if label != "" {
			variants = append(variants, Variant{Label: label, Price: price})
		}
	}

	return variants, nil
}
