package day03

import (
	"errors"
	"fmt"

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

// Forest is the map of the trees: Forest[row][col] tells whether a tree grows
// there. All rows have the same length.
type Forest [][]bool

// Puzzle returns the solution of day 3.
func Puzzle() puzzle.Day {
	return puzzle.Day{
		Number: 3,
		Part1:  puzzle.Solve(Parse, puzzle.Infallible(Part1)),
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
func Part1(forest Forest) int {
	count := 0
	for r, row := range forest {
		for c, hasTree := range row {
			if hasTree {
				count += forest.squaresFrom(r, c)
			}
		}
	}
	return count
}

// squaresFrom counts the squares whose top left corner is the tree at row r
// and column c. Counting every square only from its top left corner ensures
// that no square is counted twice.
func (f Forest) squaresFrom(r, c int) int {
	count := 0
	for size := 1; r+size < len(f) && c+size < len(f[r]); size++ {
		if f[r][c+size] && f[r+size][c] && f[r+size][c+size] {
			count++
		}
	}
	return count
}
