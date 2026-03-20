package parser

import (
	"reflect"
	"testing"
)

func TestExtractEPYCModels(t *testing.T) {
	tests := []struct {
		name string
		html string
		want []string
	}{
		{
			name: "single model in title",
			html: `<h1>AMD EPYC 7551 32-Core Processor</h1>`,
			want: []string{"7551"},
		},
		{
			name: "multiple models in variant selector",
			html: `<div class="sku-property">
				<span>EPYC 7551</span>
				<span>EPYC 7601</span>
				<span>EPYC 7742</span>
			</div>`,
			want: []string{"7551", "7601", "7742"},
		},
		{
			name: "models with suffixes",
			html: `<p>Choose: EPYC 7232P or EPYC 73F3 or EPYC 7573X or EPYC 9174F</p>`,
			want: []string{"7232P", "73F3", "7573X", "9174F"},
		},
		{
			name: "case insensitive",
			html: `<span>epyc 7742</span><span>Epyc 7702</span>`,
			want: []string{"7702", "7742"},
		},
		{
			name: "no space between EPYC and number",
			html: `<span>EPYC7551</span>`,
			want: []string{"7551"},
		},
		{
			name: "deduplication",
			html: `<h1>EPYC 7551</h1><p>The EPYC 7551 is great</p><div>EPYC 7551 specs</div>`,
			want: []string{"7551"},
		},
		{
			name: "no models found",
			html: `<html><body>Intel Xeon E5-2680 v4</body></html>`,
			want: nil,
		},
		{
			name: "empty input",
			html: "",
			want: nil,
		},
		{
			name: "mixed with other text",
			html: `<div>Server CPU AMD EPYC 9654 96 Core 2.4GHz SP5 used pull</div>
				   <div>Also available: EPYC 7763 EPYC 7713</div>`,
			want: []string{"7713", "7763", "9654"},
		},
		{
			name: "genoa models",
			html: `<option>EPYC 9334</option><option>EPYC 9654</option><option>EPYC 9754</option>`,
			want: []string{"9334", "9654", "9754"},
		},
		{
			name: "OEM models",
			html: `<span>EPYC 7B12</span><span>EPYC 7C13</span><span>EPYC 7F32</span>`,
			want: []string{"7B12", "7C13", "7F32"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractEPYCModels(tt.html)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractEPYCModels() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtractXeonModels(t *testing.T) {
	tests := []struct {
		name string
		html string
		want []string
	}{
		{
			name: "single xeon model",
			html: `<h1>Intel Xeon Gold 6148 20-Core Processor</h1>`,
			want: []string{"Gold 6148"},
		},
		{
			name: "multiple tiers",
			html: `<div>
				<span>Xeon Bronze 3104</span>
				<span>Xeon Silver 4110</span>
				<span>Xeon Gold 6148</span>
				<span>Xeon Platinum 8180</span>
			</div>`,
			want: []string{"Bronze 3104", "Gold 6148", "Platinum 8180", "Silver 4110"},
		},
		{
			name: "case insensitive",
			html: `<span>xeon gold 6148</span><span>XEON PLATINUM 8280</span>`,
			want: []string{"Gold 6148", "Platinum 8280"},
		},
		{
			name: "models with suffixes",
			html: `<p>Xeon Silver 4309Y or Xeon Gold 5318N or Xeon Platinum 8352Y</p>`,
			want: []string{"Gold 5318N", "Platinum 8352Y", "Silver 4309Y"},
		},
		{
			name: "models with plus suffix",
			html: `<p>Xeon Silver 4416+ and Xeon Platinum 8480+</p>`,
			want: []string{"Platinum 8480+", "Silver 4416+"},
		},
		{
			name: "OEM cloud models",
			html: `<span>Xeon Platinum 8275CL</span><span>Xeon Platinum 8375C</span>`,
			want: []string{"Platinum 8275CL", "Platinum 8375C"},
		},
		{
			name: "deduplication",
			html: `<h1>Xeon Gold 6148</h1><p>The Xeon Gold 6148 processor</p>`,
			want: []string{"Gold 6148"},
		},
		{
			name: "no xeon models",
			html: `<html><body>AMD EPYC 7551 processor</body></html>`,
			want: nil,
		},
		{
			name: "empty input",
			html: "",
			want: nil,
		},
		{
			name: "sapphire rapids H suffix",
			html: `<span>Xeon Gold 6448H</span><span>Xeon Platinum 8490H</span>`,
			want: []string{"Gold 6448H", "Platinum 8490H"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractXeonModels(tt.html)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractXeonModels() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtractMixedModels(t *testing.T) {
	html := `<div>
		<h1>Server CPU Sale</h1>
		<span>AMD EPYC 7742 64-Core</span>
		<span>Intel Xeon Gold 6248 20-Core</span>
		<span>AMD EPYC 9654 96-Core</span>
		<span>Intel Xeon Platinum 8380 40-Core</span>
	</div>`

	epyc := ExtractEPYCModels(html)
	xeon := ExtractXeonModels(html)

	if len(epyc) != 2 {
		t.Errorf("expected 2 EPYC models, got %d: %v", len(epyc), epyc)
	}
	if len(xeon) != 2 {
		t.Errorf("expected 2 Xeon models, got %d: %v", len(xeon), xeon)
	}
}
