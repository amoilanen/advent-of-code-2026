package main

import (
	"github.com/amoilanen/advent-of-code-2026/internal/days/day01"
	"github.com/amoilanen/advent-of-code-2026/internal/days/day02"
	"github.com/amoilanen/advent-of-code-2026/internal/days/day03"
	"github.com/amoilanen/advent-of-code-2026/internal/days/day04"
	"github.com/amoilanen/advent-of-code-2026/internal/days/day05"
	"github.com/amoilanen/advent-of-code-2026/internal/days/day06"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

// Register every new day here, in order.
var solvedDays = []puzzle.Day{
	day01.Puzzle(),
	day02.Puzzle(),
	day03.Puzzle(),
	day04.Puzzle(),
	day05.Puzzle(),
	day06.Puzzle(),
}
