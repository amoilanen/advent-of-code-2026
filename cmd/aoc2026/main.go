package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/amoilanen/advent-of-code-2026/inputs"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

type inputLoader func(day int) (string, error)

func main() {
	if err := run(os.Args[1:], solvedDays, inputs.Input, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "aoc2026:", err)
		os.Exit(1)
	}
}

func run(args []string, days []puzzle.Day, loadInput inputLoader, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("aoc2026", flag.ContinueOnError)
	flags.SetOutput(stderr)
	day := flags.Int("day", 0, "the `number` of the day to run (default: all solved days)")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %q", flags.Args())
	}

	selected, err := selectDays(days, *day)
	if err != nil {
		return err
	}
	for i, d := range selected {
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		input, err := loadInput(d.Number)
		if err != nil {
			return fmt.Errorf("loading input of day %d: %w", d.Number, err)
		}
		if err := d.Run(stdout, input); err != nil {
			return err
		}
	}
	return nil
}

// selectDays treats day number 0 as all days.
func selectDays(days []puzzle.Day, number int) ([]puzzle.Day, error) {
	if number == 0 {
		return days, nil
	}
	for _, d := range days {
		if d.Number == number {
			return []puzzle.Day{d}, nil
		}
	}
	return nil, fmt.Errorf("day %d is not solved yet", number)
}
