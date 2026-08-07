package display

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/meganerd/goscrape/cpudb"
)

// hasPrices returns true if any CPU in the slice has a non-empty Price.
func hasPrices(cpus []cpudb.CPU) bool {
	for _, cpu := range cpus {
		if cpu.Price != "" {
			return true
		}
	}
	return false
}

// PrintTable writes a formatted table of CPU specs to the given writer.
func PrintTable(w io.Writer, cpus []cpudb.CPU) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	showPrice := hasPrices(cpus)

	// Header
	header := "BRAND\tMODEL\tCODENAME\tCORES\tTHREADS\tBASE GHz\tBOOST GHz\tL3 CACHE MB\tMEMORY\tTDP W\tSOCKET"
	sep := strings.Repeat("─", 5) + "\t" + strings.Repeat("─", 5) + "\t" + strings.Repeat("─", 8) + "\t" + strings.Repeat("─", 5) + "\t" + strings.Repeat("─", 7) + "\t" + strings.Repeat("─", 8) + "\t" + strings.Repeat("─", 9) + "\t" + strings.Repeat("─", 11) + "\t" + strings.Repeat("─", 6) + "\t" + strings.Repeat("─", 5) + "\t" + strings.Repeat("─", 6)

	if showPrice {
		header += "\tPRICE"
		sep += "\t" + strings.Repeat("─", 12)
	}

	fmt.Fprintln(tw, header)
	fmt.Fprintln(tw, sep)

	for _, cpu := range cpus {
		brand := cpu.Brand
		if brand == "" {
			brand = "N/A"
		}

		var prefix string
		switch brand {
		case "AMD":
			prefix = "EPYC"
		case "Intel":
			prefix = "Xeon"
		default:
			prefix = ""
		}

		if cpu.Codename == "" {
			// Unknown model
			modelStr := cpu.Model
			if prefix != "" {
				modelStr = prefix + " " + cpu.Model
			}
			row := fmt.Sprintf("%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s",
				brand, modelStr, "N/A", "N/A", "N/A", "N/A", "N/A", "N/A", "N/A", "N/A", "N/A")
			if showPrice {
				price := cpu.Price
				if price == "" {
					price = "N/A"
				}
				row += "\t" + price
			}
			fmt.Fprintln(tw, row)
		} else {
			modelStr := cpu.Model
			if brand == "AMD" {
				modelStr = "EPYC " + cpu.Model
			} else if brand == "Intel" {
				modelStr = "Xeon " + cpu.Model
			}
			boostStr := fmt.Sprintf("%.2f", cpu.BoostClock)
			if cpu.BoostClock == 0 {
				boostStr = "N/A"
			}
			row := fmt.Sprintf("%s\t%s\t%s\t%d\t%d\t%.2f\t%s\t%d\t%s\t%d\t%s",
				brand, modelStr, cpu.Codename, cpu.Cores, cpu.Threads,
				cpu.BaseClock, boostStr, cpu.L3Cache,
				cpu.MemoryType, cpu.TDP, cpu.Socket)
			if showPrice {
				price := cpu.Price
				if price == "" {
					price = "N/A"
				}
				row += "\t" + price
			}
			fmt.Fprintln(tw, row)
		}
	}

	tw.Flush()
}
