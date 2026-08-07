package main

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/meganerd/goscrape/cpudb"
	"github.com/meganerd/goscrape/display"
	"github.com/meganerd/goscrape/fetcher"
	"github.com/meganerd/goscrape/parser"
)

// variantModelPattern extracts EPYC model numbers from variant button text
// which typically lacks the "EPYC" prefix (e.g., "7643P CPU" or just "7643").
// Three alternatives: 4-digit (7643, 9654, +suffix), F3-style (75F3, 73F3), alphanumeric (7H12, 7B12).
var variantModelPattern = regexp.MustCompile(`\b((?:7|9)\d{3}[A-Z0-9]*|7\d[A-Z]\d+|7[A-Z]\d{2,3})\b`)

func main() {
	useBrowser := flag.Bool("browser", false, "Use headless Chrome browser for JS-rendered pages")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: goscrape [flags] <url>\n")
		fmt.Fprintf(os.Stderr, "  Scrape a product listing URL and display CPU specifications.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	rawURL := flag.Arg(0)

	if err := fetcher.ValidateURL(rawURL); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing URL: %v\n", err)
		os.Exit(1)
	}
	if isEbayHost(parsed.Host) {
		if err := handleEbayItem(rawURL); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Try variant scraping first (auto-browser mode for product pages)
	fmt.Printf("Fetching %s (auto-browser: scraping variants) ...\n", rawURL)
	variants, err := fetcher.ScrapeVariants(rawURL, 120*time.Second)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scraping variants: %v\n", err)
		os.Exit(1)
	}

	if len(variants) > 0 {
		handleVariants(variants)
		return
	}

	// Fallback to HTML scraping
	fmt.Println("No variants found, falling back to HTML scraping...")
	var html string

	if *useBrowser {
		fmt.Printf("Fetching %s (browser mode) ...\n", rawURL)
		html, err = fetcher.FetchWithBrowser(rawURL, 60*time.Second)
	} else {
		fmt.Printf("Fetching %s ...\n", rawURL)
		html, err = fetcher.Fetch(rawURL)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching URL: %v\n", err)
		os.Exit(1)
	}

	handleHTML(html)
}

func handleVariants(variants []fetcher.Variant) {
	fmt.Printf("Scraped %d variant(s)\n", len(variants))

	// Build price map: model → price
	priceMap := make(map[string]string)
	for _, v := range variants {
		model := extractModelFromVariant(v.Label)
		if model == "" {
			continue
		}
		fmt.Printf("  %s CPU → %s\n", model, v.Price)
		priceMap[model] = v.Price
	}

	// Look up specs for each model
	var cpus []cpudb.CPU
	seen := make(map[string]bool)
	for _, v := range variants {
		model := extractModelFromVariant(v.Label)
		if model == "" || seen[model] {
			continue
		}
		seen[model] = true

		cpu, found := cpudb.Lookup(model)
		if !found {
			fmt.Fprintf(os.Stderr, "  Warning: no specs found for EPYC %s\n", model)
		}
		cpu.Price = priceMap[model]
		cpus = append(cpus, cpu)
	}

	if len(cpus) == 0 {
		fmt.Println("No CPU models detected in variants.")
		return
	}

	fmt.Printf("\nFound %d CPU model(s)\n\n", len(cpus))
	display.PrintTable(os.Stdout, cpus)
}

func handleHTML(html string) {
	epycModels := parser.ExtractEPYCModels(html)
	xeonModels := parser.ExtractXeonModels(html)

	totalFound := len(epycModels) + len(xeonModels)
	if totalFound == 0 {
		fmt.Println("No CPU models detected on this page.")
		os.Exit(0)
	}

	fmt.Printf("\nFound %d CPU model(s):", totalFound)
	if len(epycModels) > 0 {
		fmt.Printf(" %d AMD EPYC", len(epycModels))
	}
	if len(xeonModels) > 0 {
		fmt.Printf(" %d Intel Xeon", len(xeonModels))
	}
	fmt.Println()

	var cpus []cpudb.CPU

	for _, model := range epycModels {
		cpu, found := cpudb.Lookup(model)
		if !found {
			fmt.Fprintf(os.Stderr, "  Warning: no specs found for EPYC %s\n", model)
		}
		cpus = append(cpus, cpu)
	}

	for _, model := range xeonModels {
		cpu, found := cpudb.LookupXeon(model)
		if !found {
			fmt.Fprintf(os.Stderr, "  Warning: no specs found for Xeon %s\n", model)
		}
		cpus = append(cpus, cpu)
	}

	fmt.Println()
	display.PrintTable(os.Stdout, cpus)
}

func extractModelFromVariant(label string) string {
	label = strings.ToUpper(label)
	m := variantModelPattern.FindString(label)
	return m
}

// isEbayHost returns true if host is any eBay regional domain where item
// listings follow the same DOM layout (ebay.com, ebay.ca, ebay.co.uk, and
// the major European/AU/IT/ES eBay sites). Leading "www." is tolerated.
func isEbayHost(host string) bool {
	h := strings.TrimPrefix(strings.ToLower(host), "www.")
	switch h {
	case "ebay.com", "ebay.ca", "ebay.co.uk", "ebay.de",
		"ebay.fr", "ebay.it", "ebay.es", "ebay.com.au":
		return true
	}
	return false
}

// handleEbayItem scrapes a single eBay listing URL and prints a CPU specs
// table with the eBay price (verbatim) in the PRICE column. Returns an
// error if the fetch fails; prints informational message and returns nil
// if no CPU models are found on the listing.
func handleEbayItem(rawURL string) error {
	fmt.Printf("Fetching %s (eBay item) ...\n", rawURL)

	item, err := fetcher.ScrapeEbayItem(rawURL, 60*time.Second)
	if err != nil {
		return err
	}

	cpus := processEbayItem(item.HTML, item.Price)
	if len(cpus) == 0 {
		fmt.Println("No CPU models detected on this eBay listing.")
		return nil
	}

	fmt.Printf("\nFound %d CPU model(s) on eBay: %s\n\n", len(cpus), item.Title)
	display.PrintTable(os.Stdout, cpus)
	return nil
}

// processEbayItem is a pure function that scans rendered eBay listing HTML
// for EPYC and Xeon model identifiers and enriches each with the eBay
// price string. Unrecognised models still appear with N/A specs and a price.
// Split from handleEbayItem for unit testing without chromedp.
func processEbayItem(html, price string) []cpudb.CPU {
	epycModels := parser.ExtractEPYCModels(html)
	xeonModels := parser.ExtractXeonModels(html)

	var cpus []cpudb.CPU
	for _, model := range epycModels {
		cpu, _ := cpudb.Lookup(model)
		cpu.Price = price
		cpus = append(cpus, cpu)
	}
	for _, model := range xeonModels {
		cpu, _ := cpudb.LookupXeon(model)
		cpu.Price = price
		cpus = append(cpus, cpu)
	}
	return cpus
}
