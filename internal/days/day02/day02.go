package day02

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

// Color is the color of a waypoint. Waypoints repeat the colors in the order
// below, starting with Red.
type Color int

const (
	Red Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
	numColors
)

// start is the color of the waypoint the robot starts at.
const start = Red

// colorLetters holds the letter of every color in the program, indexed by Color.
const colorLetters = "roygbv"

var errUnknownColor = errors.New("unknown color")

// Puzzle returns the solution of day 2.
func Puzzle() puzzle.Day {
	return puzzle.Day{
		Number: 2,
		Part1:  puzzle.Solve(Parse, puzzle.Infallible(Part1)),
		Part2:  puzzle.Solve(Parse, puzzle.Infallible(Part2)),
	}
}

// Parse reads the robot's program: the colors of the waypoints to visit.
func Parse(input string) ([]Color, error) {
	letters := strings.TrimSpace(input)
	program := make([]Color, len(letters))
	for i := range len(letters) {
		c := strings.IndexByte(colorLetters, letters[i])
		if c < 0 {
			return nil, fmt.Errorf("position %d: %w %q", i+1, errUnknownColor, letters[i])
		}
		program[i] = Color(c)
	}
	return program, nil
}

// Part1 returns the distance the robot travels following the program as is.
func Part1(program []Color) int {
	return travel(program)
}

// Part2 returns the distance the robot travels following the program
// rearranged so that every instruction moves it as far as possible.
func Part2(program []Color) int {
	return travel(rearrange(program))
}

// travel returns the distance the robot travels following the program.
func travel(program []Color) int {
	total, current := 0, start
	for _, next := range program {
		total += current.distanceTo(next)
		current = next
	}
	return total
}

// rearrange orders the program so that every instruction moves the robot as
// far as possible, as the Elves' trick prescribes: all reds first, then all
// violets, blues, greens, yellows and finally all oranges.
//
// Why this order: from a waypoint of some color, the next waypoint of the same
// color is a whole cycle away, the furthest the robot can go. Every other color
// is closer: the color just behind the current one is 5 away, the one behind
// that 4, and so on down to the color just ahead at 1. So the trick
//
//  1. repeats the current color until it is used up, and then
//  2. moves on to the nearest color behind it that is still left.
//
// Starting at red, it uses up the reds, steps backwards around the cycle to the
// violets, uses them up, steps back to the blues, and so on. It never returns
// to a color: the colors it has passed are used up and the ones it skipped are
// not in the program. So it sweeps backwards around the cycle exactly once:
// r, v, b, g, y, o. Going backwards from red, the distance from red drops from
// 6 to 1, which is why sorting the colors by their distance from the start,
// furthest first, gives the same order.
func rearrange(program []Color) []Color {
	rearranged := slices.Clone(program)
	slices.SortFunc(rearranged, func(a, b Color) int {
		return cmp.Compare(start.distanceTo(b), start.distanceTo(a)) // furthest first
	})
	return rearranged
}

// distanceTo returns the distance from a waypoint of color c to the very next
// waypoint of color next: a whole cycle when both colors are the same.
func (c Color) distanceTo(next Color) int {
	return int((next-c+numColors-1)%numColors + 1)
}
