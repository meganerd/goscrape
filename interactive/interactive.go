package interactive

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Options struct {
	URL          string
	OutputFormat string
	BrowserMode  bool
}

func Prompt() (*Options, error) {
	reader := bufio.NewReader(os.Stdin)
	opts := &Options{
		OutputFormat: "table",
		BrowserMode:  false,
	}

	fmt.Println("╔══════════════════════════════════════════════════════════╗")
	fmt.Println("║              goscrape Interactive Mode                  ║")
	fmt.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()

	// URL
	fmt.Print("Enter URL (or press Enter to use default): ")
	url, _ := reader.ReadString('\n')
	opts.URL = strings.TrimSpace(url)

	if opts.URL == "" {
		fmt.Println("  (Using empty URL - will prompt for URL each time)")
	}
	fmt.Println()

	// Output format
	fmt.Println("Select output format:")
	fmt.Println("  1) Table (default)")
	fmt.Println("  2) JSON")
	fmt.Println("  3) CSV")
	fmt.Print("Choice [1-3]: ")
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)
	switch choice {
	case "2":
		opts.OutputFormat = "json"
	case "3":
		opts.OutputFormat = "csv"
	default:
		opts.OutputFormat = "table"
	}
	fmt.Println()

	// Browser mode
	fmt.Print("Use browser mode for JavaScript-rendered pages? (y/N): ")
	browserChoice, _ := reader.ReadString('\n')
	browserChoice = strings.TrimSpace(strings.ToLower(browserChoice))
	opts.BrowserMode = browserChoice == "y" || browserChoice == "yes"
	fmt.Println()

	return opts, nil
}

func PromptURL() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter URL to scrape: ")
	url, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(url), nil
}

func Confirm(prompt string) bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s [y/N]: ", prompt)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))
	return answer == "y" || answer == "yes"
}

func SelectOption(prompt string, options []string) int {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s\n", prompt)
	for i, opt := range options {
		fmt.Printf("  %d) %s\n", i+1, opt)
	}
	fmt.Print("Choice: ")
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)
	var idx int
	fmt.Sscanf(choice, "%d", &idx)
	if idx < 1 || idx > len(options) {
		return 0
	}
	return idx - 1
}
