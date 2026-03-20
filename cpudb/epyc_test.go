package cpudb

import (
	"testing"
)

func TestLookup(t *testing.T) {
	tests := []struct {
		name      string
		model     string
		wantFound bool
		wantCores int
		wantGen   string
	}{
		{"naples 7551", "7551", true, 32, "Naples"},
		{"rome 7742", "7742", true, 64, "Rome"},
		{"milan 7713", "7713", true, 64, "Milan"},
		{"milan F3 variant", "73F3", true, 16, "Milan"},
		{"milan X variant", "7573X", true, 32, "Milan"},
		{"genoa 9654", "9654", true, 96, "Genoa"},
		{"bergamo 9754", "9754", true, 128, "Bergamo"},
		{"rome P suffix", "7232P", true, 8, "Rome"},
		{"unknown model", "9999", false, 0, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cpu, found := Lookup(tt.model)
			if found != tt.wantFound {
				t.Errorf("Lookup(%q) found = %v, want %v", tt.model, found, tt.wantFound)
			}
			if found {
				if cpu.Cores != tt.wantCores {
					t.Errorf("Lookup(%q) cores = %d, want %d", tt.model, cpu.Cores, tt.wantCores)
				}
				if cpu.Codename != tt.wantGen {
					t.Errorf("Lookup(%q) codename = %q, want %q", tt.model, cpu.Codename, tt.wantGen)
				}
				if cpu.Brand != "AMD" {
					t.Errorf("Lookup(%q) brand = %q, want AMD", tt.model, cpu.Brand)
				}
			}
			if cpu.Model != tt.model {
				t.Errorf("Lookup(%q) model = %q, want %q", tt.model, cpu.Model, tt.model)
			}
		})
	}
}

func TestLookupFieldsComplete(t *testing.T) {
	cpu, found := Lookup("7742")
	if !found {
		t.Fatal("expected 7742 to be found")
	}

	if cpu.Brand == "" {
		t.Error("Brand should not be empty")
	}
	if cpu.Model == "" {
		t.Error("Model should not be empty")
	}
	if cpu.Codename == "" {
		t.Error("Codename should not be empty")
	}
	if cpu.Cores == 0 {
		t.Error("Cores should not be 0")
	}
	if cpu.Threads == 0 {
		t.Error("Threads should not be 0")
	}
	if cpu.BaseClock == 0 {
		t.Error("BaseClock should not be 0")
	}
	if cpu.BoostClock == 0 {
		t.Error("BoostClock should not be 0")
	}
	if cpu.L3Cache == 0 {
		t.Error("L3Cache should not be 0")
	}
	if cpu.MemoryType == "" {
		t.Error("MemoryType should not be empty")
	}
	if cpu.TDP == 0 {
		t.Error("TDP should not be 0")
	}
	if cpu.Socket == "" {
		t.Error("Socket should not be empty")
	}
}

func TestAllModels(t *testing.T) {
	models := AllModels()
	if len(models) == 0 {
		t.Fatal("AllModels() returned empty slice")
	}
	// We should have at least models from all 4 generations plus OEM
	if len(models) < 60 {
		t.Errorf("AllModels() returned %d models, expected at least 60", len(models))
	}
}

func TestLookupUnknownHasBrand(t *testing.T) {
	cpu, found := Lookup("9999")
	if found {
		t.Error("expected 9999 to not be found")
	}
	if cpu.Brand != "AMD" {
		t.Errorf("unknown EPYC should have Brand=AMD, got %q", cpu.Brand)
	}
}

func TestLookupOEMModels(t *testing.T) {
	oem := []struct {
		model string
		gen   string
		cores int
	}{
		{"7B12", "Rome", 64},
		{"7C13", "Milan", 64},
		{"7D12", "Rome", 32},
		{"7F32", "Rome", 8},
		{"7F52", "Rome", 16},
		{"7F72", "Rome", 24},
		{"7K62", "Rome", 48},
		{"7R32", "Rome", 48},
		{"7V12", "Rome", 64},
		{"7371", "Rome", 16},
		{"7351P", "Naples", 16},
		{"7401P", "Naples", 24},
		{"7551P", "Naples", 32},
		{"7302P", "Rome", 16},
		{"7402P", "Rome", 24},
		{"7502P", "Rome", 32},
		{"7702P", "Rome", 64},
	}

	for _, tt := range oem {
		t.Run(tt.model, func(t *testing.T) {
			cpu, found := Lookup(tt.model)
			if !found {
				t.Fatalf("Lookup(%q) not found", tt.model)
			}
			if cpu.Codename != tt.gen {
				t.Errorf("Lookup(%q) codename = %q, want %q", tt.model, cpu.Codename, tt.gen)
			}
			if cpu.Cores != tt.cores {
				t.Errorf("Lookup(%q) cores = %d, want %d", tt.model, cpu.Cores, tt.cores)
			}
		})
	}
}
