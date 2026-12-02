package day02

import (
	"errors"
	"fmt"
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

// rearrange orders the program the way the Elves' trick prescribes: every
// instruction is the remaining one that moves the robot furthest from where
// the previous instruction left it.
func rearrange(program []Color) []Color {
	remaining := countColors(program)
	rearranged := make([]Color, 0, len(program))
	current := start
	for {
		next, ok := remaining.takeFurthestFrom(current)
		if !ok {
			return rearranged
		}
		rearranged = append(rearranged, next)
		current = next
	}
}

// colorCounts holds how many instructions of each color are left to use.
type colorCounts [numColors]int

func countColors(program []Color) colorCounts {
	var counts colorCounts
	for _, c := range program {
		counts[c]++
	}
	return counts
}

// takeFurthestFrom uses up an instruction of the color whose next waypoint
// lies furthest from a waypoint of color c, and returns that color. It reports
// false when no instructions are left.
func (counts *colorCounts) takeFurthestFrom(c Color) (Color, bool) {
	for distance := int(numColors); distance > 0; distance-- {
		next := c.ahead(distance)
		if counts[next] > 0 {
			counts[next]--
			return next, true
		}
	}
	return 0, false
}

// distanceTo returns the distance from a waypoint of color c to the very next
// waypoint of color next: a whole cycle when both colors are the same.
func (c Color) distanceTo(next Color) int {
	return int((next-c+numColors-1)%numColors + 1)
}

// ahead returns the color of the waypoint the given distance ahead of a
// waypoint of color c.
func (c Color) ahead(distance int) Color {
	return (c + Color(distance)) % numColors
}
