package fetcher

import (
	"strings"
	"testing"
	"time"
)

func TestParseEbayItem_HappyPath(t *testing.T) {
	html := `<html><body>
<h1 class="x-item-title__mainTitle"><span>AMD EPYC 7B13 Processor 64-core 128-thread 2.45GHz</span></h1>
<div class="x-price-primary"><span><span>US $129.99</span></span></div>
</body></html>`

	title, price := parseEbayItem(html)
	if title != "AMD EPYC 7B13 Processor 64-core 128-thread 2.45GHz" {
		t.Errorf("title = %q, want full title text", title)
	}
	if price != "US $129.99" {
		t.Errorf("price = %q, want US $129.99", price)
	}
}

func TestParseEbayItem_MultiSpanTitle(t *testing.T) {
	html := `<h1 class="x-item-title__mainTitle"><span class="ux-textspans ux-textspans--BOLD">AMD EPYC</span> <span class="ux-textspans ux-textspans--BOLD">7B13</span></h1>
<div class="x-price-primary"><span>US $450.00</span></div>`

	title, price := parseEbayItem(html)
	if title != "AMD EPYC 7B13" {
		t.Errorf("title = %q, want nested spans collapsed to whitespace", title)
	}
	if price != "US $450.00" {
		t.Errorf("price = %q, want US $450.00", price)
	}
}

func TestParseEbayItem_MissingTitle(t *testing.T) {
	html := `<html><body>
<div class="x-price-primary"><span>EUR 199.00</span></div>
</body></html>`

	title, price := parseEbayItem(html)
	if title != "" {
		t.Errorf("title = %q, want empty when h1 missing", title)
	}
	if price != "EUR 199.00" {
		t.Errorf("price = %q, want EUR 199.00", price)
	}
}

func TestParseEbayItem_MissingPrice(t *testing.T) {
	html := `<html><body>
<h1 class="x-item-title__mainTitle"><span>Intel Xeon Gold 6148</span></h1>
</body></html>`

	title, price := parseEbayItem(html)
	if title != "Intel Xeon Gold 6148" {
		t.Errorf("title = %q, want full title text", title)
	}
	if price != "" {
		t.Errorf("price = %q, want empty when .x-price-primary missing", price)
	}
}

func TestParseEbayItem_EmptyHTML(t *testing.T) {
	title, price := parseEbayItem("")
	if title != "" || price != "" {
		t.Errorf("empty HTML: title=%q price=%q, want both empty", title, price)
	}
}

func TestParseEbayItem_CollapsesWhitespace(t *testing.T) {
	html := `<h1 class="x-item-title__mainTitle">
<span> AMD   EPYC\n  7551 </span>
</h1>
<div class="x-price-primary">  <span>C $567.92</span>  </div>`

	title, price := parseEbayItem(html)
	if strings.Contains(title, "\n") {
		t.Errorf("title should not contain newlines, got %q", title)
	}
	if !strings.HasPrefix(title, "AMD EPYC") {
		t.Errorf("title = %q, want leading collapsed interior whitespace", title)
	}
	if price != "C $567.92" {
		t.Errorf("price = %q, want C $567.92 after trimming", price)
	}
}

func TestScrapeEbayItem_InvalidURL(t *testing.T) {
	_, err := ScrapeEbayItem("", 5*time.Second)
	if err == nil {
		t.Fatal("ScrapeEbayItem(\"\") expected error for empty URL")
	}
}

func TestScrapeEbayItem_BadScheme(t *testing.T) {
	_, err := ScrapeEbayItem("ftp://example.com", 5*time.Second)
	if err == nil {
		t.Fatal("ScrapeEbayItem expected error for ftp scheme")
	}
}

func TestScrapeEbayItem_ZeroTimeoutDoesNotPanic(t *testing.T) {
	// Zero timeout should default to 60s, not panic. We pass an invalid URL
	// so the validation fails before any chromedp allocation; the point is
	// to confirm the 0-timeout branch is reachable without panicking.
	_, err := ScrapeEbayItem("not-a-url", 0)
	if err == nil {
		t.Fatal("expected error for invalid URL with zero timeout")
	}
}