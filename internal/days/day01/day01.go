package day01

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/amoilanen/advent-of-code-2026/internal/parse"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

var (
	errTooFewIDs = errors.New("too few distinct IDs")
	errAmbiguous = errors.New("ambiguous IDs")
)

func Puzzle() puzzle.Day {
	return puzzle.Day{
		Number: 1,
		Part1:  puzzle.Solve(Parse, Part1),
		Part2:  puzzle.Solve(Parse, Part2),
	}
}

func Parse(input string) ([]int, error) {
	return parse.IntLines(input)
}

func Part1(ids []int) (int, error) {
	return productOfFirst(ids, 3, mostCommonFirst)
}

func Part2(ids []int) (int, error) {
	return productOfFirst(ids, 3, leastCommonFirst)
}

func productOfFirst(ids []int, n int, order countOrder) (int, error) {
	selected, err := rank(ids, n, order)
	if err != nil {
		return 0, err
	}
	product := 1
	for _, id := range selected {
		product *= id
	}
	return product, nil
}

// countOrder compares occurrence counts like cmp.Compare: a negative result
// means that a value occurring a times ranks before one occurring b times.
type countOrder func(a, b int) int

var (
	mostCommonFirst  countOrder = func(a, b int) int { return cmp.Compare(b, a) }
	leastCommonFirst countOrder = cmp.Compare[int]
)

// rank fails when the n-th value occurs as often as the next one, as the
// selection would then be ambiguous.
func rank(values []int, n int, order countOrder) ([]int, error) {
	counts := make(map[int]int)
	for _, v := range values {
		counts[v]++
	}
	if len(counts) < n {
		return nil, fmt.Errorf("%w: need %d, got %d", errTooFewIDs, n, len(counts))
	}

	distinct := slices.Collect(maps.Keys(counts))
	slices.SortFunc(distinct, func(a, b int) int {
		// Values occurring equally often are ordered by value for a stable result.
		return cmp.Or(order(counts[a], counts[b]), cmp.Compare(a, b))
	})
	if len(distinct) > n && counts[distinct[n-1]] == counts[distinct[n]] {
		return nil, fmt.Errorf("%w: %d and %d both appear %d times",
			errAmbiguous, distinct[n-1], distinct[n], counts[distinct[n]])
	}
	return distinct[:n], nil
}
