package day04

import (
	"errors"
	"fmt"
	"strings"

	"github.com/amoilanen/advent-of-code-2026/internal/parse"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

const (
	colors    = "roygbv"
	illegible = '?'
	// unassigned marks an instruction no legible color has been seen for yet.
	unassigned = 0
)

var (
	errUnknownColor = errors.New("unknown color")
	errEmptyBarcode = errors.New("empty barcode")
)

// Barcode is a list of colors, one letter per color, with an illegible color
// marked as '?'. Barcodes read from the input are never empty.
type Barcode string

// Puzzle returns the solution of day 4.
func Puzzle() puzzle.Day {
	return puzzle.Day{
		Number: 4,
		Part1:  puzzle.Solve(Parse, puzzle.Infallible(Part1)),
		Part2:  puzzle.Solve(Parse, puzzle.Infallible(Part2)),
	}
}

// Parse reads the barcodes, one per line.
func Parse(input string) ([]Barcode, error) {
	lines := parse.Lines(input)
	barcodes := make([]Barcode, len(lines))
	for i, line := range lines {
		barcode, err := parseBarcode(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		barcodes[i] = barcode
	}
	return barcodes, nil
}

func parseBarcode(line string) (Barcode, error) {
	if line == "" {
		return "", errEmptyBarcode
	}
	for i := range len(line) {
		if line[i] != illegible && !strings.ContainsRune(colors, rune(line[i])) {
			return "", fmt.Errorf("position %d: %w %q", i+1, errUnknownColor, line[i])
		}
	}
	return Barcode(line), nil
}

// Part1 returns the total number of instructions needed to reprint every
// barcode.
func Part1(barcodes []Barcode) int {
	total := 0
	for _, b := range barcodes {
		total += b.minInstructions()
	}
	return total
}

// Part2 returns the number of instructions needed to reprint the single
// barcode that the lines of the input make up together.
//
// Trying every instruction count takes O(n²) steps in the worst case, but a
// count that fails usually stops at its first conflicting pair of colors, so
// the 20000 colors of the input are solved in about 15 ms.
func Part2(barcodes []Barcode) int {
	var joined strings.Builder
	for _, b := range barcodes {
		joined.WriteString(string(b))
	}
	return Barcode(joined.String()).minInstructions()
}

// minInstructions returns the fewest instructions the printer needs to
// reproduce the barcode by repeating them.
//
// Instruction counts are tried in increasing order, so the first one that
// works is the minimum. Whether a count works does not grow or shrink steadily
// with the count: "rgrgr" fits 2 instructions but not 3. So counts cannot be
// skipped or binary searched. The loop always ends: with len(b) instructions
// every position has its own instruction, so the whole barcode is printed as
// is. Each check takes O(len(b)), so a barcode takes O(len(b)²) in total.
func (b Barcode) minInstructions() int {
	for count := 1; count < len(b); count++ {
		if b.repeats(count) {
			return count
		}
	}
	return len(b)
}

// repeats reports whether a list of the given number of instructions can
// reproduce the barcode.
//
// Repeating instructions c[0..count-1] prints c[i mod count] at position i, so
// instruction k prints exactly the positions k, k+count, k+2·count, …. A list
// that works therefore exists if and only if, for every k, the legible colors
// at those positions are all the same:
//
//   - if two of them differ, instruction k cannot print both;
//   - if they agree, set c[k] to that color, or to any color when all of
//     instruction k's positions are illegible.
//
// It is not enough to compare each position with the one count places before
// it, because an illegible color between them hides the conflict: in "r???g"
// with 2 instructions, 'r' and 'g' are both printed by instruction 0.
func (b Barcode) repeats(count int) bool {
	printed := make([]byte, count)
	for i := range len(b) {
		color, instruction_index := b[i], i%count
		if color == illegible {
			continue
		}
		switch printed[instruction_index] {
		case color:
			continue
		case unassigned:
			printed[instruction_index] = color
		default:
			return false
		}
	}
	return true
}
