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
