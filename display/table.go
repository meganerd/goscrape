package display

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/meganerd/goscrape/cpudb"
)

// PrintTable writes a formatted table of CPU specs to the given writer.
func PrintTable(w io.Writer, cpus []cpudb.CPU) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	// Header
	fmt.Fprintln(tw, "BRAND\tMODEL\tCODENAME\tCORES\tTHREADS\tBASE GHz\tBOOST GHz\tL3 CACHE MB\tMEMORY\tTDP W\tSOCKET")
	fmt.Fprintln(tw, strings.Repeat("─", 5)+"\t"+strings.Repeat("─", 5)+"\t"+strings.Repeat("─", 8)+"\t"+strings.Repeat("─", 5)+"\t"+strings.Repeat("─", 7)+"\t"+strings.Repeat("─", 8)+"\t"+strings.Repeat("─", 9)+"\t"+strings.Repeat("─", 11)+"\t"+strings.Repeat("─", 6)+"\t"+strings.Repeat("─", 5)+"\t"+strings.Repeat("─", 6))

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
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				brand, modelStr, "N/A", "N/A", "N/A", "N/A", "N/A", "N/A", "N/A", "N/A", "N/A")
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
			fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%d\t%.2f\t%s\t%d\t%s\t%d\t%s\n",
				brand, modelStr, cpu.Codename, cpu.Cores, cpu.Threads,
				cpu.BaseClock, boostStr, cpu.L3Cache,
				cpu.MemoryType, cpu.TDP, cpu.Socket)
		}
	}

	tw.Flush()
}
