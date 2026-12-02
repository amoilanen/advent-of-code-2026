package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/inputs"
	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

var (
	errNoInput = errors.New("no input")
	errBoom    = errors.New("boom")
)

func fakeInput(day int) (string, error) {
	if day == 5 {
		return "", errNoInput
	}
	return "input", nil
}

func constant(answer any) puzzle.Part {
	return func(string) (any, error) { return answer, nil }
}

var testDays = []puzzle.Day{
	{Number: 1, Part1: constant(10), Part2: constant(11)},
	{Number: 2, Part1: constant("abc")},
}

const usage = "Usage of aoc2026:\n" +
	"  -day number\n" +
	"    \tthe number of the day to run (default: all solved days)\n"

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		days       []puzzle.Day
		wantStdout string
		wantStderr string
		wantErr    error
	}{
		{
			name:       "all days",
			days:       testDays,
			wantStdout: "Day 1\n  Part 1: 10\n  Part 2: 11\n\nDay 2\n  Part 1: abc\n",
		},
		{
			name:       "single day",
			args:       []string{"-day", "2"},
			days:       testDays,
			wantStdout: "Day 2\n  Part 1: abc\n",
		},
		{
			name:       "help",
			args:       []string{"-h"},
			days:       testDays,
			wantStdout: usage,
		},
		{
			name:       "invalid flag value",
			args:       []string{"-day", "one"},
			days:       testDays,
			wantStderr: usage,
			wantErr:    errUsage,
		},
		{
			name:       "unexpected positional arguments",
			args:       []string{"1"},
			days:       testDays,
			wantStderr: usage,
			wantErr:    errUsage,
		},
		{
			name:    "unsolved day",
			args:    []string{"-day", "3"},
			days:    testDays,
			wantErr: errNotSolved,
		},
		{
			name:    "missing input",
			days:    []puzzle.Day{{Number: 5, Part1: constant(1)}},
			wantErr: errNoInput,
		},
		{
			name: "failing day",
			days: []puzzle.Day{{
				Number: 4,
				Part1:  func(string) (any, error) { return nil, errBoom },
			}},
			wantStdout: "Day 4\n",
			wantErr:    errBoom,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			err := run(tt.args, tt.days, fakeInput, &stdout, &stderr)

			aoctest.CheckErr(t, err, tt.wantErr)
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got, tt.wantStderr)
			}
		})
	}
}

func TestSolvedDaysAreNumberedInOrder(t *testing.T) {
	for i, d := range solvedDays {
		if d.Number != i+1 {
			t.Errorf("solvedDays[%d] is day %d, want day %d", i, d.Number, i+1)
		}
	}
}

func TestSolvedDaysRunOnTheirInputs(t *testing.T) {
	var stdout, stderr strings.Builder
	err := run(nil, solvedDays, inputs.Input, &stdout, &stderr)
	aoctest.CheckErr(t, err, nil)
}
