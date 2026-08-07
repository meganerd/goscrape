package main

import (
	"strings"
	"testing"

	"github.com/meganerd/goscrape/cpudb"
)

func TestIsEbayHost_Positive(t *testing.T) {
	cases := []string{
		"ebay.com",
		"www.ebay.com",
		"ebay.ca",
		"www.ebay.ca",
		"ebay.co.uk",
		"www.ebay.co.uk",
		"ebay.de",
		"ebay.fr",
		"ebay.it",
		"ebay.es",
		"ebay.com.au",
	}
	for _, h := range cases {
		if !isEbayHost(h) {
			t.Errorf("isEbayHost(%q) = false, want true", h)
		}
	}
}

func TestIsEbayHost_Negative(t *testing.T) {
	cases := []string{
		"",
		"aliexpress.com",
		"amazon.com",
		"ebay.co",      // typo of ebay.com
		"ebay.com.evil", // look-alike not in allow-list
		"localhost",
		"example.com",
	}
	for _, h := range cases {
		if isEbayHost(h) {
			t.Errorf("isEbayHost(%q) = true, want false", h)
		}
	}
}

func TestIsEbayHost_CaseInsensitive(t *testing.T) {
	if !isEbayHost("Ebay.COM") {
		t.Error("isEbayHost should match case-insensitively")
	}
	if !isEbayHost("WWW.Ebay.Ca") {
		t.Error("isEbayHost should normalise www. prefix case-insensitively")
	}
}

func TestProcessEbayItem_EPYCHappyPath(t *testing.T) {
	html := `<h1 class="x-item-title__mainTitle"><span>AMD EPYC 7B12 64-core</span></h1>
<div class="ux-layout-section--features">
<dl><dt><span>Processor</span></dt><dd><span>AMD EPYC 7B12</span></dd></dl>
<dl><dt><span>Model</span></dt><dd><span>EPYC 7713</span></dd></dl>
</div>`
	cpus := processEbayItem(html, "US $129.99")

	if len(cpus) != 2 {
		t.Fatalf("expected 2 CPUs (7B12 + 7713), got %d (%+v)", len(cpus), cpus)
	}

	found7B12 := false
	found7713 := false
	for _, cpu := range cpus {
		if cpu.Price != "US $129.99" {
			t.Errorf("cpu %q: Price = %q, want US $129.99", cpu.Model, cpu.Price)
		}
		if cpu.Model == "7B12" {
			found7B12 = true
			if cpu.Brand != "AMD" {
				t.Errorf("7B12 Brand = %q, want AMD", cpu.Brand)
			}
			if cpu.Cores != 64 {
				t.Errorf("7B12 Cores = %d, want 64", cpu.Cores)
			}
			if cpu.Codename != "Rome" {
				t.Errorf("7B12 Codename = %q, want Rome", cpu.Codename)
			}
		}
		if cpu.Model == "7713" {
			found7713 = true
			if cpu.Cores != 64 {
				t.Errorf("7713 Cores = %d, want 64", cpu.Cores)
			}
			if cpu.Codename != "Milan" {
				t.Errorf("7713 Codename = %q, want Milan", cpu.Codename)
			}
		}
	}
	if !found7B12 {
		t.Error("processEbayItem should pick up EPYC 7B12 (OEM Rome model in cpudb)")
	}
	if !found7713 {
		t.Error("processEbayItem should pick up EPYC 7713")
	}
}

func TestProcessEbayItem_XeonHappyPath(t *testing.T) {
	html := `<h1><span>Intel Xeon Gold 6148 2.4GHz</span></h1>
<div><span>Xeon Platinum 8280 option available</span></div>`
	cpus := processEbayItem(html, "EUR 199.00")

	if len(cpus) != 2 {
		t.Fatalf("expected 2 Xeon CPUs, got %d (%+v)", len(cpus), cpus)
	}

	models := map[string]bool{}
	for _, cpu := range cpus {
		if cpu.Price != "EUR 199.00" {
			t.Errorf("cpu %q: Price = %q, want EUR 199.00", cpu.Model, cpu.Price)
		}
		if cpu.Brand != "Intel" {
			t.Errorf("Xeon %q: Brand = %q, want Intel", cpu.Model, cpu.Brand)
		}
		models[cpu.Model] = true
	}
	if !models["Gold 6148"] {
		t.Error("missing Xeon Gold 6148")
	}
	if !models["Platinum 8280"] {
		t.Error("missing Xeon Platinum 8280")
	}
}

func TestProcessEbayItem_MixedFamilies(t *testing.T) {
	html := `<span>AMD EPYC 7742 and Intel Xeon Silver 4314</span>`
	cpus := processEbayItem(html, "C $567.92")

	if len(cpus) != 2 {
		t.Fatalf("expected 2 CPUs (1 EPYC + 1 Xeon), got %d", len(cpus))
	}

	brands := []string{}
	for _, cpu := range cpus {
		if cpu.Price != "C $567.92" {
			t.Errorf("Price = %q, want C $567.92", cpu.Price)
		}
		brands = append(brands, cpu.Brand)
	}
	haveAMD := strings.Contains(strings.Join(brands, ","), "AMD")
	haveIntel := strings.Contains(strings.Join(brands, ","), "Intel")
	if !haveAMD || !haveIntel {
		t.Errorf("expected both AMD and Intel, got brands=%v", brands)
	}
}

func TestProcessEbayItem_NoCPUs(t *testing.T) {
	html := `<h1>Used paperback novel "Do Androids Dream of Electric Sheep?"</h1>
<div class="x-price-primary"><span>$5.00</span></div>`
	cpus := processEbayItem(html, "$5.00")

	if len(cpus) != 0 {
		t.Errorf("expected 0 CPUs from a book listing, got %d (%+v)", len(cpus), cpus)
	}
}

func TestProcessEbayItem_UnknownModelStillProducesRow(t *testing.T) {
	html := `<span>AMD EPYC 9999 prototype</span>`
	cpus := processEbayItem(html, "US $1.00")

	if len(cpus) != 1 {
		t.Fatalf("expected 1 CPU row even for unknown model, got %d", len(cpus))
	}
	cpu := cpus[0]
	if cpu.Model != "9999" {
		t.Errorf("Model = %q, want 9999", cpu.Model)
	}
	if cpu.Brand != "AMD" {
		t.Errorf("Brand = %q, want AMD fallback brand", cpu.Brand)
	}
	if cpu.Codename != "" {
		t.Errorf("Codename = %q, want empty for unknown model", cpu.Codename)
	}
	if cpu.Price != "US $1.00" {
		t.Errorf("Price = %q, want US $1.00", cpu.Price)
	}
}

func TestProcessEbayItem_EmptyPriceStillAttached(t *testing.T) {
	html := `<span>AMD EPYC 7713</span>`
	cpus := processEbayItem(html, "")

	if len(cpus) != 1 {
		t.Fatalf("expected 1 CPU, got %d", len(cpus))
	}
	if cpus[0].Price != "" {
		t.Errorf("Price = %q, want empty string preserved", cpus[0].Price)
	}
}

func TestProcessEbayItem_EmptyHTML(t *testing.T) {
	cpus := processEbayItem("", "US $0.00")
	if len(cpus) != 0 {
		t.Errorf("empty HTML: expected 0 CPUs, got %d (%+v)", len(cpus), cpus)
	}
}

func TestProcessEbayItem_DoesNotMutateCPUDB(t *testing.T) {
	html := `<span>AMD EPYC 7713</span>`
	_ = processEbayItem(html, "US $99.99")

	cpu, found := cpudb.Lookup("7713")
	if !found {
		t.Fatal("7713 should still be in the CPU DB after processEbayItem ran")
	}
	if cpu.Price != "" {
		t.Errorf("CPU DB was mutated: 7713 Price = %q, want empty", cpu.Price)
	}
}