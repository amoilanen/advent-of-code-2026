package day03

import (
	"slices"
	"strings"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

// forestMap joins the rows of a map into an input, one row per line, so that
// tests can lay maps out the way they look in the puzzle description.
func forestMap(rows ...string) string {
	return strings.Join(rows, "\n") + "\n"
}

func mustParse(tb testing.TB, input string) Forest {
	tb.Helper()
	forest, err := Parse(input)
	aoctest.CheckErr(tb, err, nil)
	return forest
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Forest
		wantErr error
	}{
		{
			name: "trees and ground",
			input: forestMap(
				"#..",
				".##",
			),
			want: Forest{
				{true, false, false},
				{false, true, true},
			},
		},
		{
			name:  "windows line endings",
			input: "#.\r\n..\r\n",
			want: Forest{
				{true, false},
				{false, false},
			},
		},
		{
			name:  "empty map",
			input: "",
			want:  Forest{},
		},
		{
			name: "unknown tile",
			input: forestMap(
				"#.",
				".x",
			),
			wantErr: errUnknownTile,
		},
		{
			name: "rows of different lengths",
			input: forestMap(
				"#.",
				"#",
			),
			wantErr: errRaggedMap,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
			if !slices.EqualFunc(got, tt.want, slices.Equal) {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "empty map",
			input: "",
			want:  0,
		},
		{
			name: "no trees",
			input: forestMap(
				"..",
				"..",
			),
			want: 0,
		},
		{
			name: "single tree",
			input: forestMap(
				"#",
			),
			want: 0,
		},
		{
			name: "three corners only",
			input: forestMap(
				"##",
				".#",
			),
			want: 0,
		},
		{
			name: "rectangle is not a square",
			input: forestMap(
				"#.#",
				"#.#",
			),
			want: 0,
		},
		{
			name: "smallest square",
			input: forestMap(
				"##",
				"##",
			),
			want: 1,
		},
		{
			name: "square in the corners",
			input: forestMap(
				"#...#",
				".....",
				".....",
				".....",
				"#...#",
			),
			want: 1,
		},
		{
			name: "square off the edges",
			input: forestMap(
				".#..#",
				".....",
				".....",
				".#..#",
				".....",
			),
			want: 1,
		},
		{
			name: "small square inside",
			input: forestMap(
				".....",
				".....",
				".##..",
				".##..",
				".....",
			),
			want: 1,
		},
		{
			name: "square among other trees",
			input: forestMap(
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			),
			want: 1,
		},
		{
			name: "nested squares",
			input: forestMap(
				"#..#",
				".##.",
				".##.",
				"#..#",
			),
			want: 2,
		},
		{
			name: "squares sharing a corner",
			input: forestMap(
				"#...#",
				".....",
				"..#.#",
				".....",
				"#.#.#",
			),
			want: 2,
		},
		{
			name: "overlapping squares",
			input: forestMap(
				"#...#..",
				".......",
				"..#...#",
				".......",
				"#...#..",
				".......",
				"..#...#",
			),
			want: 2,
		},
		{
			name: "squares sharing an edge",
			input: forestMap(
				".##..",
				".##.#",
				".....",
				"#.##.",
				"..##.",
			),
			want: 2,
		},
		{
			name: "wide map",
			input: forestMap(
				"#.#.#.#",
				"#.#.#.#",
			),
			want: 0,
		},
		{
			name: "tall map",
			input: forestMap(
				"##",
				"..",
				"##",
				"##",
			),
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part1(mustParse(t, tt.input)); got != tt.want {
				t.Errorf("Part1(%q) = %d, want %d", tt.input, got, tt.want)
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
		{name: "part 1 example: four small squares and one large", part: day.Part1, input: aoctest.Example(t, 3, 1), want: 5},
		{name: "part 1 example: full map", part: day.Part1, input: aoctest.Example(t, 3, 2), want: 30},
		{name: "part 1", part: day.Part1, input: aoctest.Input(t, 3), want: 387},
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
	if day.Number != 3 {
		t.Errorf("Number = %d, want 3", day.Number)
	}
	tests := []struct {
		name    string
		part    puzzle.Part
		input   string
		wantErr error
	}{
		{name: "part 1: unknown tile", part: day.Part1, input: forestMap("#?"), wantErr: errUnknownTile},
		{name: "part 1: rows of different lengths", part: day.Part1, input: forestMap("##", "#"), wantErr: errRaggedMap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	forest := mustParse(b, aoctest.Input(b, 3))
	for b.Loop() {
		Part1(forest)
	}
}
