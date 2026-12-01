package day01

import (
	"errors"
	"slices"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
)

func mustParse(tb testing.TB, input string) []int {
	tb.Helper()
	ids, err := Parse(input)
	if err != nil {
		tb.Fatal(err)
	}
	return ids
}

func TestParse(t *testing.T) {
	got, err := Parse("57\n55\n76\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []int{57, 55, 76}; !slices.Equal(got, want) {
		t.Errorf("Parse() = %v, want %v", got, want)
	}
}

func TestParseRejectsInvalidIDs(t *testing.T) {
	if _, err := Parse("57\nabc\n"); err == nil {
		t.Error("Parse() succeeded on an invalid ID, want an error")
	}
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
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("rank(%v, %d) error = %v, want %v", tt.values, tt.n, err, tt.wantErr)
			}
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
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Part1(%v) error = %v, want %v", tt.ids, err, tt.wantErr)
			}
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
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Part2(%v) error = %v, want %v", tt.ids, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Part2(%v) = %d, want %d", tt.ids, got, tt.want)
			}
		})
	}
}

func TestExample(t *testing.T) {
	ids := mustParse(t, aoctest.Example(t, 1, 1))
	tests := []struct {
		name     string
		order    countOrder
		part     func([]int) (int, error)
		wantIDs  []int
		wantPart int
	}{
		{name: "part 1", order: mostCommonFirst, part: Part1, wantIDs: []int{57, 43, 76}, wantPart: 186276},
		{name: "part 2", order: leastCommonFirst, part: Part2, wantIDs: []int{55, 45, 78}, wantPart: 193050},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := rank(ids, 3, tt.order); err != nil || !slices.Equal(got, tt.wantIDs) {
				t.Errorf("rank() = %v, %v, want %v", got, err, tt.wantIDs)
			}
			if got, err := tt.part(ids); err != nil || got != tt.wantPart {
				t.Errorf("answer = %d, %v, want %d", got, err, tt.wantPart)
			}
		})
	}
}

func TestAnswers(t *testing.T) {
	ids := mustParse(t, aoctest.Input(t, 1))
	tests := []struct {
		name string
		part func([]int) (int, error)
		want int
	}{
		{name: "part 1", part: Part1, want: 43117448},
		{name: "part 2", part: Part2, want: 9623400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := tt.part(ids); err != nil || got != tt.want {
				t.Errorf("answer = %d, %v, want %d", got, err, tt.want)
			}
		})
	}
}

func TestPuzzle(t *testing.T) {
	day := Puzzle()
	if day.Number != 1 {
		t.Errorf("Number = %d, want 1", day.Number)
	}
	const input = "1\n2\n2\n3\n3\n3\n4\n4\n4\n4\n"
	if got, err := day.Part1(input); err != nil || got != 4*3*2 {
		t.Errorf("Part1() = %v, %v, want %d", got, err, 4*3*2)
	}
	if got, err := day.Part2(input); err != nil || got != 1*2*3 {
		t.Errorf("Part2() = %v, %v, want %d", got, err, 1*2*3)
	}
}

func BenchmarkPart1(b *testing.B) {
	ids := mustParse(b, aoctest.Input(b, 1))
	for b.Loop() {
		if _, err := Part1(ids); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPart2(b *testing.B) {
	ids := mustParse(b, aoctest.Input(b, 1))
	for b.Loop() {
		if _, err := Part2(ids); err != nil {
			b.Fatal(err)
		}
	}
}
