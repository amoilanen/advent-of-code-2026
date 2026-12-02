package day02

import (
	"slices"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

func mustParse(tb testing.TB, input string) []Color {
	tb.Helper()
	program, err := Parse(input)
	aoctest.CheckErr(tb, err, nil)
	return program
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []Color
		wantErr error
	}{
		{name: "all colors", input: "roygbv\n", want: []Color{Red, Orange, Yellow, Green, Blue, Violet}},
		{name: "repeated colors", input: "vvr", want: []Color{Violet, Violet, Red}},
		{name: "empty program", input: "\n", want: []Color{}},
		{name: "unknown color", input: "roxb", wantErr: errUnknownColor},
		{name: "upper case color", input: "R", wantErr: errUnknownColor},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestDistanceTo(t *testing.T) {
	tests := []struct {
		name     string
		from, to Color
		want     int
	}{
		{name: "next waypoint", from: Red, to: Orange, want: 1},
		{name: "same color is a whole cycle", from: Blue, to: Blue, want: 6},
		{name: "wraps around the cycle", from: Blue, to: Orange, want: 3},
		{name: "violet to red", from: Violet, to: Red, want: 1},
		{name: "red to violet", from: Red, to: Violet, want: 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.from.distanceTo(tt.to); got != tt.want {
				t.Errorf("%v.distanceTo(%v) = %d, want %d", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestAhead(t *testing.T) {
	tests := []struct {
		name     string
		from     Color
		distance int
		want     Color
	}{
		{name: "next waypoint", from: Red, distance: 1, want: Orange},
		{name: "whole cycle", from: Blue, distance: 6, want: Blue},
		{name: "wraps around the cycle", from: Blue, distance: 3, want: Orange},
		{name: "last color", from: Red, distance: 5, want: Violet},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.from.ahead(tt.distance); got != tt.want {
				t.Errorf("%v.ahead(%d) = %v, want %v", tt.from, tt.distance, got, tt.want)
			}
		})
	}
}

func TestAheadIsInverseOfDistanceTo(t *testing.T) {
	for from := range numColors {
		for distance := 1; distance <= int(numColors); distance++ {
			if got := from.distanceTo(from.ahead(distance)); got != distance {
				t.Errorf("%v.distanceTo(%v.ahead(%d)) = %d", from, from, distance, got)
			}
		}
	}
}

func TestTakeFurthestFrom(t *testing.T) {
	tests := []struct {
		name          string
		remaining     string
		from          Color
		want          Color
		wantOK        bool
		wantRemaining string
	}{
		{name: "same color is a whole cycle", remaining: "rgg", from: Green, want: Green, wantOK: true, wantRemaining: "rg"},
		{name: "otherwise the color behind", remaining: "ybb", from: Red, want: Blue, wantOK: true, wantRemaining: "yb"},
		{name: "wraps around the cycle", remaining: "yv", from: Orange, want: Violet, wantOK: true, wantRemaining: "y"},
		{name: "color just ahead as the last resort", remaining: "o", from: Red, want: Orange, wantOK: true, wantRemaining: ""},
		{name: "nothing left", remaining: "", from: Red, wantOK: false, wantRemaining: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			remaining := countColors(mustParse(t, tt.remaining))
			got, ok := remaining.takeFurthestFrom(tt.from)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("takeFurthestFrom(%v) = %v, %t, want %v, %t", tt.from, got, ok, tt.want, tt.wantOK)
			}
			if want := countColors(mustParse(t, tt.wantRemaining)); remaining != want {
				t.Errorf("remaining = %v, want %v", remaining, want)
			}
		})
	}
}

func TestRearrange(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    string
	}{
		{name: "empty program", program: "", want: ""},
		{name: "single color", program: "ggg", want: "ggg"},
		{name: "colors grouped backwards from red", program: "roygbv", want: "rvbgyo"},
		{name: "already rearranged", program: "rrvbbo", want: "rrvbbo"},
		{name: "description example", program: "rybryb", want: "rrbbyy"},
		{name: "description example without leading red", program: "vrvbvg", want: "rvvvbg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rearrange(mustParse(t, tt.program))
			if want := mustParse(t, tt.want); !slices.Equal(got, want) {
				t.Errorf("rearrange(%q) = %v, want %v", tt.program, got, want)
			}
		})
	}
}

func TestRearrangeKeepsProgram(t *testing.T) {
	program := mustParse(t, "rybryb")
	original := slices.Clone(program)
	rearrange(program)
	if !slices.Equal(program, original) {
		t.Errorf("rearrange() modified its input to %v, want %v", program, original)
	}
}

func TestParts(t *testing.T) {
	tests := []struct {
		name    string
		part    func([]Color) int
		program string
		want    int
	}{
		{name: "part 1: empty program", part: Part1, program: "", want: 0},
		{name: "part 1: starting color", part: Part1, program: "r", want: 6},
		{name: "part 1: colors in order", part: Part1, program: "roygbv", want: 11},
		{name: "part 1: colors in reverse", part: Part1, program: "vbgyor", want: 30},
		{name: "part 1: same color repeated", part: Part1, program: "vvvvvv", want: 35},
		{name: "part 2: empty program", part: Part2, program: "", want: 0},
		{name: "part 2: single color", part: Part2, program: "o", want: 1},
		{name: "part 2: colors rearranged", part: Part2, program: "vrvbvg", want: 33},
		{name: "part 2: groovy", part: Part2, program: "groovyyoyo", want: 55},
		{name: "part 2: three cycles of colors", part: Part2, program: "roygbvroygbvroygbv", want: 103},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.part(mustParse(t, tt.program)); got != tt.want {
				t.Errorf("answer for %q = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}

func TestExamples(t *testing.T) {
	tests := []struct {
		name    string
		example int
		part    func([]Color) int
		want    int
	}{
		{name: "part 1", example: 1, part: Part1, want: 16},
		{name: "part 2", example: 2, part: Part2, want: 32},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program := mustParse(t, aoctest.Example(t, 2, tt.example))
			if got := tt.part(program); got != tt.want {
				t.Errorf("answer = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestAnswers(t *testing.T) {
	program := mustParse(t, aoctest.Input(t, 2))
	tests := []struct {
		name string
		part func([]Color) int
		want int
	}{
		{name: "part 1", part: Part1, want: 3600},
		{name: "part 2", part: Part2, want: 5911},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.part(program); got != tt.want {
				t.Errorf("answer = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPuzzle(t *testing.T) {
	day := Puzzle()
	if day.Number != 2 {
		t.Errorf("Number = %d, want 2", day.Number)
	}
	tests := []struct {
		name string
		part puzzle.Part
		want int
	}{
		{name: "part 1", part: day.Part1, want: 16},
		{name: "part 2", part: day.Part2, want: 32},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.part("rybryb\n")
			aoctest.CheckErr(t, err, nil)
			if got != tt.want {
				t.Errorf("answer = %v, want %d", got, tt.want)
			}
			_, err = tt.part("oxb\n")
			aoctest.CheckErr(t, err, errUnknownColor)
		})
	}
}

func BenchmarkParts(b *testing.B) {
	program := mustParse(b, aoctest.Input(b, 2))
	parts := []struct {
		name string
		part func([]Color) int
	}{
		{name: "part 1", part: Part1},
		{name: "part 2", part: Part2},
	}
	for _, p := range parts {
		b.Run(p.name, func(b *testing.B) {
			for b.Loop() {
				p.part(program)
			}
		})
	}
}
