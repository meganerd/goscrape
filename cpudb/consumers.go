package cpudb

import (
	"fmt"
	"strings"
)

type CPUFamily int

const (
	FamilyUnknown CPUFamily = iota
	FamilyEPYC
	FamilyXeon
	FamilyRyzen
	FamilyThreadripper
	FamilyCore
	FamilyAtom
)

func (f CPUFamily) String() string {
	switch f {
	case FamilyEPYC:
		return "EPYC"
	case FamilyXeon:
		return "Xeon"
	case FamilyRyzen:
		return "Ryzen"
	case FamilyThreadripper:
		return "Threadripper"
	case FamilyCore:
		return "Core"
	case FamilyAtom:
		return "Atom"
	default:
		return "Unknown"
	}
}

func DetectFamily(model string) CPUFamily {
	upper := strings.ToUpper(model)
	switch {
	case strings.Contains(upper, "EPYC"):
		return FamilyEPYC
	case strings.Contains(upper, "XEON"):
		return FamilyXeon
	case strings.Contains(upper, "THREADRIPPER"):
		return FamilyThreadripper
	case strings.HasPrefix(upper, "I3") || strings.HasPrefix(upper, "I5") ||
		strings.HasPrefix(upper, "I7") || strings.HasPrefix(upper, "I9") ||
		strings.HasPrefix(upper, "CORE I"):
		return FamilyCore
	case strings.HasPrefix(upper, "ATOM"):
		return FamilyAtom
	case isRyzenModel(model):
		return FamilyRyzen
	default:
		return FamilyUnknown
	}
}

func isRyzenModel(model string) bool {
	upper := strings.ToUpper(model)
	ryzenPrefixes := []string{"RYZEN ", "RADEON ", "RYZEN ", "RYZEN 3", "RYZEN 5", "RYZEN 7", "RYZEN 9",
		"5600", "5700", "5800", "5900", "5950", "7600", "7700", "7800", "7900", "7950",
		"3600", "3700", "3800", "3900", "3950", "5950X", "5950",
		"4500", "5500", "5700G", "5700X"}
	for _, prefix := range ryzenPrefixes {
		if strings.HasPrefix(upper, prefix) {
			return true
		}
	}
	return false
}

var ryzenDB = map[string]CPU{
	// Ryzen 5000 (Zen 3)
	"5600X": {Brand: "AMD", Model: "5600X", Codename: "Vermeer", Cores: 6, Threads: 12, BaseClock: 3.7, BoostClock: 4.6, L3Cache: 32, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"5600G": {Brand: "AMD", Model: "5600G", Codename: "Cezanne", Cores: 6, Threads: 12, BaseClock: 3.9, BoostClock: 4.4, L3Cache: 16, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"5600":  {Brand: "AMD", Model: "5600", Codename: "Vermeer", Cores: 6, Threads: 12, BaseClock: 3.5, BoostClock: 4.4, L3Cache: 32, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"5700G": {Brand: "AMD", Model: "5700G", Codename: "Cezanne", Cores: 8, Threads: 16, BaseClock: 3.8, BoostClock: 4.6, L3Cache: 16, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"5700X": {Brand: "AMD", Model: "5700X", Codename: "Vermeer", Cores: 8, Threads: 16, BaseClock: 3.4, BoostClock: 4.6, L3Cache: 32, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"5700":  {Brand: "AMD", Model: "5700", Codename: "Vermeer", Cores: 8, Threads: 16, BaseClock: 3.7, BoostClock: 4.6, L3Cache: 32, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"5800X": {Brand: "AMD", Model: "5800X", Codename: "Vermeer", Cores: 8, Threads: 16, BaseClock: 3.8, BoostClock: 4.7, L3Cache: 32, MemoryType: "DDR4", TDP: 105, Socket: "AM4"},
	"5800":  {Brand: "AMD", Model: "5800", Codename: "Vermeer", Cores: 8, Threads: 16, BaseClock: 3.4, BoostClock: 4.6, L3Cache: 32, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"5900X": {Brand: "AMD", Model: "5900X", Codename: "Vermeer", Cores: 12, Threads: 24, BaseClock: 3.7, BoostClock: 4.8, L3Cache: 64, MemoryType: "DDR4", TDP: 105, Socket: "AM4"},
	"5900":  {Brand: "AMD", Model: "5900", Codename: "Vermeer", Cores: 12, Threads: 24, BaseClock: 3.0, BoostClock: 4.7, L3Cache: 64, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"5950X": {Brand: "AMD", Model: "5950X", Codename: "Vermeer", Cores: 16, Threads: 32, BaseClock: 3.4, BoostClock: 4.9, L3Cache: 64, MemoryType: "DDR4", TDP: 105, Socket: "AM4"},
	"5950":  {Brand: "AMD", Model: "5950", Codename: "Vermeer", Cores: 16, Threads: 32, BaseClock: 3.4, BoostClock: 4.9, L3Cache: 64, MemoryType: "DDR4", TDP: 105, Socket: "AM4"},

	// Ryzen 7000 (Zen 4)
	"7600X":   {Brand: "AMD", Model: "7600X", Codename: "Raphael", Cores: 6, Threads: 12, BaseClock: 4.7, BoostClock: 5.3, L3Cache: 32, MemoryType: "DDR5", TDP: 105, Socket: "AM5"},
	"7700X":   {Brand: "AMD", Model: "7700X", Codename: "Raphael", Cores: 8, Threads: 16, BaseClock: 4.5, BoostClock: 5.4, L3Cache: 32, MemoryType: "DDR5", TDP: 105, Socket: "AM5"},
	"7800X3D": {Brand: "AMD", Model: "7800X3D", Codename: "Raphael", Cores: 8, Threads: 16, BaseClock: 4.2, BoostClock: 5.0, L3Cache: 96, MemoryType: "DDR5", TDP: 120, Socket: "AM5"},
	"7900X":   {Brand: "AMD", Model: "7900X", Codename: "Raphael", Cores: 12, Threads: 24, BaseClock: 4.7, BoostClock: 5.6, L3Cache: 64, MemoryType: "DDR5", TDP: 170, Socket: "AM5"},
	"7900":    {Brand: "AMD", Model: "7900", Codename: "Raphael", Cores: 12, Threads: 24, BaseClock: 3.7, BoostClock: 5.4, L3Cache: 64, MemoryType: "DDR5", TDP: 65, Socket: "AM5"},
	"7950X":   {Brand: "AMD", Model: "7950X", Codename: "Raphael", Cores: 16, Threads: 32, BaseClock: 4.5, BoostClock: 5.7, L3Cache: 64, MemoryType: "DDR5", TDP: 170, Socket: "AM5"},
	"7950":    {Brand: "AMD", Model: "7950", Codename: "Raphael", Cores: 16, Threads: 32, BaseClock: 3.5, BoostClock: 5.4, L3Cache: 64, MemoryType: "DDR5", TDP: 65, Socket: "AM5"},

	// Ryzen 3000 (Zen 2)
	"3600":   {Brand: "AMD", Model: "3600", Codename: "Matisse", Cores: 6, Threads: 12, BaseClock: 3.6, BoostClock: 4.2, L3Cache: 32, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"3600X":  {Brand: "AMD", Model: "3600X", Codename: "Matisse", Cores: 6, Threads: 12, BaseClock: 3.8, BoostClock: 4.4, L3Cache: 32, MemoryType: "DDR4", TDP: 95, Socket: "AM4"},
	"3700X":  {Brand: "AMD", Model: "3700X", Codename: "Matisse", Cores: 8, Threads: 16, BaseClock: 3.6, BoostClock: 4.4, L3Cache: 32, MemoryType: "DDR4", TDP: 65, Socket: "AM4"},
	"3800X":  {Brand: "AMD", Model: "3800X", Codename: "Matisse", Cores: 8, Threads: 16, BaseClock: 3.9, BoostClock: 4.5, L3Cache: 32, MemoryType: "DDR4", TDP: 105, Socket: "AM4"},
	"3900X":  {Brand: "AMD", Model: "3900X", Codename: "Matisse", Cores: 12, Threads: 24, BaseClock: 3.8, BoostClock: 4.6, L3Cache: 64, MemoryType: "DDR4", TDP: 105, Socket: "AM4"},
	"3900XT": {Brand: "AMD", Model: "3900XT", Codename: "Matisse", Cores: 12, Threads: 24, BaseClock: 3.8, BoostClock: 4.7, L3Cache: 64, MemoryType: "DDR4", TDP: 105, Socket: "AM4"},
	"3955WX": {Brand: "AMD", Model: "3955WX", Codename: "Matisse", Cores: 16, Threads: 32, BaseClock: 3.9, BoostClock: 4.3, L3Cache: 64, MemoryType: "DDR4", TDP: 280, Socket: "sWRX8"},
	"3960X":  {Brand: "AMD", Model: "3960X", Codename: "Matisse", Cores: 24, Threads: 48, BaseClock: 3.8, BoostClock: 4.5, L3Cache: 128, MemoryType: "DDR4", TDP: 280, Socket: "sTRX4"},
	"3970X":  {Brand: "AMD", Model: "3970X", Codename: "Matisse", Cores: 32, Threads: 64, BaseClock: 3.7, BoostClock: 4.5, L3Cache: 128, MemoryType: "DDR4", TDP: 280, Socket: "sTRX4"},
	"3990X":  {Brand: "AMD", Model: "3990X", Codename: "Matisse", Cores: 64, Threads: 128, BaseClock: 2.9, BoostClock: 4.3, L3Cache: 256, MemoryType: "DDR4", TDP: 280, Socket: "sTRX4"},
	"3975WX": {Brand: "AMD", Model: "3975WX", Codename: "Matisse", Cores: 32, Threads: 64, BaseClock: 3.5, BoostClock: 4.2, L3Cache: 128, MemoryType: "DDR4", TDP: 280, Socket: "sWRX8"},
	"3965WX": {Brand: "AMD", Model: "3965WX", Codename: "Matisse", Cores: 24, Threads: 48, BaseClock: 3.8, BoostClock: 4.2, L3Cache: 128, MemoryType: "DDR4", TDP: 280, Socket: "sWRX8"},

	// Ryzen 5000 PRO - Already defined above

	// Threadripper 7000 (Zen 4)
	"7980X":  {Brand: "AMD", Model: "7980X", Codename: "Storm Peak", Cores: 64, Threads: 128, BaseClock: 2.2, BoostClock: 4.8, L3Cache: 256, MemoryType: "DDR5", TDP: 350, Socket: "sTR5"},
	"7970X":  {Brand: "AMD", Model: "7970X", Codename: "Storm Peak", Cores: 32, Threads: 64, BaseClock: 3.0, BoostClock: 5.3, L3Cache: 128, MemoryType: "DDR5", TDP: 350, Socket: "sTR5"},
	"7960X":  {Brand: "AMD", Model: "7960X", Codename: "Storm Peak", Cores: 24, Threads: 48, BaseClock: 3.2, BoostClock: 5.3, L3Cache: 128, MemoryType: "DDR5", TDP: 350, Socket: "sTR5"},
	"7950WX": {Brand: "AMD", Model: "7950WX", Codename: "Storm Peak", Cores: 24, Threads: 48, BaseClock: 4.2, BoostClock: 5.3, L3Cache: 128, MemoryType: "DDR5", TDP: 350, Socket: "sTR5"},
	"7985WX": {Brand: "AMD", Model: "7985WX", Codename: "Storm Peak", Cores: 64, Threads: 128, BaseClock: 3.2, BoostClock: 5.1, L3Cache: 256, MemoryType: "DDR5", TDP: 350, Socket: "sTR5"},

	// Threadripper PRO 5000 (Zen 3)
	"5995WX": {Brand: "AMD", Model: "5995WX", Codename: "Chagall", Cores: 64, Threads: 128, BaseClock: 2.7, BoostClock: 4.5, L3Cache: 256, MemoryType: "DDR4", TDP: 280, Socket: "sWRX8"},
	"5975WX": {Brand: "AMD", Model: "5975WX", Codename: "Chagall", Cores: 32, Threads: 64, BaseClock: 3.6, BoostClock: 4.5, L3Cache: 128, MemoryType: "DDR4", TDP: 280, Socket: "sWRX8"},
	"5965WX": {Brand: "AMD", Model: "5965WX", Codename: "Chagall", Cores: 24, Threads: 48, BaseClock: 3.8, BoostClock: 4.5, L3Cache: 128, MemoryType: "DDR4", TDP: 280, Socket: "sWRX8"},
	"5955WX": {Brand: "AMD", Model: "5955WX", Codename: "Chagall", Cores: 16, Threads: 32, BaseClock: 4.0, BoostClock: 4.5, L3Cache: 64, MemoryType: "DDR4", TDP: 280, Socket: "sWRX8"},
	"5945WX": {Brand: "AMD", Model: "5945WX", Codename: "Chagall", Cores: 12, Threads: 24, BaseClock: 4.1, BoostClock: 4.5, L3Cache: 64, MemoryType: "DDR4", TDP: 280, Socket: "sWRX8"},

	// Threadripper 3000 (Zen 2)
	"3990XTR": {Brand: "AMD", Model: "3990X", Codename: "Castle Peak", Cores: 64, Threads: 128, BaseClock: 2.9, BoostClock: 4.3, L3Cache: 256, MemoryType: "DDR4", TDP: 280, Socket: "sTRX4"},
	"3970XTR": {Brand: "AMD", Model: "3970X", Codename: "Castle Peak", Cores: 32, Threads: 64, BaseClock: 3.7, BoostClock: 4.5, L3Cache: 128, MemoryType: "DDR4", TDP: 280, Socket: "sTRX4"},
	"3960XTR": {Brand: "AMD", Model: "3960X", Codename: "Castle Peak", Cores: 24, Threads: 48, BaseClock: 3.8, BoostClock: 4.5, L3Cache: 128, MemoryType: "DDR4", TDP: 280, Socket: "sTRX4"},

	// Intel Core 12000 (Alder Lake)
	"i9-12900K":  {Brand: "Intel", Model: "i9-12900K", Codename: "Alder Lake", Cores: 16, Threads: 24, BaseClock: 3.2, BoostClock: 5.2, L3Cache: 30, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i9-12900KF": {Brand: "Intel", Model: "i9-12900KF", Codename: "Alder Lake", Cores: 16, Threads: 24, BaseClock: 3.2, BoostClock: 5.2, L3Cache: 30, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i7-12700K":  {Brand: "Intel", Model: "i7-12700K", Codename: "Alder Lake", Cores: 12, Threads: 20, BaseClock: 3.6, BoostClock: 5.0, L3Cache: 25, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i7-12700KF": {Brand: "Intel", Model: "i7-12700KF", Codename: "Alder Lake", Cores: 12, Threads: 20, BaseClock: 3.6, BoostClock: 5.0, L3Cache: 25, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i5-12600K":  {Brand: "Intel", Model: "i5-12600K", Codename: "Alder Lake", Cores: 10, Threads: 16, BaseClock: 3.7, BoostClock: 4.9, L3Cache: 20, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i5-12600KF": {Brand: "Intel", Model: "i5-12600KF", Codename: "Alder Lake", Cores: 10, Threads: 16, BaseClock: 3.7, BoostClock: 4.9, L3Cache: 20, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i5-12400":   {Brand: "Intel", Model: "i5-12400", Codename: "Alder Lake", Cores: 6, Threads: 12, BaseClock: 2.5, BoostClock: 4.4, L3Cache: 18, MemoryType: "DDR5", TDP: 65, Socket: "LGA1700"},
	"i3-12100":   {Brand: "Intel", Model: "i3-12100", Codename: "Alder Lake", Cores: 4, Threads: 8, BaseClock: 3.3, BoostClock: 4.3, L3Cache: 12, MemoryType: "DDR5", TDP: 60, Socket: "LGA1700"},

	// Intel Core 13000 (Raptor Lake)
	"i9-13900K":  {Brand: "Intel", Model: "i9-13900K", Codename: "Raptor Lake", Cores: 24, Threads: 32, BaseClock: 3.0, BoostClock: 5.8, L3Cache: 36, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i9-13900KF": {Brand: "Intel", Model: "i9-13900KF", Codename: "Raptor Lake", Cores: 24, Threads: 32, BaseClock: 3.0, BoostClock: 5.8, L3Cache: 36, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i7-13700K":  {Brand: "Intel", Model: "i7-13700K", Codename: "Raptor Lake", Cores: 16, Threads: 24, BaseClock: 3.4, BoostClock: 5.4, L3Cache: 30, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i7-13700KF": {Brand: "Intel", Model: "i7-13700KF", Codename: "Raptor Lake", Cores: 16, Threads: 24, BaseClock: 3.4, BoostClock: 5.4, L3Cache: 30, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i5-13600K":  {Brand: "Intel", Model: "i5-13600K", Codename: "Raptor Lake", Cores: 14, Threads: 20, BaseClock: 3.5, BoostClock: 5.1, L3Cache: 24, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i5-13600KF": {Brand: "Intel", Model: "i5-13600KF", Codename: "Raptor Lake", Cores: 14, Threads: 20, BaseClock: 3.5, BoostClock: 5.1, L3Cache: 24, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i5-13400":   {Brand: "Intel", Model: "i5-13400", Codename: "Raptor Lake", Cores: 10, Threads: 16, BaseClock: 2.5, BoostClock: 4.6, L3Cache: 20, MemoryType: "DDR5", TDP: 65, Socket: "LGA1700"},
	"i3-13100":   {Brand: "Intel", Model: "i3-13100", Codename: "Raptor Lake", Cores: 4, Threads: 8, BaseClock: 3.4, BoostClock: 4.5, L3Cache: 12, MemoryType: "DDR5", TDP: 60, Socket: "LGA1700"},

	// Intel Core 14000 (Raptor Lake Refresh)
	"i9-14900K":  {Brand: "Intel", Model: "i9-14900K", Codename: "Raptor Lake Refresh", Cores: 24, Threads: 32, BaseClock: 3.2, BoostClock: 6.0, L3Cache: 36, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i9-14900KF": {Brand: "Intel", Model: "i9-14900KF", Codename: "Raptor Lake Refresh", Cores: 24, Threads: 32, BaseClock: 3.2, BoostClock: 6.0, L3Cache: 36, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i7-14700K":  {Brand: "Intel", Model: "i7-14700K", Codename: "Raptor Lake Refresh", Cores: 20, Threads: 28, BaseClock: 3.4, BoostClock: 5.6, L3Cache: 33, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i7-14700KF": {Brand: "Intel", Model: "i7-14700KF", Codename: "Raptor Lake Refresh", Cores: 20, Threads: 28, BaseClock: 3.4, BoostClock: 5.6, L3Cache: 33, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i5-14600K":  {Brand: "Intel", Model: "i5-14600K", Codename: "Raptor Lake Refresh", Cores: 14, Threads: 20, BaseClock: 3.5, BoostClock: 5.3, L3Cache: 24, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},
	"i5-14600KF": {Brand: "Intel", Model: "i5-14600KF", Codename: "Raptor Lake Refresh", Cores: 14, Threads: 20, BaseClock: 3.5, BoostClock: 5.3, L3Cache: 24, MemoryType: "DDR5", TDP: 125, Socket: "LGA1700"},

	// Intel Core 10000 (Comet Lake)
	"i9-10900K": {Brand: "Intel", Model: "i9-10900K", Codename: "Comet Lake", Cores: 10, Threads: 20, BaseClock: 3.7, BoostClock: 5.3, L3Cache: 20, MemoryType: "DDR4", TDP: 125, Socket: "LGA1200"},
	"i7-10700K": {Brand: "Intel", Model: "i7-10700K", Codename: "Comet Lake", Cores: 8, Threads: 16, BaseClock: 3.8, BoostClock: 5.1, L3Cache: 16, MemoryType: "DDR4", TDP: 125, Socket: "LGA1200"},
	"i5-10600K": {Brand: "Intel", Model: "i5-10600K", Codename: "Comet Lake", Cores: 6, Threads: 12, BaseClock: 4.1, BoostClock: 4.8, L3Cache: 12, MemoryType: "DDR4", TDP: 125, Socket: "LGA1200"},
	"i5-10400":  {Brand: "Intel", Model: "i5-10400", Codename: "Comet Lake", Cores: 6, Threads: 12, BaseClock: 2.9, BoostClock: 4.3, L3Cache: 12, MemoryType: "DDR4", TDP: 65, Socket: "LGA1200"},
	"i3-10100":  {Brand: "Intel", Model: "i3-10100", Codename: "Comet Lake", Cores: 4, Threads: 8, BaseClock: 3.6, BoostClock: 4.3, L3Cache: 6, MemoryType: "DDR4", TDP: 65, Socket: "LGA1200"},

	// Intel Atom (various)
	"Atom C3758":  {Brand: "Intel", Model: "Atom C3758", Codename: "Rangeley", Cores: 8, Threads: 8, BaseClock: 2.2, BoostClock: 0, L3Cache: 16, MemoryType: "DDR4", TDP: 25, Socket: "BGA"},
	"Atom C3558":  {Brand: "Intel", Model: "Atom C3558", Codename: "Rangeley", Cores: 4, Threads: 4, BaseClock: 2.2, BoostClock: 0, L3Cache: 8, MemoryType: "DDR4", TDP: 16, Socket: "BGA"},
	"Atom C3338":  {Brand: "Intel", Model: "Atom C3338", Codename: "Denverton", Cores: 2, Threads: 2, BaseClock: 1.5, BoostClock: 2.2, L3Cache: 4, MemoryType: "DDR4", TDP: 8, Socket: "BGA"},
	"Atom C3858":  {Brand: "Intel", Model: "Atom C3858", Codename: "Broadwell-DE", Cores: 12, Threads: 12, BaseClock: 2.0, BoostClock: 0, L3Cache: 12, MemoryType: "DDR4", TDP: 25, Socket: "BGA"},
	"Atom C3958":  {Brand: "Intel", Model: "Atom C3958", Codename: "Broadwell-DE", Cores: 16, Threads: 16, BaseClock: 2.0, BoostClock: 0, L3Cache: 16, MemoryType: "DDR4", TDP: 25, Socket: "BGA"},
	"Atom C2550":  {Brand: "Intel", Model: "Atom C2550", Codename: "Avoton", Cores: 4, Threads: 4, BaseClock: 1.7, BoostClock: 0, L3Cache: 2, MemoryType: "DDR3", TDP: 14, Socket: "BGA"},
	"Atom C2750":  {Brand: "Intel", Model: "Atom C2750", Codename: "Avoton", Cores: 8, Threads: 8, BaseClock: 2.4, BoostClock: 0, L3Cache: 2, MemoryType: "DDR3", TDP: 20, Socket: "BGA"},
	"Atom C3758R": {Brand: "Intel", Model: "Atom C3758R", Codename: "Rangeley", Cores: 8, Threads: 8, BaseClock: 2.4, BoostClock: 0, L3Cache: 16, MemoryType: "DDR4", TDP: 25, Socket: "BGA"},
	"Atom C3336":  {Brand: "Intel", Model: "Atom C3336", Codename: "Goldmont", Cores: 1, Threads: 1, BaseClock: 1.1, BoostClock: 1.5, L3Cache: 2, MemoryType: "DDR4", TDP: 5, Socket: "BGA"},
	"Atom C3708":  {Brand: "Intel", Model: "Atom C3708", Codename: "Broadwell-DE", Cores: 8, Threads: 8, BaseClock: 1.7, BoostClock: 0, L3Cache: 8, MemoryType: "DDR4", TDP: 15, Socket: "BGA"},
}

func LookupConsumer(model string) (CPU, bool) {
	cpu, ok := ryzenDB[model]
	if !ok {
		return CPU{Brand: detectBrand(model), Model: model}, false
	}
	return cpu, true
}

func detectBrand(model string) string {
	upper := strings.ToUpper(model)
	if strings.HasPrefix(upper, "I3") || strings.HasPrefix(upper, "I5") ||
		strings.HasPrefix(upper, "I7") || strings.HasPrefix(upper, "I9") ||
		strings.HasPrefix(upper, "CORE I") || strings.Contains(upper, "ATOM") {
		return "Intel"
	}
	return "AMD"
}

func (c CPU) ToJSON() string {
	return fmt.Sprintf(`{
  "brand": %q,
  "model": %q,
  "codename": %q,
  "cores": %d,
  "threads": %d,
  "baseClock": %.2f,
  "boostClock": %.2f,
  "l3Cache": %d,
  "memoryType": %q,
  "tdp": %d,
  "socket": %q
}`, c.Brand, c.Model, c.Codename, c.Cores, c.Threads,
		c.BaseClock, c.BoostClock, c.L3Cache, c.MemoryType, c.TDP, c.Socket)
}

func (c CPU) ToCSV() string {
	boost := c.BoostClock
	if boost == 0 {
		boost = -1
	}
	return fmt.Sprintf("%s,%s,%s,%d,%d,%.2f,%.2f,%d,%s,%d,%s",
		c.Brand, c.Model, c.Codename, c.Cores, c.Threads,
		c.BaseClock, boost, c.L3Cache, c.MemoryType, c.TDP, c.Socket)
}
