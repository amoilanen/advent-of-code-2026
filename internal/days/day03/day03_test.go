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

func TestParts(t *testing.T) {
	tests := []struct {
		name  string
		part  func(Forest) int
		input string
		want  int
	}{
		{
			name:  "part 1: empty map",
			part:  Part1,
			input: "",
			want:  0,
		},
		{
			name: "part 1: no trees",
			part: Part1,
			input: forestMap(
				"..",
				"..",
			),
			want: 0,
		},
		{
			name: "part 1: single tree",
			part: Part1,
			input: forestMap(
				"#",
			),
			want: 0,
		},
		{
			name: "part 1: three corners only",
			part: Part1,
			input: forestMap(
				"##",
				".#",
			),
			want: 0,
		},
		{
			name: "part 1: rectangle is not a square",
			part: Part1,
			input: forestMap(
				"#.#",
				"#.#",
			),
			want: 0,
		},
		{
			name: "part 1: rotated square is not counted",
			part: Part1,
			input: forestMap(
				".#.",
				"#.#",
				".#.",
			),
			want: 0,
		},
		{
			name: "part 1: smallest square",
			part: Part1,
			input: forestMap(
				"##",
				"##",
			),
			want: 1,
		},
		{
			name: "part 1: square in the corners",
			part: Part1,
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
			name: "part 1: square off the edges",
			part: Part1,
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
			name: "part 1: small square inside",
			part: Part1,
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
			name: "part 1: square among other trees",
			part: Part1,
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
			name: "part 1: nested squares",
			part: Part1,
			input: forestMap(
				"#..#",
				".##.",
				".##.",
				"#..#",
			),
			want: 2,
		},
		{
			name: "part 1: squares sharing a corner",
			part: Part1,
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
			name: "part 1: overlapping squares",
			part: Part1,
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
			name: "part 1: squares sharing an edge",
			part: Part1,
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
			name: "part 1: wide map",
			part: Part1,
			input: forestMap(
				"#.#.#.#",
				"#.#.#.#",
			),
			want: 0,
		},
		{
			name: "part 1: tall map",
			part: Part1,
			input: forestMap(
				"##",
				"..",
				"##",
				"##",
			),
			want: 1,
		},
		{
			name:  "part 2: empty map",
			part:  Part2,
			input: "",
			want:  0,
		},
		{
			name: "part 2: three corners only",
			part: Part2,
			input: forestMap(
				".#.",
				"#..",
				".#.",
			),
			want: 0,
		},
		{
			name: "part 2: rhombus is not a square",
			part: Part2,
			input: forestMap(
				".#.",
				"...",
				"#.#",
				"...",
				".#.",
			),
			want: 0,
		},
		{
			name: "part 2: grid-aligned square",
			part: Part2,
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
			name: "part 2: smallest rotated square",
			part: Part2,
			input: forestMap(
				".#.",
				"#.#",
				".#.",
			),
			want: 1,
		},
		{
			name: "part 2: slightly rotated square",
			part: Part2,
			input: forestMap(
				".#...",
				"....#",
				".....",
				"#....",
				"...#.",
			),
			want: 1,
		},
		{
			name: "part 2: square rotated by 45 degrees",
			part: Part2,
			input: forestMap(
				"..#..",
				".....",
				"#...#",
				".....",
				"..#..",
			),
			want: 1,
		},
		{
			name: "part 2: square rotated the other way",
			part: Part2,
			input: forestMap(
				"....#..",
				".......",
				"#......",
				".......",
				"......#",
				".......",
				"..#....",
			),
			want: 1,
		},
		{
			name: "part 2: grid of trees",
			part: Part2,
			input: forestMap(
				"#..#..#",
				".......",
				".......",
				"#..#..#",
				".......",
				".......",
				"#..#..#",
			),
			want: 6,
		},
		{
			name: "part 2: rotated grid of trees",
			part: Part2,
			input: forestMap(
				"..#....",
				"....#..",
				".#....#",
				"...#...",
				"#....#.",
				"..#....",
				"....#..",
			),
			want: 6,
		},
		{
			name: "part 2: square among other trees",
			part: Part2,
			input: forestMap(
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#",
			),
			want: 5,
		},
		{
			name: "part 2: wide map",
			part: Part2,
			input: forestMap(
				"#.#.#.#",
				"#.#.#.#",
			),
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.part(mustParse(t, tt.input)); got != tt.want {
				t.Errorf("answer for %q = %d, want %d", tt.input, got, tt.want)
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
		{name: "part 2 example: full map", part: day.Part2, input: aoctest.Example(t, 3, 3), want: 196},
		{name: "part 1", part: day.Part1, input: aoctest.Input(t, 3), want: 387},
		{name: "part 2", part: day.Part2, input: aoctest.Input(t, 3), want: 1916},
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
		{name: "part 2: unknown tile", part: day.Part2, input: forestMap("#?"), wantErr: errUnknownTile},
		{name: "part 2: rows of different lengths", part: day.Part2, input: forestMap("##", "#"), wantErr: errRaggedMap},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
		})
	}
}

func BenchmarkParts(b *testing.B) {
	forest := mustParse(b, aoctest.Input(b, 3))
	parts := []struct {
		name string
		part func(Forest) int
	}{
		{name: "part 1", part: Part1},
		{name: "part 2", part: Part2},
	}
	for _, p := range parts {
		b.Run(p.name, func(b *testing.B) {
			for b.Loop() {
				p.part(forest)
			}
		})
	}
}
