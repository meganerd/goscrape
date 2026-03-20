package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/meganerd/goscrape/cpudb"
	"github.com/meganerd/goscrape/display"
	"github.com/meganerd/goscrape/fetcher"
	"github.com/meganerd/goscrape/parser"
)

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

	url := flag.Arg(0)

	if err := fetcher.ValidateURL(url); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var html string
	var err error

	if *useBrowser {
		fmt.Printf("Fetching %s (browser mode) ...\n", url)
		html, err = fetcher.FetchWithBrowser(url, 60*time.Second)
	} else {
		fmt.Printf("Fetching %s ...\n", url)
		html, err = fetcher.Fetch(url)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching URL: %v\n", err)
		os.Exit(1)
	}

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
