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

var (
	errUsage     = errors.New("invalid arguments")
	errNotSolved = errors.New("not solved yet")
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
	// Silences Parse, which would print errors and usage to stderr itself:
	// requested help belongs on stdout and errors are reported by the caller.
	flags.SetOutput(io.Discard)
	day := flags.Int("day", 0, "the `number` of the day to run (default: all solved days)")
	printUsage := func(w io.Writer) {
		flags.SetOutput(w)
		flags.Usage()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(stdout)
			return nil
		}
		printUsage(stderr)
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if flags.NArg() > 0 {
		printUsage(stderr)
		return fmt.Errorf("%w: unexpected %q", errUsage, flags.Args())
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
	return nil, fmt.Errorf("day %d: %w", number, errNotSolved)
}
