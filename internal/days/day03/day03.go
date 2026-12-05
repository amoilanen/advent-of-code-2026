package day03

import (
	"errors"
	"fmt"
	"iter"

	"github.com/amoilanen/advent-of-code-2026/internal/parse"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

const (
	tree   = '#'
	ground = '.'
)

var (
	errUnknownTile = errors.New("unknown tile")
	errRaggedMap   = errors.New("rows of different lengths")
)

// Forest is the map of the trees: Forest[y][x] tells whether a tree grows in
// row y and column x. All rows have the same length.
type Forest [][]bool

// Puzzle returns the solution of day 3.
func Puzzle() puzzle.Day {
	return puzzle.Day{
		Number: 3,
		Part1:  puzzle.Solve(Parse, puzzle.Infallible(Part1)),
		Part2:  puzzle.Solve(Parse, puzzle.Infallible(Part2)),
	}
}

// Parse reads the map of the forest, one row per line.
func Parse(input string) (Forest, error) {
	lines := parse.Lines(input)
	forest := make(Forest, len(lines))
	for r, line := range lines {
		if len(line) != len(lines[0]) {
			return nil, fmt.Errorf("line %d: %w: %d, want %d", r+1, errRaggedMap, len(line), len(lines[0]))
		}
		row, err := parseRow(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", r+1, err)
		}
		forest[r] = row
	}
	return forest, nil
}

func parseRow(line string) ([]bool, error) {
	row := make([]bool, len(line))
	for c := range len(line) {
		switch line[c] {
		case tree:
			row[c] = true
		case ground:
		default:
			return nil, fmt.Errorf("column %d: %w %q", c+1, errUnknownTile, line[c])
		}
	}
	return row, nil
}

// Part1 returns the number of grid-aligned squares with a tree at each corner.
//
// Every square is counted from its top left corner (x, y), as the square of
// the given size with corners (x, y), (x + size, y), (x, y + size) and
// (x + size, y + size).
func Part1(forest Forest) int {
	count := 0
	for x, y := range forest.trees() {
		for size := 1; size <= forest.maxSquareSpan(); size++ {
			if forest.hasTree(x+size, y) && // top right
				forest.hasTree(x, y+size) && // bottom left
				forest.hasTree(x+size, y+size) { // bottom right
				count++
			}
		}
	}
	return count
}

// Part2 returns the number of squares at any rotation with a tree at each
// corner.
//
// Rotating a square with sides of length L by an angle θ about its top left
// corner (x, y) turns its sides by the 2D rotation matrix
//
//	R(θ) = | cos θ  -sin θ |
//	       | sin θ   cos θ |
//
// into
//
//	top side   R(θ)·(L, 0) = ( L cos θ, L sin θ) = ( dx, dy)
//	left side  R(θ)·(0, L) = (-L sin θ, L cos θ) = (-dy, dx)
//
// so its corners are
//
//	top left      (x, y)
//	top right     (x + dx, y + dy)            along the top side
//	bottom left   (x - dy, y + dx)            along the left side
//	bottom right  (x + dx - dy, y + dy + dx)  along the top side, then
//	                                          parallel to the left side
//
// Corners lie on the grid, so dx and dy are whole numbers. Only the angles
// 0° <= θ < 90°, that is dx > 0 and dy >= 0, are tried: the four corners of a
// square see its sides at angles 90° apart, so exactly one corner sees its top
// side at such an angle, and every square is counted once, from that corner.
// A square spans dx + dy rows and as many columns.
func Part2(forest Forest) int {
	count := 0
	for x, y := range forest.trees() {
		for dy := 0; dy < forest.maxSquareSpan(); dy++ {
			for dx := 1; dx+dy <= forest.maxSquareSpan(); dx++ {
				if forest.hasTree(x+dx, y+dy) && // top right
					forest.hasTree(x-dy, y+dx) && // bottom left
					forest.hasTree(x+dx-dy, y+dy+dx) { // bottom right
					count++
				}
			}
		}
	}
	return count
}

// maxSquareSpan returns the most rows and columns between the corners of a
// square that still fits into the map.
func (f Forest) maxSquareSpan() int {
	if len(f) == 0 {
		return 0
	}
	return min(len(f), len(f[0])) - 1
}

// hasTree reports whether a tree grows in column x of row y; there are none
// outside the map.
func (f Forest) hasTree(x, y int) bool {
	return y >= 0 && y < len(f) &&
		x >= 0 && x < len(f[y]) &&
		f[y][x]
}

// trees yields the columns x and rows y of all trees, row by row.
func (f Forest) trees() iter.Seq2[int, int] {
	return func(yield func(x, y int) bool) {
		for y, row := range f {
			for x, hasTree := range row {
				if hasTree && !yield(x, y) {
					return
				}
			}
		}
	}
}
