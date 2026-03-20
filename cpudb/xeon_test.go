package cpudb

import (
	"testing"
)

func TestLookupXeon(t *testing.T) {
	tests := []struct {
		name      string
		model     string
		wantFound bool
		wantCores int
		wantGen   string
	}{
		// Skylake-SP
		{"skylake bronze", "Bronze 3104", true, 6, "Skylake-SP"},
		{"skylake silver", "Silver 4110", true, 8, "Skylake-SP"},
		{"skylake gold 5xxx", "Gold 5122", true, 4, "Skylake-SP"},
		{"skylake gold 6xxx", "Gold 6148", true, 20, "Skylake-SP"},
		{"skylake platinum", "Platinum 8180", true, 28, "Skylake-SP"},

		// Cascade Lake
		{"cascade silver", "Silver 4216", true, 16, "Cascade Lake"},
		{"cascade gold", "Gold 6254", true, 18, "Cascade Lake"},
		{"cascade platinum", "Platinum 8280", true, 28, "Cascade Lake"},

		// Ice Lake-SP
		{"ice silver", "Silver 4314", true, 16, "Ice Lake-SP"},
		{"ice gold", "Gold 6354", true, 36, "Ice Lake-SP"},
		{"ice platinum", "Platinum 8380", true, 40, "Ice Lake-SP"},

		// Sapphire Rapids
		{"spr silver", "Silver 4416+", true, 20, "Sapphire Rapids"},
		{"spr gold", "Gold 6448Y", true, 32, "Sapphire Rapids"},
		{"spr platinum", "Platinum 8480+", true, 56, "Sapphire Rapids"},
		{"spr top", "Platinum 8490H", true, 60, "Sapphire Rapids"},

		// OEM
		{"oem skylake", "Platinum 8171M", true, 26, "Skylake-SP"},
		{"oem cascade", "Platinum 8275CL", true, 24, "Cascade Lake"},
		{"oem ice lake", "Platinum 8375C", true, 32, "Ice Lake-SP"},
		{"oem sapphire rapids", "Platinum 8488C", true, 48, "Sapphire Rapids"},
		{"oem emerald rapids", "Platinum 8537C", true, 48, "Emerald Rapids"},

		// Unknown
		{"unknown model", "Gold 9999", false, 0, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cpu, found := LookupXeon(tt.model)
			if found != tt.wantFound {
				t.Errorf("LookupXeon(%q) found = %v, want %v", tt.model, found, tt.wantFound)
			}
			if found {
				if cpu.Cores != tt.wantCores {
					t.Errorf("LookupXeon(%q) cores = %d, want %d", tt.model, cpu.Cores, tt.wantCores)
				}
				if cpu.Codename != tt.wantGen {
					t.Errorf("LookupXeon(%q) codename = %q, want %q", tt.model, cpu.Codename, tt.wantGen)
				}
				if cpu.Brand != "Intel" {
					t.Errorf("LookupXeon(%q) brand = %q, want Intel", tt.model, cpu.Brand)
				}
			}
			if cpu.Model != tt.model {
				t.Errorf("LookupXeon(%q) model = %q, want %q", tt.model, cpu.Model, tt.model)
			}
		})
	}
}

func TestLookupXeonFieldsComplete(t *testing.T) {
	cpu, found := LookupXeon("Gold 6148")
	if !found {
		t.Fatal("expected Gold 6148 to be found")
	}

	if cpu.Brand != "Intel" {
		t.Errorf("Brand = %q, want Intel", cpu.Brand)
	}
	if cpu.Cores != 20 {
		t.Errorf("Cores = %d, want 20", cpu.Cores)
	}
	if cpu.Socket != "LGA 3647" {
		t.Errorf("Socket = %q, want LGA 3647", cpu.Socket)
	}
	if cpu.MemoryType != "DDR4" {
		t.Errorf("MemoryType = %q, want DDR4", cpu.MemoryType)
	}
}

func TestLookupXeonBronzeNoTurbo(t *testing.T) {
	cpu, found := LookupXeon("Bronze 3104")
	if !found {
		t.Fatal("expected Bronze 3104 to be found")
	}
	if cpu.BoostClock != 0 {
		t.Errorf("Bronze 3104 should have BoostClock=0, got %f", cpu.BoostClock)
	}
}

func TestAllXeonModels(t *testing.T) {
	models := AllXeonModels()
	if len(models) == 0 {
		t.Fatal("AllXeonModels() returned empty slice")
	}
	if len(models) < 100 {
		t.Errorf("AllXeonModels() returned %d models, expected at least 100", len(models))
	}
}

func TestLookupXeonUnknownHasBrand(t *testing.T) {
	cpu, found := LookupXeon("Gold 9999")
	if found {
		t.Error("expected Gold 9999 to not be found")
	}
	if cpu.Brand != "Intel" {
		t.Errorf("unknown Xeon should have Brand=Intel, got %q", cpu.Brand)
	}
}
