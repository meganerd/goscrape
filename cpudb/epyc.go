package cpudb

// CPU holds the specification data for a processor.
type CPU struct {
	Model      string
	Codename   string
	Cores      int
	Threads    int
	BaseClock  float64 // GHz
	BoostClock float64 // GHz
	L3Cache    int     // MB
	MemoryType string
	TDP        int // Watts
	Socket     string
}

// Lookup returns the CPU specs for a given EPYC model number (e.g., "7551").
// If the model is not found, it returns a CPU with only the Model field set
// and found=false.
func Lookup(model string) (CPU, bool) {
	cpu, ok := epycDB[model]
	if !ok {
		return CPU{Model: model}, false
	}
	return cpu, true
}

// AllModels returns all known model numbers.
func AllModels() []string {
	models := make([]string, 0, len(epycDB))
	for m := range epycDB {
		models = append(models, m)
	}
	return models
}

var epycDB = map[string]CPU{
	// ═══ Naples (Zen 1, SP3, DDR4) ═══
	"7251": {Model: "7251", Codename: "Naples", Cores: 8, Threads: 16, BaseClock: 2.1, BoostClock: 2.9, L3Cache: 32, MemoryType: "DDR4", TDP: 120, Socket: "SP3"},
	"7281": {Model: "7281", Codename: "Naples", Cores: 16, Threads: 32, BaseClock: 2.1, BoostClock: 2.7, L3Cache: 32, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7301": {Model: "7301", Codename: "Naples", Cores: 16, Threads: 32, BaseClock: 2.2, BoostClock: 2.7, L3Cache: 64, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7351": {Model: "7351", Codename: "Naples", Cores: 16, Threads: 32, BaseClock: 2.4, BoostClock: 2.9, L3Cache: 64, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7401": {Model: "7401", Codename: "Naples", Cores: 24, Threads: 48, BaseClock: 2.0, BoostClock: 3.0, L3Cache: 64, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7451": {Model: "7451", Codename: "Naples", Cores: 24, Threads: 48, BaseClock: 2.3, BoostClock: 3.2, L3Cache: 64, MemoryType: "DDR4", TDP: 180, Socket: "SP3"},
	"7501": {Model: "7501", Codename: "Naples", Cores: 32, Threads: 64, BaseClock: 2.0, BoostClock: 3.0, L3Cache: 64, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7551": {Model: "7551", Codename: "Naples", Cores: 32, Threads: 64, BaseClock: 2.0, BoostClock: 3.0, L3Cache: 64, MemoryType: "DDR4", TDP: 180, Socket: "SP3"},
	"7601": {Model: "7601", Codename: "Naples", Cores: 32, Threads: 64, BaseClock: 2.2, BoostClock: 3.2, L3Cache: 64, MemoryType: "DDR4", TDP: 180, Socket: "SP3"},

	// ═══ Rome (Zen 2, SP3, DDR4) ═══
	"7232P": {Model: "7232P", Codename: "Rome", Cores: 8, Threads: 16, BaseClock: 3.1, BoostClock: 3.2, L3Cache: 32, MemoryType: "DDR4", TDP: 120, Socket: "SP3"},
	"7252":  {Model: "7252", Codename: "Rome", Cores: 8, Threads: 16, BaseClock: 3.1, BoostClock: 3.2, L3Cache: 64, MemoryType: "DDR4", TDP: 120, Socket: "SP3"},
	"7262":  {Model: "7262", Codename: "Rome", Cores: 8, Threads: 16, BaseClock: 3.2, BoostClock: 3.4, L3Cache: 128, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7272":  {Model: "7272", Codename: "Rome", Cores: 12, Threads: 24, BaseClock: 2.9, BoostClock: 3.2, L3Cache: 64, MemoryType: "DDR4", TDP: 120, Socket: "SP3"},
	"7282":  {Model: "7282", Codename: "Rome", Cores: 16, Threads: 32, BaseClock: 2.8, BoostClock: 3.2, L3Cache: 64, MemoryType: "DDR4", TDP: 120, Socket: "SP3"},
	"7302":  {Model: "7302", Codename: "Rome", Cores: 16, Threads: 32, BaseClock: 3.0, BoostClock: 3.3, L3Cache: 128, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7352":  {Model: "7352", Codename: "Rome", Cores: 24, Threads: 48, BaseClock: 2.3, BoostClock: 3.2, L3Cache: 128, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7402":  {Model: "7402", Codename: "Rome", Cores: 24, Threads: 48, BaseClock: 2.8, BoostClock: 3.35, L3Cache: 128, MemoryType: "DDR4", TDP: 180, Socket: "SP3"},
	"7452":  {Model: "7452", Codename: "Rome", Cores: 32, Threads: 64, BaseClock: 2.35, BoostClock: 3.35, L3Cache: 128, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7502":  {Model: "7502", Codename: "Rome", Cores: 32, Threads: 64, BaseClock: 2.5, BoostClock: 3.35, L3Cache: 128, MemoryType: "DDR4", TDP: 180, Socket: "SP3"},
	"7532":  {Model: "7532", Codename: "Rome", Cores: 32, Threads: 64, BaseClock: 2.4, BoostClock: 3.3, L3Cache: 256, MemoryType: "DDR4", TDP: 200, Socket: "SP3"},
	"7542":  {Model: "7542", Codename: "Rome", Cores: 32, Threads: 64, BaseClock: 2.9, BoostClock: 3.4, L3Cache: 128, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
	"7552":  {Model: "7552", Codename: "Rome", Cores: 48, Threads: 96, BaseClock: 2.2, BoostClock: 3.3, L3Cache: 192, MemoryType: "DDR4", TDP: 200, Socket: "SP3"},
	"7642":  {Model: "7642", Codename: "Rome", Cores: 48, Threads: 96, BaseClock: 2.3, BoostClock: 3.3, L3Cache: 256, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
	"7662":  {Model: "7662", Codename: "Rome", Cores: 64, Threads: 128, BaseClock: 2.0, BoostClock: 3.3, L3Cache: 256, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
	"7702":  {Model: "7702", Codename: "Rome", Cores: 64, Threads: 128, BaseClock: 2.0, BoostClock: 3.35, L3Cache: 256, MemoryType: "DDR4", TDP: 200, Socket: "SP3"},
	"7742":  {Model: "7742", Codename: "Rome", Cores: 64, Threads: 128, BaseClock: 2.25, BoostClock: 3.4, L3Cache: 256, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
	"7H12":  {Model: "7H12", Codename: "Rome", Cores: 64, Threads: 128, BaseClock: 2.6, BoostClock: 3.3, L3Cache: 256, MemoryType: "DDR4", TDP: 280, Socket: "SP3"},

	// ═══ Milan (Zen 3, SP3, DDR4) ═══
	"7313":  {Model: "7313", Codename: "Milan", Cores: 16, Threads: 32, BaseClock: 3.0, BoostClock: 3.7, L3Cache: 128, MemoryType: "DDR4", TDP: 155, Socket: "SP3"},
	"7343":  {Model: "7343", Codename: "Milan", Cores: 16, Threads: 32, BaseClock: 3.2, BoostClock: 3.9, L3Cache: 128, MemoryType: "DDR4", TDP: 190, Socket: "SP3"},
	"7413":  {Model: "7413", Codename: "Milan", Cores: 24, Threads: 48, BaseClock: 2.65, BoostClock: 3.6, L3Cache: 128, MemoryType: "DDR4", TDP: 180, Socket: "SP3"},
	"7443":  {Model: "7443", Codename: "Milan", Cores: 24, Threads: 48, BaseClock: 2.85, BoostClock: 4.0, L3Cache: 128, MemoryType: "DDR4", TDP: 200, Socket: "SP3"},
	"7453":  {Model: "7453", Codename: "Milan", Cores: 28, Threads: 56, BaseClock: 2.75, BoostClock: 3.45, L3Cache: 64, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
	"7513":  {Model: "7513", Codename: "Milan", Cores: 32, Threads: 64, BaseClock: 2.6, BoostClock: 3.65, L3Cache: 128, MemoryType: "DDR4", TDP: 200, Socket: "SP3"},
	"7543":  {Model: "7543", Codename: "Milan", Cores: 32, Threads: 64, BaseClock: 2.8, BoostClock: 3.7, L3Cache: 256, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
	"7573X": {Model: "7573X", Codename: "Milan", Cores: 32, Threads: 64, BaseClock: 2.8, BoostClock: 3.6, L3Cache: 768, MemoryType: "DDR4", TDP: 280, Socket: "SP3"},
	"7643":  {Model: "7643", Codename: "Milan", Cores: 48, Threads: 96, BaseClock: 2.3, BoostClock: 3.6, L3Cache: 256, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
	"7663":  {Model: "7663", Codename: "Milan", Cores: 56, Threads: 112, BaseClock: 2.0, BoostClock: 3.5, L3Cache: 256, MemoryType: "DDR4", TDP: 240, Socket: "SP3"},
	"7713":  {Model: "7713", Codename: "Milan", Cores: 64, Threads: 128, BaseClock: 2.0, BoostClock: 3.675, L3Cache: 256, MemoryType: "DDR4", TDP: 225, Socket: "SP3"},
	"7763":  {Model: "7763", Codename: "Milan", Cores: 64, Threads: 128, BaseClock: 2.45, BoostClock: 3.5, L3Cache: 256, MemoryType: "DDR4", TDP: 280, Socket: "SP3"},
	"73F3":  {Model: "73F3", Codename: "Milan", Cores: 16, Threads: 32, BaseClock: 3.5, BoostClock: 4.0, L3Cache: 256, MemoryType: "DDR4", TDP: 240, Socket: "SP3"},
	"74F3":  {Model: "74F3", Codename: "Milan", Cores: 24, Threads: 48, BaseClock: 3.2, BoostClock: 4.0, L3Cache: 256, MemoryType: "DDR4", TDP: 240, Socket: "SP3"},
	"75F3":  {Model: "75F3", Codename: "Milan", Cores: 32, Threads: 64, BaseClock: 2.95, BoostClock: 4.0, L3Cache: 256, MemoryType: "DDR4", TDP: 280, Socket: "SP3"},

	// ═══ Genoa (Zen 4, SP5, DDR5) ═══
	"9124":  {Model: "9124", Codename: "Genoa", Cores: 16, Threads: 32, BaseClock: 3.0, BoostClock: 3.7, L3Cache: 64, MemoryType: "DDR5", TDP: 200, Socket: "SP5"},
	"9174F": {Model: "9174F", Codename: "Genoa", Cores: 16, Threads: 32, BaseClock: 4.1, BoostClock: 4.15, L3Cache: 256, MemoryType: "DDR5", TDP: 320, Socket: "SP5"},
	"9224":  {Model: "9224", Codename: "Genoa", Cores: 24, Threads: 48, BaseClock: 2.5, BoostClock: 3.7, L3Cache: 64, MemoryType: "DDR5", TDP: 200, Socket: "SP5"},
	"9254":  {Model: "9254", Codename: "Genoa", Cores: 24, Threads: 48, BaseClock: 2.9, BoostClock: 4.15, L3Cache: 128, MemoryType: "DDR5", TDP: 200, Socket: "SP5"},
	"9334":  {Model: "9334", Codename: "Genoa", Cores: 32, Threads: 64, BaseClock: 2.7, BoostClock: 3.9, L3Cache: 128, MemoryType: "DDR5", TDP: 210, Socket: "SP5"},
	"9354":  {Model: "9354", Codename: "Genoa", Cores: 32, Threads: 64, BaseClock: 3.25, BoostClock: 3.8, L3Cache: 256, MemoryType: "DDR5", TDP: 280, Socket: "SP5"},
	"9374F": {Model: "9374F", Codename: "Genoa", Cores: 32, Threads: 64, BaseClock: 3.85, BoostClock: 4.3, L3Cache: 256, MemoryType: "DDR5", TDP: 320, Socket: "SP5"},
	"9454":  {Model: "9454", Codename: "Genoa", Cores: 48, Threads: 96, BaseClock: 2.75, BoostClock: 3.8, L3Cache: 256, MemoryType: "DDR5", TDP: 290, Socket: "SP5"},
	"9474F": {Model: "9474F", Codename: "Genoa", Cores: 48, Threads: 96, BaseClock: 3.6, BoostClock: 4.1, L3Cache: 256, MemoryType: "DDR5", TDP: 360, Socket: "SP5"},
	"9534":  {Model: "9534", Codename: "Genoa", Cores: 64, Threads: 128, BaseClock: 2.45, BoostClock: 3.7, L3Cache: 256, MemoryType: "DDR5", TDP: 280, Socket: "SP5"},
	"9554":  {Model: "9554", Codename: "Genoa", Cores: 64, Threads: 128, BaseClock: 3.1, BoostClock: 3.75, L3Cache: 256, MemoryType: "DDR5", TDP: 360, Socket: "SP5"},
	"9634":  {Model: "9634", Codename: "Genoa", Cores: 84, Threads: 168, BaseClock: 2.25, BoostClock: 3.7, L3Cache: 384, MemoryType: "DDR5", TDP: 290, Socket: "SP5"},
	"9654":  {Model: "9654", Codename: "Genoa", Cores: 96, Threads: 192, BaseClock: 2.4, BoostClock: 3.55, L3Cache: 384, MemoryType: "DDR5", TDP: 360, Socket: "SP5"},
	"9684X": {Model: "9684X", Codename: "Genoa", Cores: 96, Threads: 192, BaseClock: 2.55, BoostClock: 3.7, L3Cache: 1152, MemoryType: "DDR5", TDP: 400, Socket: "SP5"},
	"9754":  {Model: "9754", Codename: "Bergamo", Cores: 128, Threads: 256, BaseClock: 2.25, BoostClock: 3.1, L3Cache: 256, MemoryType: "DDR5", TDP: 360, Socket: "SP5"},
}
