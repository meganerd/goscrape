package display

import (
	"bytes"
	"strings"
	"testing"

	"github.com/meganerd/goscrape/cpudb"
)

func TestPrintTable(t *testing.T) {
	t.Run("known AMD models", func(t *testing.T) {
		cpus := []cpudb.CPU{
			{Brand: "AMD", Model: "7551", Codename: "Naples", Cores: 32, Threads: 64, BaseClock: 2.0, BoostClock: 3.0, L3Cache: 64, MemoryType: "DDR4", TDP: 180, Socket: "SP3"},
			{Brand: "AMD", Model: "7742", Codename: "Rome", Cores: 64, Threads: 128, BaseClock: 2.25, BoostClock: 3.4, L3Cache: 256, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
		}

		var buf bytes.Buffer
		PrintTable(&buf, cpus)
		output := buf.String()

		if !strings.Contains(output, "BRAND") {
			t.Error("output should contain BRAND header")
		}
		if !strings.Contains(output, "EPYC 7551") {
			t.Error("output should contain EPYC 7551")
		}
		if !strings.Contains(output, "AMD") {
			t.Error("output should contain AMD brand")
		}
	})

	t.Run("known Intel models", func(t *testing.T) {
		cpus := []cpudb.CPU{
			{Brand: "Intel", Model: "Gold 6148", Codename: "Skylake-SP", Cores: 20, Threads: 40, BaseClock: 2.40, BoostClock: 3.70, L3Cache: 28, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
		}

		var buf bytes.Buffer
		PrintTable(&buf, cpus)
		output := buf.String()

		if !strings.Contains(output, "Xeon Gold 6148") {
			t.Error("output should contain Xeon Gold 6148")
		}
		if !strings.Contains(output, "Intel") {
			t.Error("output should contain Intel brand")
		}
		if !strings.Contains(output, "Skylake-SP") {
			t.Error("output should contain Skylake-SP codename")
		}
	})

	t.Run("mixed AMD and Intel", func(t *testing.T) {
		cpus := []cpudb.CPU{
			{Brand: "AMD", Model: "7742", Codename: "Rome", Cores: 64, Threads: 128, BaseClock: 2.25, BoostClock: 3.4, L3Cache: 256, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
			{Brand: "Intel", Model: "Platinum 8380", Codename: "Ice Lake-SP", Cores: 40, Threads: 80, BaseClock: 2.30, BoostClock: 3.40, L3Cache: 60, MemoryType: "DDR4", TDP: 270, Socket: "LGA 4189"},
		}

		var buf bytes.Buffer
		PrintTable(&buf, cpus)
		output := buf.String()

		if !strings.Contains(output, "AMD") {
			t.Error("output should contain AMD")
		}
		if !strings.Contains(output, "Intel") {
			t.Error("output should contain Intel")
		}
		if !strings.Contains(output, "EPYC 7742") {
			t.Error("output should contain EPYC 7742")
		}
		if !strings.Contains(output, "Xeon Platinum 8380") {
			t.Error("output should contain Xeon Platinum 8380")
		}
	})

	t.Run("unknown model shows N/A", func(t *testing.T) {
		cpus := []cpudb.CPU{
			{Brand: "AMD", Model: "9999"},
		}

		var buf bytes.Buffer
		PrintTable(&buf, cpus)
		output := buf.String()

		if !strings.Contains(output, "EPYC 9999") {
			t.Error("output should contain EPYC 9999")
		}
		if !strings.Contains(output, "N/A") {
			t.Error("output should contain N/A for unknown model")
		}
	})

	t.Run("bronze no turbo shows N/A for boost", func(t *testing.T) {
		cpus := []cpudb.CPU{
			{Brand: "Intel", Model: "Bronze 3104", Codename: "Skylake-SP", Cores: 6, Threads: 6, BaseClock: 1.70, BoostClock: 0, L3Cache: 8, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
		}

		var buf bytes.Buffer
		PrintTable(&buf, cpus)
		output := buf.String()

		if !strings.Contains(output, "N/A") {
			t.Error("output should show N/A for Bronze boost clock")
		}
	})

	t.Run("empty list", func(t *testing.T) {
		var buf bytes.Buffer
		PrintTable(&buf, nil)
		output := buf.String()

		if !strings.Contains(output, "BRAND") {
			t.Error("output should contain header even with empty list")
		}
	})
}
