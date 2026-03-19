package main

import (
	"fmt"
	"os"

	"github.com/meganerd/goscrape/cpudb"
	"github.com/meganerd/goscrape/display"
	"github.com/meganerd/goscrape/fetcher"
	"github.com/meganerd/goscrape/parser"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: goscrape <url>\n")
		fmt.Fprintf(os.Stderr, "  Scrape a product listing URL and display CPU specifications.\n")
		os.Exit(1)
	}

	url := os.Args[1]

	if err := fetcher.ValidateURL(url); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Fetching %s ...\n", url)
	html, err := fetcher.Fetch(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching URL: %v\n", err)
		os.Exit(1)
	}

	models := parser.ExtractEPYCModels(html)
	if len(models) == 0 {
		fmt.Println("No AMD EPYC CPU models detected on this page.")
		os.Exit(0)
	}

	fmt.Printf("\nFound %d AMD EPYC model(s):\n\n", len(models))

	var cpus []cpudb.CPU
	for _, model := range models {
		cpu, found := cpudb.Lookup(model)
		if !found {
			fmt.Fprintf(os.Stderr, "  Warning: no specs found for EPYC %s\n", model)
		}
		cpus = append(cpus, cpu)
	}

	fmt.Println()
	display.PrintTable(os.Stdout, cpus)
}
