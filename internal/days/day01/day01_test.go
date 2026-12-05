package day01

import (
	"slices"
	"strconv"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

func mustParse(tb testing.TB, input string) []int {
	tb.Helper()
	ids, err := Parse(input)
	aoctest.CheckErr(tb, err, nil)
	return ids
}

func TestParse(t *testing.T) {
	got, err := Parse("57\n55\n76\n")
	aoctest.CheckErr(t, err, nil)
	if want := []int{57, 55, 76}; !slices.Equal(got, want) {
		t.Errorf("Parse() = %v, want %v", got, want)
	}
}

func TestParseRejectsInvalidIDs(t *testing.T) {
	_, err := Parse("57\nabc\n")
	aoctest.CheckErr(t, err, strconv.ErrSyntax)
}

func TestRank(t *testing.T) {
	tests := []struct {
		name    string
		values  []int
		n       int
		order   countOrder
		want    []int
		wantErr error
	}{
		{name: "most common first", values: []int{3, 1, 2, 2, 1, 1}, n: 3, order: mostCommonFirst, want: []int{1, 2, 3}},
		{name: "least common first", values: []int{3, 1, 2, 2, 1, 1}, n: 3, order: leastCommonFirst, want: []int{3, 2, 1}},
		{name: "most common: rarer values are dropped", values: []int{9, 8, 8, 7, 7, 7}, n: 2, order: mostCommonFirst, want: []int{7, 8}},
		{name: "least common: more common values are dropped", values: []int{9, 8, 8, 7, 7, 7}, n: 2, order: leastCommonFirst, want: []int{9, 8}},
		{name: "ties before the cut-off are ordered by value", values: []int{6, 4, 6, 4, 1}, n: 2, order: mostCommonFirst, want: []int{4, 6}},
		{name: "most common: tie at the cut-off", values: []int{1, 1, 2, 2, 3, 4}, n: 3, order: mostCommonFirst, wantErr: errAmbiguous},
		{name: "least common: tie at the cut-off", values: []int{1, 2, 3, 3, 4, 4}, n: 3, order: leastCommonFirst, wantErr: errAmbiguous},
		{name: "too few distinct values", values: []int{5, 5, 6}, n: 3, order: mostCommonFirst, wantErr: errTooFewIDs},
		{name: "no values", values: nil, n: 1, order: leastCommonFirst, wantErr: errTooFewIDs},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := rank(tt.values, tt.n, tt.order)
			aoctest.CheckErr(t, err, tt.wantErr)
			if !slices.Equal(got, tt.want) {
				t.Errorf("rank(%v, %d) = %v, want %v", tt.values, tt.n, got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name    string
		ids     []int
		want    int
		wantErr error
	}{
		{name: "exactly three distinct IDs", ids: []int{2, 3, 5}, want: 2 * 3 * 5},
		{name: "rarer IDs are ignored", ids: []int{5, 5, 5, 7, 7, 7, 7, 3, 3, 2}, want: 7 * 5 * 3},
		{name: "tie at the cut-off", ids: []int{1, 1, 2, 2, 3, 4}, wantErr: errAmbiguous},
		{name: "too few distinct IDs", ids: []int{1, 1, 2}, wantErr: errTooFewIDs},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Part1(tt.ids)
			aoctest.CheckErr(t, err, tt.wantErr)
			if got != tt.want {
				t.Errorf("Part1(%v) = %d, want %d", tt.ids, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name    string
		ids     []int
		want    int
		wantErr error
	}{
		{name: "exactly three distinct IDs", ids: []int{2, 3, 5}, want: 2 * 3 * 5},
		{name: "more common IDs are ignored", ids: []int{5, 5, 5, 7, 7, 7, 7, 3, 3, 2}, want: 2 * 3 * 5},
		{name: "tie at the cut-off", ids: []int{1, 2, 3, 3, 4, 4}, wantErr: errAmbiguous},
		{name: "too few distinct IDs", ids: []int{1, 1, 2}, wantErr: errTooFewIDs},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Part2(tt.ids)
			aoctest.CheckErr(t, err, tt.wantErr)
			if got != tt.want {
				t.Errorf("Part2(%v) = %d, want %d", tt.ids, got, tt.want)
			}
		})
	}
}

func TestRankExample(t *testing.T) {
	ids := mustParse(t, aoctest.Example(t, 1, 1))
	tests := []struct {
		name  string
		order countOrder
		want  []int
	}{
		{name: "most common first", order: mostCommonFirst, want: []int{57, 43, 76}},
		{name: "least common first", order: leastCommonFirst, want: []int{55, 45, 78}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := rank(ids, 3, tt.order)
			aoctest.CheckErr(t, err, nil)
			if !slices.Equal(got, tt.want) {
				t.Errorf("rank() = %v, want %v", got, tt.want)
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
		{name: "part 1 example", part: day.Part1, input: aoctest.Example(t, 1, 1), want: 186276},
		{name: "part 2 example", part: day.Part2, input: aoctest.Example(t, 1, 1), want: 193050},
		{name: "part 1", part: day.Part1, input: aoctest.Input(t, 1), want: 43117448},
		{name: "part 2", part: day.Part2, input: aoctest.Input(t, 1), want: 9623400},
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
	if day.Number != 1 {
		t.Errorf("Number = %d, want 1", day.Number)
	}
	tests := []struct {
		name    string
		part    puzzle.Part
		input   string
		wantErr error
	}{
		{name: "part 1: invalid ID", part: day.Part1, input: "57\nabc\n", wantErr: strconv.ErrSyntax},
		{name: "part 1: too few IDs", part: day.Part1, input: "57\n", wantErr: errTooFewIDs},
		{name: "part 2: invalid ID", part: day.Part2, input: "57\nabc\n", wantErr: strconv.ErrSyntax},
		{name: "part 2: too few IDs", part: day.Part2, input: "57\n", wantErr: errTooFewIDs},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	ids := mustParse(b, aoctest.Input(b, 1))
	for b.Loop() {
		_, err := Part1(ids)
		aoctest.CheckErr(b, err, nil)
	}
}

func BenchmarkPart2(b *testing.B) {
	ids := mustParse(b, aoctest.Input(b, 1))
	for b.Loop() {
		_, err := Part2(ids)
		aoctest.CheckErr(b, err, nil)
	}
}
