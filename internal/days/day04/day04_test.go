package day04

import (
	"slices"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []Barcode
		wantErr error
	}{
		{
			name:  "all colors and illegible ones",
			input: "roygbv\n?r?\n",
			want:  []Barcode{"roygbv", "?r?"},
		},
		{
			name:  "windows line endings",
			input: "rg\r\n??\r\n",
			want:  []Barcode{"rg", "??"},
		},
		{
			name:  "no trailing newline",
			input: "b",
			want:  []Barcode{"b"},
		},
		{
			name:  "empty input",
			input: "",
			want:  []Barcode{},
		},
		{
			name:    "unknown color",
			input:   "rg\nrx\n",
			wantErr: errUnknownColor,
		},
		{
			name:    "upper case color",
			input:   "R\n",
			wantErr: errUnknownColor,
		},
		{
			name:    "empty barcode",
			input:   "rg\n\nb\n",
			wantErr: errEmptyBarcode,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Parse(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestMinInstructions(t *testing.T) {
	tests := []struct {
		name    string
		barcode Barcode
		want    int
	}{
		{name: "single color", barcode: "r", want: 1},
		{name: "single illegible color", barcode: "?", want: 1},
		{name: "fully illegible", barcode: "???", want: 1},
		{name: "one repeated color", barcode: "bbbb", want: 1},
		{name: "one known color among illegible", barcode: "??b?????", want: 1},
		{name: "no repetition", barcode: "rgb", want: 3},
		{name: "two different colors", barcode: "rg", want: 2},
		{name: "whole cycles", barcode: "rgbrgb", want: 3},
		{name: "cut off cycle", barcode: "rgbrgbrgbr", want: 3},
		{name: "illegible color reused from the cycle", barcode: "?rv", want: 2},
		{name: "illegible color at the end", barcode: "rg?", want: 2},
		{name: "conflict beyond an illegible color", barcode: "r?g?b", want: 3},
		{name: "conflict skips an illegible color in between", barcode: "r???g", want: 3},
		{name: "illegible colors force a longer cycle", barcode: "o??v???y", want: 5},
		{name: "cycle with repeated color", barcode: "??bg?v??", want: 4},
		{name: "only the last color differs", barcode: "rrrrg", want: 5},
		{name: "fits fewer instructions but not more", barcode: "rgrgr", want: 2},
		{name: "conflict only at a multiple of the count", barcode: "r?????g?", want: 4},
		{name: "joined example", barcode: "rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r", want: 16},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.barcode.minInstructions(); got != tt.want {
				t.Errorf("%q.minInstructions() = %d, want %d", tt.barcode, got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name     string
		barcodes []Barcode
		want     int
	}{
		{name: "no barcodes", barcodes: nil, want: 0},
		{name: "single barcode", barcodes: []Barcode{"rgbrgbrgbr"}, want: 3},
		{name: "sum over barcodes", barcodes: []Barcode{"rgbrgbrgbr", "?rv", "???"}, want: 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part1(tt.barcodes); got != tt.want {
				t.Errorf("Part1(%q) = %d, want %d", tt.barcodes, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name     string
		barcodes []Barcode
		want     int
	}{
		{name: "no barcodes", barcodes: nil, want: 0},
		{name: "single barcode", barcodes: []Barcode{"rgbrgbrgbr"}, want: 3},
		{name: "cycle across lines", barcodes: []Barcode{"rgb", "rg", "brg"}, want: 3},
		{name: "lines that fit alone conflict when joined", barcodes: []Barcode{"rr", "gg"}, want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part2(tt.barcodes); got != tt.want {
				t.Errorf("Part2(%q) = %d, want %d", tt.barcodes, got, tt.want)
			}
		})
	}
}

func TestAnswers(t *testing.T) {
	day := Puzzle()
	tests := []struct {
		name  string
		part  puzzle.Part
		input string
		want  int
	}{
		{name: "part 1 example", part: day.Part1, input: aoctest.Example(t, 4, 1), want: 16},
		{name: "part 1", part: day.Part1, input: aoctest.Input(t, 4), want: 8148},
		{name: "part 2 example", part: day.Part2, input: aoctest.Example(t, 4, 2), want: 16},
		{name: "part 2", part: day.Part2, input: aoctest.Input(t, 4), want: 1705},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, nil)
			if got != tt.want {
				t.Errorf("answer = %v, want %d", got, tt.want)
			}
		})
	}
}

func TestPuzzle(t *testing.T) {
	day := Puzzle()
	if day.Number != 4 {
		t.Errorf("Number = %d, want 4", day.Number)
	}
	tests := []struct {
		name    string
		part    puzzle.Part
		input   string
		wantErr error
	}{
		{name: "part 1: unknown color", part: day.Part1, input: "rx\n", wantErr: errUnknownColor},
		{name: "part 1: empty barcode", part: day.Part1, input: "r\n\ng\n", wantErr: errEmptyBarcode},
		{name: "part 2: unknown color", part: day.Part2, input: "rx\n", wantErr: errUnknownColor},
		{name: "part 2: empty barcode", part: day.Part2, input: "r\n\ng\n", wantErr: errEmptyBarcode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
		})
	}
}

func BenchmarkParts(b *testing.B) {
	barcodes, err := Parse(aoctest.Input(b, 4))
	aoctest.CheckErr(b, err, nil)
	parts := []struct {
		name string
		part func([]Barcode) int
	}{
		{name: "part 1", part: Part1},
		{name: "part 2", part: Part2},
	}
	for _, p := range parts {
		b.Run(p.name, func(b *testing.B) {
			for b.Loop() {
				p.part(barcodes)
			}
		})
	}
}
