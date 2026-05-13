package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/meganerd/goscrape/fetcher"
)

type Phone struct {
	Brand     string
	Model     string
	Storage   string
	Color     string
	ModelCode string
	Condition string
	Price     string
	InStock   bool
	URL       string
	title     string // used during HTML extraction, excluded from CSV
}

var (
	androidBrands = []string{
		"Samsung", "Google", "Pixel", "Motorola", "Moto",
		"OnePlus", "Nokia", "LG", "Sony", "Xiaomi", "Huawei",
		"HTC", "BlackBerry", "ASUS", "ZTE", "Alcatel", "Oppo",
		"Vivo", "Realme", "Nothing", "TCL",
	}

	brandPattern *regexp.Regexp

	// Matches "Samsung Galaxy XCover 6 Pro - 128GB - Black [SM-G736W | B]"
	// Also matches "Google Pixel 6a - 128GB - Charcoal [GX7AS | CFG | B]"
	// Group 1: brand, group 2: full model name, group 3: storage, group 4: color,
	// group 5: model code, group 6: bracket suffix (e.g. " | B" or " | CFG | B")
	productTitleRE = regexp.MustCompile(
		`(\w+)[\s-]+(.+?)\s*-\s*(\d+\s*GB|\d+\s*TB)\s*-\s*(.+?)\s*\[([A-Z0-9][A-Z0-9/-]+?)((?:\s*\|\s*[A-Za-z0-9-]+)+)?\]`,
	)

	bulkPhoneRE = regexp.MustCompile(`(?i)lot\s+of\s+\d+\s+(?:x\s+)?(\w+(?:\s+\w+)*)\s*phones`)


)

func init() {
	parts := make([]string, len(androidBrands))
	for i, b := range androidBrands {
		parts[i] = regexp.QuoteMeta(b)
	}
	brandPattern = regexp.MustCompile(`(?i)^(` + strings.Join(parts, "|") + `)\b`)
}

func searchURL(query string, page int) string {
	return fmt.Sprintf("https://retail.era.ca/search?q=%s&type=product&page=%d",
		strings.ReplaceAll(query, " ", "+"), page)
}

type rawVariant struct {
	title string
	price float64
	url   string
}

// Shopify embeds search product data in JS-escaped JSON within <script> tags.
// The data uses \" for quotes (one backslash + double-quote) inside JS strings.
//
// Raw HTML: ...search_submitted\",{\"searchResult\":{\"productVariants\":[{...
// Braces/brackets are unescaped; quotes within string values are \" escaped.
func extractVariants(html string) []rawVariant {
	idx := strings.Index(html, `search_submitted`)
	if idx < 0 {
		return nil
	}
	snippet := html[idx:]

	// Find productVariants\" in the HTML (backslash before quote from JS escaping)
	pvIdx := strings.Index(snippet, `productVariants\"`)
	if pvIdx < 0 {
		// Also try without trailing quote for safety
		pvIdx = strings.Index(snippet, `productVariants\\"`)
	}
	if pvIdx < 0 {
		pvIdx = strings.Index(snippet, `productVariants`)
		if pvIdx < 0 {
			return nil
		}
		// Skip past "productVariants" to find the array
		sub := snippet[pvIdx+len(`productVariants`):]
		bracketIdx := strings.Index(sub, `[`)
		if bracketIdx < 0 {
			return nil
		}
		snippet = sub[bracketIdx+1:]
	} else {
		snippet = snippet[pvIdx+len(`productVariants\"`):]
	}

	// Skip until we hit the opening bracket: `:[` or `\":[`
	for len(snippet) > 0 && snippet[0] != '[' {
		snippet = snippet[1:]
	}
	if len(snippet) == 0 {
		return nil
	}
	snippet = snippet[1:]
	snippet = strings.TrimLeft(snippet, " \t\n\r,")

	var variants []rawVariant
	for {
		snippet = strings.TrimLeft(snippet, " \t\n\r,")
		if len(snippet) == 0 || snippet[0] != '{' {
			break
		}
		end := findMatchingBraceSimple(snippet)
		if end < 0 {
			break
		}
		v := parseEscapedVariant(snippet[:end+1])
		if v.title != "" {
			variants = append(variants, v)
		}
		snippet = snippet[end+1:]
	}
	return variants
}

func findMatchingBraceSimple(s string) int {
	if len(s) == 0 || s[0] != '{' {
		return -1
	}
	depth := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '{' {
			depth++
		} else if s[i] == '}' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// Extract title, price, URL from a variant JSON object with \" escaping.
func parseEscapedVariant(raw string) rawVariant {
	var v rawVariant
	v.title = extractJSONValue(raw, `title`)
	urlRaw := extractJSONValue(raw, `url`)
	if urlRaw != "" {
		urlRaw = strings.ReplaceAll(urlRaw, `\/`, `/`)
		urlRaw = strings.ReplaceAll(urlRaw, `\u0026`, `&`)
		urlRaw = strings.Split(urlRaw, `?`)[0]
		v.url = urlRaw
	}
	priceStr := extractJSONNumber(raw, `amount`)
	if priceStr != "" {
		fmt.Sscanf(priceStr, "%f", &v.price)
	}
	return v
}

// Extract a string field value from \"field\":\"value\" JSON pattern.
// Matches `\"field\":\"<value>\"` in the escaped JSON.
func extractJSONValue(raw, field string) string {
	// In raw Go string: `\"` is the two bytes: backslash, double-quote
	// The pattern `\"field\":\"` means: \" field \" : \"
	pat := `\` + `"` + field + `\` + `"` + `:` + `\` + `"`
	idx := strings.Index(raw, pat)
	if idx < 0 {
		return ""
	}
	rest := raw[idx+len(pat):]

	var result strings.Builder
	i := 0
	for i < len(rest) {
		ch := rest[i]
		if ch == '\\' && i+1 < len(rest) {
			next := rest[i+1]
			// Skip escaped quote (end of value) or escaped backslash
			if next == '"' {
				return result.String()
			}
			if next == '\\' {
				i += 2
				continue
			}
			if next == '/' {
				result.WriteByte('/')
				i += 2
				continue
			}
			if next == 'u' {
				// Unicode escape, skip it
				i += 6 // skip \uXXXX
				continue
			}
		}
		if ch == '"' {
			return result.String()
		}
		result.WriteByte(ch)
		i++
	}
	return result.String()
}

// Extract a number field value from \"amount\":<number> pattern.
func extractJSONNumber(raw, field string) string {
	// Match: `\"amount\":` followed by a number
	pat := `\` + `"` + field + `\` + `"` + `:`
	idx := strings.Index(raw, pat)
	if idx < 0 {
		return ""
	}
	rest := raw[idx+len(pat):]
	rest = strings.TrimLeft(rest, " \t\n\r")
	end := strings.IndexAny(rest, ",}")
	if end < 0 {
		end = len(rest)
	}
	return strings.TrimSpace(rest[:end])
}

func extractPhonesFromHTML(html string, baseURL string) []Phone {
	variants := extractVariants(html)
	if len(variants) == 0 {
		return nil
	}

	var phones []Phone
	seen := make(map[string]bool)

	for _, v := range variants {
		title := unescapeJSONString(v.title)
		if title == "" {
			continue
		}

		brand := detectBrand(title)
		if brand == "" {
			continue
		}

		if bulkPhoneRE.MatchString(title) {
			continue
		}

		price := ""
		if v.price > 0 {
			price = fmt.Sprintf("$%.2f", v.price)
		}

		p := Phone{
			title:   title,
			Brand:   brand,
			Price:   price,
			InStock: true,
		}

		if m := productTitleRE.FindStringSubmatch(title); len(m) >= 6 {
			p.Model = strings.TrimSpace(m[2])
			p.Storage = m[3]
			p.Color = strings.TrimSpace(m[4])
			p.ModelCode = strings.TrimSpace(m[5])
			// Group 6 is the optional bracket suffix like " | B" or " | CFG | B"
			// Extract the last pipe-separated token as the condition
			if len(m) >= 7 && m[6] != "" {
				suffix := strings.TrimSpace(m[6])
				parts := strings.Split(suffix, "|")
				last := strings.TrimSpace(parts[len(parts)-1])
				if last != "" {
					p.Condition = last
				}
			}
		} else {
			p.Model = strings.TrimSpace(title)
			if mc := extractModelCode(title); mc != "" {
				p.ModelCode = mc
			}
		}

		if v.url != "" {
			if strings.HasPrefix(v.url, "/") {
				p.URL = baseURL + v.url
			} else {
				p.URL = v.url
			}
		}

		// Dedup by full URL path — each variant has a unique path.
		// ModelCode+Condition is insufficient (CFG variants share same code).
		dedupKey := p.URL
		if dedupKey != "" && seen[dedupKey] {
			continue
		}
		if dedupKey != "" {
			seen[dedupKey] = true
		}

		phones = append(phones, p)
	}

	return phones
}

// unescapeJSONString unescapes JSON escape sequences in a string.
func unescapeJSONString(s string) string {
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `\\`, `\`)
	s = strings.ReplaceAll(s, `\/`, `/`)
	return s
}

func detectBrand(title string) string {
	if title == "" {
		return ""
	}
	m := brandPattern.FindString(title)
	if m != "" {
		return titleCase(strings.ToLower(m))
	}
	return ""
}

// titleCase capitalizes the first rune of s (ASCII-safe for brand names).
func titleCase(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func extractModelCode(chunk string) string {
	re := regexp.MustCompile(`\[([A-Z0-9][A-Z0-9/-]+?)\]`)
	m := re.FindStringSubmatch(chunk)
	if len(m) >= 2 {
		return m[1]
	}
	return ""
}

func scrapePage(query string, page int) ([]Phone, error) {
	url := searchURL(query, page)
	fmt.Fprintf(os.Stderr, "  Fetching page %d: %s\n", page, url)

	html, err := fetcher.Fetch(url)
	if err != nil {
		return nil, fmt.Errorf("fetching page %d: %w", page, err)
	}

	baseURL := "https://retail.era.ca"
	phones := extractPhonesFromHTML(html, baseURL)
	fmt.Fprintf(os.Stderr, "  Found %d Android phone(s) on page %d\n", len(phones), page)
	return phones, nil
}

func dedupPhones(phones []Phone) []Phone {
	seen := make(map[string]bool)
	var result []Phone
	for _, p := range phones {
		key := p.URL
		if key != "" && !seen[key] {
			seen[key] = true
			result = append(result, p)
		} else if key == "" {
			// Fallback for entries without URL: use title
			if !seen[p.title] {
				seen[p.title] = true
				result = append(result, p)
			}
		}
	}
	return result
}

func writeCSV(phones []Phone, w io.Writer) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	headers := []string{"Brand", "Model", "Storage", "Color", "ModelCode",
		"Condition", "Price", "InStock", "URL"}
	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("writing header: %w", err)
	}

	for _, p := range phones {
		row := []string{
			p.Brand, p.Model, p.Storage, p.Color, p.ModelCode,
			p.Condition, p.Price,
			fmt.Sprintf("%v", p.InStock),
			p.URL,
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("writing row: %w", err)
		}
	}

	return nil
}

func main() {
	outputPath := flag.String("out", "", "Output CSV file path (default: /tmp/eraphones_<timestamp>.csv)")
	query := flag.String("query", "android", "Search query for phones")
	brandsFile := flag.String("brands", "", "File with brand names, one per line (default: all known Android brands)")
	maxPages := flag.Int("pages", 5, "Maximum pages to scrape per query")
	delay := flag.Int("delay", 1, "Delay in seconds between requests")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: erascrape [flags]\n")
		fmt.Fprintf(os.Stderr, "  Scrape retail.era.ca for Android phone listings and output to CSV.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  erascrape\n")
		fmt.Fprintf(os.Stderr, "  erascrape -query samsung -out ./samsung.csv\n")
		fmt.Fprintf(os.Stderr, "  erascrape -pages 10 -delay 2\n")
	}
	flag.Parse()

	outPath := *outputPath
	if outPath == "" {
		timestamp := time.Now().Format("20060102-150405")
		outPath = filepath.Join("/tmp", fmt.Sprintf("eraphones_%s.csv", timestamp))
	}

	queries := []string{*query}
	if *query == "android" {
		queries = []string{
			"android phone",
			"samsung galaxy",
			"google pixel",
			"motorola",
		}
	}

	if *brandsFile != "" {
		data, err := os.ReadFile(*brandsFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading brands file: %v\n", err)
			os.Exit(1)
		}
		lines := strings.Split(string(data), "\n")
		queries = nil
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" {
				queries = append(queries, line)
			}
		}
	}

	var allPhones []Phone

	for _, q := range queries {
		fmt.Fprintf(os.Stderr, "\n🔍 Searching for %q...\n", q)
		for page := 1; page <= *maxPages; page++ {
			phones, err := scrapePage(q, page)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  Error: %v\n", err)
				break
			}
			if len(phones) == 0 {
				fmt.Fprintf(os.Stderr, "  No more results.\n")
				break
			}
			allPhones = append(allPhones, phones...)

			if page < *maxPages {
				time.Sleep(time.Duration(*delay) * time.Second)
			}
		}
	}

	allPhones = dedupPhones(allPhones)

	sort.Slice(allPhones, func(i, j int) bool {
		if allPhones[i].Brand != allPhones[j].Brand {
			return allPhones[i].Brand < allPhones[j].Brand
		}
		return allPhones[i].Model < allPhones[j].Model
	})

	f, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	if err := writeCSV(allPhones, f); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing CSV: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "\n✅ Wrote %d Android phone(s) to %s\n", len(allPhones), outPath)
	fmt.Println(outPath)
}
