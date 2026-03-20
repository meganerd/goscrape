package cpudb

// LookupXeon returns the CPU specs for a given Xeon model (e.g., "Gold 6148").
// If the model is not found, it returns a CPU with only Brand and Model set.
func LookupXeon(model string) (CPU, bool) {
	cpu, ok := xeonDB[model]
	if !ok {
		return CPU{Brand: "Intel", Model: model}, false
	}
	return cpu, true
}

// AllXeonModels returns all known Intel Xeon model keys.
func AllXeonModels() []string {
	models := make([]string, 0, len(xeonDB))
	for m := range xeonDB {
		models = append(models, m)
	}
	return models
}

var xeonDB = map[string]CPU{
	// ═══ 1st Gen Skylake-SP (LGA 3647, DDR4) ═══
	"Bronze 3104":    {Brand: "Intel", Model: "Bronze 3104", Codename: "Skylake-SP", Cores: 6, Threads: 6, BaseClock: 1.70, BoostClock: 0, L3Cache: 8, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Bronze 3106":    {Brand: "Intel", Model: "Bronze 3106", Codename: "Skylake-SP", Cores: 8, Threads: 8, BaseClock: 1.70, BoostClock: 0, L3Cache: 11, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Silver 4108":    {Brand: "Intel", Model: "Silver 4108", Codename: "Skylake-SP", Cores: 8, Threads: 16, BaseClock: 1.80, BoostClock: 3.00, L3Cache: 11, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Silver 4110":    {Brand: "Intel", Model: "Silver 4110", Codename: "Skylake-SP", Cores: 8, Threads: 16, BaseClock: 2.10, BoostClock: 3.00, L3Cache: 11, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Silver 4114":    {Brand: "Intel", Model: "Silver 4114", Codename: "Skylake-SP", Cores: 10, Threads: 20, BaseClock: 2.20, BoostClock: 3.00, L3Cache: 14, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Silver 4116":    {Brand: "Intel", Model: "Silver 4116", Codename: "Skylake-SP", Cores: 12, Threads: 24, BaseClock: 2.10, BoostClock: 3.00, L3Cache: 17, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Gold 5115":      {Brand: "Intel", Model: "Gold 5115", Codename: "Skylake-SP", Cores: 10, Threads: 20, BaseClock: 2.40, BoostClock: 3.20, L3Cache: 14, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Gold 5118":      {Brand: "Intel", Model: "Gold 5118", Codename: "Skylake-SP", Cores: 12, Threads: 24, BaseClock: 2.30, BoostClock: 3.20, L3Cache: 17, MemoryType: "DDR4", TDP: 105, Socket: "LGA 3647"},
	"Gold 5120":      {Brand: "Intel", Model: "Gold 5120", Codename: "Skylake-SP", Cores: 14, Threads: 28, BaseClock: 2.20, BoostClock: 3.20, L3Cache: 19, MemoryType: "DDR4", TDP: 105, Socket: "LGA 3647"},
	"Gold 5122":      {Brand: "Intel", Model: "Gold 5122", Codename: "Skylake-SP", Cores: 4, Threads: 8, BaseClock: 3.60, BoostClock: 3.70, L3Cache: 17, MemoryType: "DDR4", TDP: 105, Socket: "LGA 3647"},
	"Gold 6126":      {Brand: "Intel", Model: "Gold 6126", Codename: "Skylake-SP", Cores: 12, Threads: 24, BaseClock: 2.60, BoostClock: 3.70, L3Cache: 19, MemoryType: "DDR4", TDP: 125, Socket: "LGA 3647"},
	"Gold 6128":      {Brand: "Intel", Model: "Gold 6128", Codename: "Skylake-SP", Cores: 6, Threads: 12, BaseClock: 3.40, BoostClock: 3.70, L3Cache: 19, MemoryType: "DDR4", TDP: 115, Socket: "LGA 3647"},
	"Gold 6130":      {Brand: "Intel", Model: "Gold 6130", Codename: "Skylake-SP", Cores: 16, Threads: 32, BaseClock: 2.10, BoostClock: 3.70, L3Cache: 22, MemoryType: "DDR4", TDP: 125, Socket: "LGA 3647"},
	"Gold 6132":      {Brand: "Intel", Model: "Gold 6132", Codename: "Skylake-SP", Cores: 14, Threads: 28, BaseClock: 2.60, BoostClock: 3.70, L3Cache: 19, MemoryType: "DDR4", TDP: 140, Socket: "LGA 3647"},
	"Gold 6134":      {Brand: "Intel", Model: "Gold 6134", Codename: "Skylake-SP", Cores: 8, Threads: 16, BaseClock: 3.20, BoostClock: 3.70, L3Cache: 25, MemoryType: "DDR4", TDP: 130, Socket: "LGA 3647"},
	"Gold 6138":      {Brand: "Intel", Model: "Gold 6138", Codename: "Skylake-SP", Cores: 20, Threads: 40, BaseClock: 2.00, BoostClock: 3.70, L3Cache: 28, MemoryType: "DDR4", TDP: 125, Socket: "LGA 3647"},
	"Gold 6140":      {Brand: "Intel", Model: "Gold 6140", Codename: "Skylake-SP", Cores: 18, Threads: 36, BaseClock: 2.30, BoostClock: 3.70, L3Cache: 25, MemoryType: "DDR4", TDP: 140, Socket: "LGA 3647"},
	"Gold 6142":      {Brand: "Intel", Model: "Gold 6142", Codename: "Skylake-SP", Cores: 16, Threads: 32, BaseClock: 2.60, BoostClock: 3.70, L3Cache: 22, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
	"Gold 6148":      {Brand: "Intel", Model: "Gold 6148", Codename: "Skylake-SP", Cores: 20, Threads: 40, BaseClock: 2.40, BoostClock: 3.70, L3Cache: 28, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
	"Gold 6150":      {Brand: "Intel", Model: "Gold 6150", Codename: "Skylake-SP", Cores: 18, Threads: 36, BaseClock: 2.70, BoostClock: 3.70, L3Cache: 25, MemoryType: "DDR4", TDP: 165, Socket: "LGA 3647"},
	"Gold 6152":      {Brand: "Intel", Model: "Gold 6152", Codename: "Skylake-SP", Cores: 22, Threads: 44, BaseClock: 2.10, BoostClock: 3.70, L3Cache: 30, MemoryType: "DDR4", TDP: 140, Socket: "LGA 3647"},
	"Gold 6154":      {Brand: "Intel", Model: "Gold 6154", Codename: "Skylake-SP", Cores: 18, Threads: 36, BaseClock: 3.00, BoostClock: 3.70, L3Cache: 25, MemoryType: "DDR4", TDP: 200, Socket: "LGA 3647"},
	"Platinum 8153":  {Brand: "Intel", Model: "Platinum 8153", Codename: "Skylake-SP", Cores: 16, Threads: 32, BaseClock: 2.00, BoostClock: 2.80, L3Cache: 22, MemoryType: "DDR4", TDP: 125, Socket: "LGA 3647"},
	"Platinum 8156":  {Brand: "Intel", Model: "Platinum 8156", Codename: "Skylake-SP", Cores: 4, Threads: 8, BaseClock: 3.60, BoostClock: 3.70, L3Cache: 17, MemoryType: "DDR4", TDP: 105, Socket: "LGA 3647"},
	"Platinum 8158":  {Brand: "Intel", Model: "Platinum 8158", Codename: "Skylake-SP", Cores: 12, Threads: 24, BaseClock: 3.00, BoostClock: 3.70, L3Cache: 25, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
	"Platinum 8160":  {Brand: "Intel", Model: "Platinum 8160", Codename: "Skylake-SP", Cores: 24, Threads: 48, BaseClock: 2.10, BoostClock: 3.70, L3Cache: 33, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
	"Platinum 8164":  {Brand: "Intel", Model: "Platinum 8164", Codename: "Skylake-SP", Cores: 26, Threads: 52, BaseClock: 2.00, BoostClock: 3.70, L3Cache: 36, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
	"Platinum 8168":  {Brand: "Intel", Model: "Platinum 8168", Codename: "Skylake-SP", Cores: 24, Threads: 48, BaseClock: 2.70, BoostClock: 3.70, L3Cache: 33, MemoryType: "DDR4", TDP: 205, Socket: "LGA 3647"},
	"Platinum 8170":  {Brand: "Intel", Model: "Platinum 8170", Codename: "Skylake-SP", Cores: 26, Threads: 52, BaseClock: 2.10, BoostClock: 3.70, L3Cache: 36, MemoryType: "DDR4", TDP: 165, Socket: "LGA 3647"},
	"Platinum 8176":  {Brand: "Intel", Model: "Platinum 8176", Codename: "Skylake-SP", Cores: 28, Threads: 56, BaseClock: 2.10, BoostClock: 3.80, L3Cache: 39, MemoryType: "DDR4", TDP: 165, Socket: "LGA 3647"},
	"Platinum 8180":  {Brand: "Intel", Model: "Platinum 8180", Codename: "Skylake-SP", Cores: 28, Threads: 56, BaseClock: 2.50, BoostClock: 3.80, L3Cache: 39, MemoryType: "DDR4", TDP: 205, Socket: "LGA 3647"},

	// ═══ 2nd Gen Cascade Lake (LGA 3647, DDR4) ═══
	"Silver 4208":    {Brand: "Intel", Model: "Silver 4208", Codename: "Cascade Lake", Cores: 8, Threads: 16, BaseClock: 2.10, BoostClock: 3.20, L3Cache: 11, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Silver 4210":    {Brand: "Intel", Model: "Silver 4210", Codename: "Cascade Lake", Cores: 10, Threads: 20, BaseClock: 2.20, BoostClock: 3.20, L3Cache: 14, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Silver 4214":    {Brand: "Intel", Model: "Silver 4214", Codename: "Cascade Lake", Cores: 12, Threads: 24, BaseClock: 2.20, BoostClock: 3.20, L3Cache: 17, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Silver 4215":    {Brand: "Intel", Model: "Silver 4215", Codename: "Cascade Lake", Cores: 8, Threads: 16, BaseClock: 2.50, BoostClock: 3.50, L3Cache: 11, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Silver 4216":    {Brand: "Intel", Model: "Silver 4216", Codename: "Cascade Lake", Cores: 16, Threads: 32, BaseClock: 2.10, BoostClock: 3.20, L3Cache: 22, MemoryType: "DDR4", TDP: 100, Socket: "LGA 3647"},
	"Gold 5215":      {Brand: "Intel", Model: "Gold 5215", Codename: "Cascade Lake", Cores: 10, Threads: 20, BaseClock: 2.50, BoostClock: 3.40, L3Cache: 14, MemoryType: "DDR4", TDP: 85, Socket: "LGA 3647"},
	"Gold 5217":      {Brand: "Intel", Model: "Gold 5217", Codename: "Cascade Lake", Cores: 8, Threads: 16, BaseClock: 3.00, BoostClock: 3.70, L3Cache: 11, MemoryType: "DDR4", TDP: 115, Socket: "LGA 3647"},
	"Gold 5218":      {Brand: "Intel", Model: "Gold 5218", Codename: "Cascade Lake", Cores: 16, Threads: 32, BaseClock: 2.30, BoostClock: 3.90, L3Cache: 22, MemoryType: "DDR4", TDP: 125, Socket: "LGA 3647"},
	"Gold 5220":      {Brand: "Intel", Model: "Gold 5220", Codename: "Cascade Lake", Cores: 18, Threads: 36, BaseClock: 2.20, BoostClock: 3.90, L3Cache: 25, MemoryType: "DDR4", TDP: 125, Socket: "LGA 3647"},
	"Gold 5222":      {Brand: "Intel", Model: "Gold 5222", Codename: "Cascade Lake", Cores: 4, Threads: 8, BaseClock: 3.80, BoostClock: 3.90, L3Cache: 17, MemoryType: "DDR4", TDP: 105, Socket: "LGA 3647"},
	"Gold 6226":      {Brand: "Intel", Model: "Gold 6226", Codename: "Cascade Lake", Cores: 12, Threads: 24, BaseClock: 2.70, BoostClock: 3.70, L3Cache: 19, MemoryType: "DDR4", TDP: 125, Socket: "LGA 3647"},
	"Gold 6230":      {Brand: "Intel", Model: "Gold 6230", Codename: "Cascade Lake", Cores: 20, Threads: 40, BaseClock: 2.10, BoostClock: 3.90, L3Cache: 28, MemoryType: "DDR4", TDP: 125, Socket: "LGA 3647"},
	"Gold 6238":      {Brand: "Intel", Model: "Gold 6238", Codename: "Cascade Lake", Cores: 22, Threads: 44, BaseClock: 2.10, BoostClock: 3.70, L3Cache: 30, MemoryType: "DDR4", TDP: 140, Socket: "LGA 3647"},
	"Gold 6240":      {Brand: "Intel", Model: "Gold 6240", Codename: "Cascade Lake", Cores: 18, Threads: 36, BaseClock: 2.60, BoostClock: 3.90, L3Cache: 25, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
	"Gold 6242":      {Brand: "Intel", Model: "Gold 6242", Codename: "Cascade Lake", Cores: 16, Threads: 32, BaseClock: 2.80, BoostClock: 3.90, L3Cache: 22, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
	"Gold 6248":      {Brand: "Intel", Model: "Gold 6248", Codename: "Cascade Lake", Cores: 20, Threads: 40, BaseClock: 2.50, BoostClock: 3.90, L3Cache: 28, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
	"Gold 6252":      {Brand: "Intel", Model: "Gold 6252", Codename: "Cascade Lake", Cores: 24, Threads: 48, BaseClock: 2.10, BoostClock: 3.70, L3Cache: 36, MemoryType: "DDR4", TDP: 150, Socket: "LGA 3647"},
	"Gold 6254":      {Brand: "Intel", Model: "Gold 6254", Codename: "Cascade Lake", Cores: 18, Threads: 36, BaseClock: 3.10, BoostClock: 4.00, L3Cache: 25, MemoryType: "DDR4", TDP: 200, Socket: "LGA 3647"},
	"Platinum 8253":  {Brand: "Intel", Model: "Platinum 8253", Codename: "Cascade Lake", Cores: 16, Threads: 32, BaseClock: 2.20, BoostClock: 3.00, L3Cache: 22, MemoryType: "DDR4", TDP: 125, Socket: "LGA 3647"},
	"Platinum 8256":  {Brand: "Intel", Model: "Platinum 8256", Codename: "Cascade Lake", Cores: 4, Threads: 8, BaseClock: 3.80, BoostClock: 3.90, L3Cache: 17, MemoryType: "DDR4", TDP: 105, Socket: "LGA 3647"},
	"Platinum 8260":  {Brand: "Intel", Model: "Platinum 8260", Codename: "Cascade Lake", Cores: 24, Threads: 48, BaseClock: 2.40, BoostClock: 3.90, L3Cache: 36, MemoryType: "DDR4", TDP: 165, Socket: "LGA 3647"},
	"Platinum 8268":  {Brand: "Intel", Model: "Platinum 8268", Codename: "Cascade Lake", Cores: 24, Threads: 48, BaseClock: 2.90, BoostClock: 3.90, L3Cache: 36, MemoryType: "DDR4", TDP: 205, Socket: "LGA 3647"},
	"Platinum 8270":  {Brand: "Intel", Model: "Platinum 8270", Codename: "Cascade Lake", Cores: 26, Threads: 52, BaseClock: 2.70, BoostClock: 4.00, L3Cache: 36, MemoryType: "DDR4", TDP: 205, Socket: "LGA 3647"},
	"Platinum 8276":  {Brand: "Intel", Model: "Platinum 8276", Codename: "Cascade Lake", Cores: 28, Threads: 56, BaseClock: 2.20, BoostClock: 4.00, L3Cache: 39, MemoryType: "DDR4", TDP: 165, Socket: "LGA 3647"},
	"Platinum 8280":  {Brand: "Intel", Model: "Platinum 8280", Codename: "Cascade Lake", Cores: 28, Threads: 56, BaseClock: 2.70, BoostClock: 4.00, L3Cache: 39, MemoryType: "DDR4", TDP: 205, Socket: "LGA 3647"},

	// ═══ 3rd Gen Ice Lake-SP (LGA 4189, DDR4) ═══
	"Silver 4309Y":   {Brand: "Intel", Model: "Silver 4309Y", Codename: "Ice Lake-SP", Cores: 8, Threads: 16, BaseClock: 2.80, BoostClock: 3.60, L3Cache: 12, MemoryType: "DDR4", TDP: 105, Socket: "LGA 4189"},
	"Silver 4310":    {Brand: "Intel", Model: "Silver 4310", Codename: "Ice Lake-SP", Cores: 12, Threads: 24, BaseClock: 2.10, BoostClock: 3.30, L3Cache: 18, MemoryType: "DDR4", TDP: 120, Socket: "LGA 4189"},
	"Silver 4314":    {Brand: "Intel", Model: "Silver 4314", Codename: "Ice Lake-SP", Cores: 16, Threads: 32, BaseClock: 2.40, BoostClock: 3.40, L3Cache: 24, MemoryType: "DDR4", TDP: 135, Socket: "LGA 4189"},
	"Silver 4316":    {Brand: "Intel", Model: "Silver 4316", Codename: "Ice Lake-SP", Cores: 20, Threads: 40, BaseClock: 2.30, BoostClock: 3.40, L3Cache: 30, MemoryType: "DDR4", TDP: 150, Socket: "LGA 4189"},
	"Gold 5315Y":     {Brand: "Intel", Model: "Gold 5315Y", Codename: "Ice Lake-SP", Cores: 8, Threads: 16, BaseClock: 3.20, BoostClock: 3.60, L3Cache: 12, MemoryType: "DDR4", TDP: 140, Socket: "LGA 4189"},
	"Gold 5317":      {Brand: "Intel", Model: "Gold 5317", Codename: "Ice Lake-SP", Cores: 12, Threads: 24, BaseClock: 3.00, BoostClock: 3.60, L3Cache: 18, MemoryType: "DDR4", TDP: 150, Socket: "LGA 4189"},
	"Gold 5318N":     {Brand: "Intel", Model: "Gold 5318N", Codename: "Ice Lake-SP", Cores: 24, Threads: 48, BaseClock: 2.10, BoostClock: 3.40, L3Cache: 36, MemoryType: "DDR4", TDP: 150, Socket: "LGA 4189"},
	"Gold 5318Y":     {Brand: "Intel", Model: "Gold 5318Y", Codename: "Ice Lake-SP", Cores: 24, Threads: 48, BaseClock: 2.10, BoostClock: 3.40, L3Cache: 36, MemoryType: "DDR4", TDP: 165, Socket: "LGA 4189"},
	"Gold 5320":      {Brand: "Intel", Model: "Gold 5320", Codename: "Ice Lake-SP", Cores: 26, Threads: 52, BaseClock: 2.20, BoostClock: 3.40, L3Cache: 39, MemoryType: "DDR4", TDP: 185, Socket: "LGA 4189"},
	"Gold 6326":      {Brand: "Intel", Model: "Gold 6326", Codename: "Ice Lake-SP", Cores: 16, Threads: 32, BaseClock: 2.90, BoostClock: 3.50, L3Cache: 24, MemoryType: "DDR4", TDP: 185, Socket: "LGA 4189"},
	"Gold 6330":      {Brand: "Intel", Model: "Gold 6330", Codename: "Ice Lake-SP", Cores: 28, Threads: 56, BaseClock: 2.00, BoostClock: 3.10, L3Cache: 42, MemoryType: "DDR4", TDP: 205, Socket: "LGA 4189"},
	"Gold 6334":      {Brand: "Intel", Model: "Gold 6334", Codename: "Ice Lake-SP", Cores: 8, Threads: 16, BaseClock: 3.60, BoostClock: 3.70, L3Cache: 18, MemoryType: "DDR4", TDP: 165, Socket: "LGA 4189"},
	"Gold 6338":      {Brand: "Intel", Model: "Gold 6338", Codename: "Ice Lake-SP", Cores: 32, Threads: 64, BaseClock: 2.00, BoostClock: 3.20, L3Cache: 48, MemoryType: "DDR4", TDP: 205, Socket: "LGA 4189"},
	"Gold 6342":      {Brand: "Intel", Model: "Gold 6342", Codename: "Ice Lake-SP", Cores: 24, Threads: 48, BaseClock: 2.80, BoostClock: 3.50, L3Cache: 36, MemoryType: "DDR4", TDP: 230, Socket: "LGA 4189"},
	"Gold 6346":      {Brand: "Intel", Model: "Gold 6346", Codename: "Ice Lake-SP", Cores: 16, Threads: 32, BaseClock: 3.10, BoostClock: 3.60, L3Cache: 36, MemoryType: "DDR4", TDP: 205, Socket: "LGA 4189"},
	"Gold 6348":      {Brand: "Intel", Model: "Gold 6348", Codename: "Ice Lake-SP", Cores: 28, Threads: 56, BaseClock: 2.60, BoostClock: 3.50, L3Cache: 42, MemoryType: "DDR4", TDP: 235, Socket: "LGA 4189"},
	"Gold 6354":      {Brand: "Intel", Model: "Gold 6354", Codename: "Ice Lake-SP", Cores: 36, Threads: 72, BaseClock: 3.00, BoostClock: 3.60, L3Cache: 54, MemoryType: "DDR4", TDP: 205, Socket: "LGA 4189"},
	"Platinum 8351N": {Brand: "Intel", Model: "Platinum 8351N", Codename: "Ice Lake-SP", Cores: 36, Threads: 72, BaseClock: 2.40, BoostClock: 3.50, L3Cache: 54, MemoryType: "DDR4", TDP: 225, Socket: "LGA 4189"},
	"Platinum 8352Y": {Brand: "Intel", Model: "Platinum 8352Y", Codename: "Ice Lake-SP", Cores: 32, Threads: 64, BaseClock: 2.20, BoostClock: 3.40, L3Cache: 48, MemoryType: "DDR4", TDP: 205, Socket: "LGA 4189"},
	"Platinum 8358":  {Brand: "Intel", Model: "Platinum 8358", Codename: "Ice Lake-SP", Cores: 32, Threads: 64, BaseClock: 2.60, BoostClock: 3.40, L3Cache: 48, MemoryType: "DDR4", TDP: 250, Socket: "LGA 4189"},
	"Platinum 8360Y": {Brand: "Intel", Model: "Platinum 8360Y", Codename: "Ice Lake-SP", Cores: 36, Threads: 72, BaseClock: 2.40, BoostClock: 3.50, L3Cache: 54, MemoryType: "DDR4", TDP: 250, Socket: "LGA 4189"},
	"Platinum 8368":  {Brand: "Intel", Model: "Platinum 8368", Codename: "Ice Lake-SP", Cores: 38, Threads: 76, BaseClock: 2.40, BoostClock: 3.40, L3Cache: 57, MemoryType: "DDR4", TDP: 270, Socket: "LGA 4189"},
	"Platinum 8380":  {Brand: "Intel", Model: "Platinum 8380", Codename: "Ice Lake-SP", Cores: 40, Threads: 80, BaseClock: 2.30, BoostClock: 3.40, L3Cache: 60, MemoryType: "DDR4", TDP: 270, Socket: "LGA 4189"},

	// ═══ 4th Gen Sapphire Rapids (LGA 4677, DDR5) ═══
	"Silver 4410Y":   {Brand: "Intel", Model: "Silver 4410Y", Codename: "Sapphire Rapids", Cores: 12, Threads: 24, BaseClock: 2.00, BoostClock: 3.90, L3Cache: 30, MemoryType: "DDR5", TDP: 150, Socket: "LGA 4677"},
	"Silver 4416+":   {Brand: "Intel", Model: "Silver 4416+", Codename: "Sapphire Rapids", Cores: 20, Threads: 40, BaseClock: 2.00, BoostClock: 3.90, L3Cache: 38, MemoryType: "DDR5", TDP: 165, Socket: "LGA 4677"},
	"Gold 5411N":     {Brand: "Intel", Model: "Gold 5411N", Codename: "Sapphire Rapids", Cores: 24, Threads: 48, BaseClock: 1.90, BoostClock: 3.90, L3Cache: 45, MemoryType: "DDR5", TDP: 165, Socket: "LGA 4677"},
	"Gold 5415+":     {Brand: "Intel", Model: "Gold 5415+", Codename: "Sapphire Rapids", Cores: 8, Threads: 16, BaseClock: 2.90, BoostClock: 4.10, L3Cache: 23, MemoryType: "DDR5", TDP: 150, Socket: "LGA 4677"},
	"Gold 5416S":     {Brand: "Intel", Model: "Gold 5416S", Codename: "Sapphire Rapids", Cores: 16, Threads: 32, BaseClock: 2.00, BoostClock: 4.00, L3Cache: 30, MemoryType: "DDR5", TDP: 150, Socket: "LGA 4677"},
	"Gold 5418Y":     {Brand: "Intel", Model: "Gold 5418Y", Codename: "Sapphire Rapids", Cores: 24, Threads: 48, BaseClock: 2.00, BoostClock: 3.80, L3Cache: 45, MemoryType: "DDR5", TDP: 185, Socket: "LGA 4677"},
	"Gold 6416H":     {Brand: "Intel", Model: "Gold 6416H", Codename: "Sapphire Rapids", Cores: 18, Threads: 36, BaseClock: 2.20, BoostClock: 4.20, L3Cache: 45, MemoryType: "DDR5", TDP: 165, Socket: "LGA 4677"},
	"Gold 6418H":     {Brand: "Intel", Model: "Gold 6418H", Codename: "Sapphire Rapids", Cores: 24, Threads: 48, BaseClock: 2.10, BoostClock: 4.00, L3Cache: 60, MemoryType: "DDR5", TDP: 185, Socket: "LGA 4677"},
	"Gold 6426Y":     {Brand: "Intel", Model: "Gold 6426Y", Codename: "Sapphire Rapids", Cores: 16, Threads: 32, BaseClock: 2.50, BoostClock: 4.10, L3Cache: 38, MemoryType: "DDR5", TDP: 185, Socket: "LGA 4677"},
	"Gold 6430":      {Brand: "Intel", Model: "Gold 6430", Codename: "Sapphire Rapids", Cores: 32, Threads: 64, BaseClock: 2.10, BoostClock: 3.40, L3Cache: 60, MemoryType: "DDR5", TDP: 270, Socket: "LGA 4677"},
	"Gold 6438Y+":    {Brand: "Intel", Model: "Gold 6438Y+", Codename: "Sapphire Rapids", Cores: 32, Threads: 64, BaseClock: 2.00, BoostClock: 4.00, L3Cache: 60, MemoryType: "DDR5", TDP: 205, Socket: "LGA 4677"},
	"Gold 6442Y":     {Brand: "Intel", Model: "Gold 6442Y", Codename: "Sapphire Rapids", Cores: 24, Threads: 48, BaseClock: 2.60, BoostClock: 4.00, L3Cache: 60, MemoryType: "DDR5", TDP: 225, Socket: "LGA 4677"},
	"Gold 6444Y":     {Brand: "Intel", Model: "Gold 6444Y", Codename: "Sapphire Rapids", Cores: 16, Threads: 32, BaseClock: 3.60, BoostClock: 4.00, L3Cache: 45, MemoryType: "DDR5", TDP: 270, Socket: "LGA 4677"},
	"Gold 6448Y":     {Brand: "Intel", Model: "Gold 6448Y", Codename: "Sapphire Rapids", Cores: 32, Threads: 64, BaseClock: 2.10, BoostClock: 4.10, L3Cache: 60, MemoryType: "DDR5", TDP: 225, Socket: "LGA 4677"},
	"Gold 6448H":     {Brand: "Intel", Model: "Gold 6448H", Codename: "Sapphire Rapids", Cores: 32, Threads: 64, BaseClock: 2.40, BoostClock: 4.10, L3Cache: 60, MemoryType: "DDR5", TDP: 250, Socket: "LGA 4677"},
	"Platinum 8444H": {Brand: "Intel", Model: "Platinum 8444H", Codename: "Sapphire Rapids", Cores: 16, Threads: 32, BaseClock: 2.90, BoostClock: 4.00, L3Cache: 45, MemoryType: "DDR5", TDP: 270, Socket: "LGA 4677"},
	"Platinum 8450H": {Brand: "Intel", Model: "Platinum 8450H", Codename: "Sapphire Rapids", Cores: 28, Threads: 56, BaseClock: 2.00, BoostClock: 3.50, L3Cache: 75, MemoryType: "DDR5", TDP: 250, Socket: "LGA 4677"},
	"Platinum 8452Y": {Brand: "Intel", Model: "Platinum 8452Y", Codename: "Sapphire Rapids", Cores: 36, Threads: 72, BaseClock: 2.00, BoostClock: 3.20, L3Cache: 68, MemoryType: "DDR5", TDP: 300, Socket: "LGA 4677"},
	"Platinum 8454H": {Brand: "Intel", Model: "Platinum 8454H", Codename: "Sapphire Rapids", Cores: 32, Threads: 64, BaseClock: 2.10, BoostClock: 3.40, L3Cache: 83, MemoryType: "DDR5", TDP: 270, Socket: "LGA 4677"},
	"Platinum 8460Y+": {Brand: "Intel", Model: "Platinum 8460Y+", Codename: "Sapphire Rapids", Cores: 40, Threads: 80, BaseClock: 2.00, BoostClock: 3.70, L3Cache: 105, MemoryType: "DDR5", TDP: 300, Socket: "LGA 4677"},
	"Platinum 8462Y+": {Brand: "Intel", Model: "Platinum 8462Y+", Codename: "Sapphire Rapids", Cores: 32, Threads: 64, BaseClock: 2.80, BoostClock: 4.10, L3Cache: 60, MemoryType: "DDR5", TDP: 300, Socket: "LGA 4677"},
	"Platinum 8468":  {Brand: "Intel", Model: "Platinum 8468", Codename: "Sapphire Rapids", Cores: 48, Threads: 96, BaseClock: 2.10, BoostClock: 3.80, L3Cache: 105, MemoryType: "DDR5", TDP: 350, Socket: "LGA 4677"},
	"Platinum 8470":  {Brand: "Intel", Model: "Platinum 8470", Codename: "Sapphire Rapids", Cores: 52, Threads: 104, BaseClock: 2.00, BoostClock: 3.80, L3Cache: 105, MemoryType: "DDR5", TDP: 350, Socket: "LGA 4677"},
	"Platinum 8480+": {Brand: "Intel", Model: "Platinum 8480+", Codename: "Sapphire Rapids", Cores: 56, Threads: 112, BaseClock: 2.00, BoostClock: 3.80, L3Cache: 105, MemoryType: "DDR5", TDP: 350, Socket: "LGA 4677"},
	"Platinum 8490H": {Brand: "Intel", Model: "Platinum 8490H", Codename: "Sapphire Rapids", Cores: 60, Threads: 120, BaseClock: 1.90, BoostClock: 3.50, L3Cache: 113, MemoryType: "DDR5", TDP: 350, Socket: "LGA 4677"},

	// ═══ OEM/Cloud Variants ═══
	"Platinum 8124M":  {Brand: "Intel", Model: "Platinum 8124M", Codename: "Skylake-SP", Cores: 18, Threads: 36, BaseClock: 3.00, BoostClock: 3.50, L3Cache: 25, MemoryType: "DDR4", TDP: 240, Socket: "LGA 3647"},
	"Platinum 8151":   {Brand: "Intel", Model: "Platinum 8151", Codename: "Skylake-SP", Cores: 18, Threads: 36, BaseClock: 3.40, BoostClock: 3.60, L3Cache: 25, MemoryType: "DDR4", TDP: 225, Socket: "LGA 3647"},
	"Platinum 8171M":  {Brand: "Intel", Model: "Platinum 8171M", Codename: "Skylake-SP", Cores: 26, Threads: 52, BaseClock: 2.10, BoostClock: 3.80, L3Cache: 36, MemoryType: "DDR4", TDP: 165, Socket: "LGA 3647"},
	"Platinum 8175M":  {Brand: "Intel", Model: "Platinum 8175M", Codename: "Skylake-SP", Cores: 24, Threads: 48, BaseClock: 2.50, BoostClock: 3.80, L3Cache: 33, MemoryType: "DDR4", TDP: 240, Socket: "LGA 3647"},
	"Platinum 8259CL": {Brand: "Intel", Model: "Platinum 8259CL", Codename: "Cascade Lake", Cores: 24, Threads: 48, BaseClock: 2.50, BoostClock: 3.90, L3Cache: 36, MemoryType: "DDR4", TDP: 210, Socket: "LGA 3647"},
	"Platinum 8275CL": {Brand: "Intel", Model: "Platinum 8275CL", Codename: "Cascade Lake", Cores: 24, Threads: 48, BaseClock: 3.00, BoostClock: 3.90, L3Cache: 36, MemoryType: "DDR4", TDP: 240, Socket: "LGA 3647"},
	"Platinum 8272CL": {Brand: "Intel", Model: "Platinum 8272CL", Codename: "Cascade Lake", Cores: 26, Threads: 52, BaseClock: 2.60, BoostClock: 3.40, L3Cache: 36, MemoryType: "DDR4", TDP: 195, Socket: "LGA 3647"},
	"Platinum 8370C":  {Brand: "Intel", Model: "Platinum 8370C", Codename: "Ice Lake-SP", Cores: 32, Threads: 64, BaseClock: 2.80, BoostClock: 3.50, L3Cache: 48, MemoryType: "DDR4", TDP: 270, Socket: "LGA 4189"},
	"Platinum 8375C":  {Brand: "Intel", Model: "Platinum 8375C", Codename: "Ice Lake-SP", Cores: 32, Threads: 64, BaseClock: 2.90, BoostClock: 3.50, L3Cache: 54, MemoryType: "DDR4", TDP: 300, Socket: "LGA 4189"},
	"Platinum 8488C":  {Brand: "Intel", Model: "Platinum 8488C", Codename: "Sapphire Rapids", Cores: 48, Threads: 96, BaseClock: 2.40, BoostClock: 3.80, L3Cache: 105, MemoryType: "DDR5", TDP: 350, Socket: "LGA 4677"},
	"Platinum 8537C":  {Brand: "Intel", Model: "Platinum 8537C", Codename: "Emerald Rapids", Cores: 48, Threads: 96, BaseClock: 2.50, BoostClock: 3.90, L3Cache: 98, MemoryType: "DDR5", TDP: 300, Socket: "LGA 4677"},
}
