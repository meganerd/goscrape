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
	fmt.Fprintln(tw, "MODEL\tCODENAME\tCORES\tTHREADS\tBASE GHz\tBOOST GHz\tL3 CACHE MB\tMEMORY\tTDP W\tSOCKET")
	fmt.Fprintln(tw, strings.Repeat("─", 5)+"\t"+strings.Repeat("─", 8)+"\t"+strings.Repeat("─", 5)+"\t"+strings.Repeat("─", 7)+"\t"+strings.Repeat("─", 8)+"\t"+strings.Repeat("─", 9)+"\t"+strings.Repeat("─", 11)+"\t"+strings.Repeat("─", 6)+"\t"+strings.Repeat("─", 5)+"\t"+strings.Repeat("─", 6))

	for _, cpu := range cpus {
		if cpu.Codename == "" {
			// Unknown model
			fmt.Fprintf(tw, "EPYC %s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
				cpu.Model, "N/A", "N/A", "N/A", "N/A", "N/A", "N/A", "N/A", "N/A", "N/A")
		} else {
			fmt.Fprintf(tw, "EPYC %s\t%s\t%d\t%d\t%.2f\t%.2f\t%d\t%s\t%d\t%s\n",
				cpu.Model, cpu.Codename, cpu.Cores, cpu.Threads,
				cpu.BaseClock, cpu.BoostClock, cpu.L3Cache,
				cpu.MemoryType, cpu.TDP, cpu.Socket)
		}
	}

	tw.Flush()
}
