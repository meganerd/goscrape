package display

import (
	"bytes"
	"strings"
	"testing"

	"github.com/meganerd/goscrape/cpudb"
)

func TestPrintTable(t *testing.T) {
	t.Run("known models", func(t *testing.T) {
		cpus := []cpudb.CPU{
			{Model: "7551", Codename: "Naples", Cores: 32, Threads: 64, BaseClock: 2.0, BoostClock: 3.0, L3Cache: 64, MemoryType: "DDR4", TDP: 180, Socket: "SP3"},
			{Model: "7742", Codename: "Rome", Cores: 64, Threads: 128, BaseClock: 2.25, BoostClock: 3.4, L3Cache: 256, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
		}

		var buf bytes.Buffer
		PrintTable(&buf, cpus)
		output := buf.String()

		// Check header present
		if !strings.Contains(output, "MODEL") {
			t.Error("output should contain MODEL header")
		}
		if !strings.Contains(output, "CODENAME") {
			t.Error("output should contain CODENAME header")
		}

		// Check data present
		if !strings.Contains(output, "EPYC 7551") {
			t.Error("output should contain EPYC 7551")
		}
		if !strings.Contains(output, "Naples") {
			t.Error("output should contain Naples")
		}
		if !strings.Contains(output, "EPYC 7742") {
			t.Error("output should contain EPYC 7742")
		}
		if !strings.Contains(output, "Rome") {
			t.Error("output should contain Rome")
		}
	})

	t.Run("unknown model shows N/A", func(t *testing.T) {
		cpus := []cpudb.CPU{
			{Model: "9999"},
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

	t.Run("empty list", func(t *testing.T) {
		var buf bytes.Buffer
		PrintTable(&buf, nil)
		output := buf.String()

		// Should still have header
		if !strings.Contains(output, "MODEL") {
			t.Error("output should contain header even with empty list")
		}
	})

	t.Run("aligned columns", func(t *testing.T) {
		cpus := []cpudb.CPU{
			{Model: "7551", Codename: "Naples", Cores: 32, Threads: 64, BaseClock: 2.0, BoostClock: 3.0, L3Cache: 64, MemoryType: "DDR4", TDP: 180, Socket: "SP3"},
			{Model: "9684X", Codename: "Genoa", Cores: 96, Threads: 192, BaseClock: 2.55, BoostClock: 3.7, L3Cache: 1152, MemoryType: "DDR5", TDP: 400, Socket: "SP5"},
		}

		var buf bytes.Buffer
		PrintTable(&buf, cpus)
		output := buf.String()
		lines := strings.Split(strings.TrimSpace(output), "\n")

		if len(lines) < 4 {
			t.Fatalf("expected at least 4 lines (header + separator + 2 data), got %d", len(lines))
		}
	})
}
