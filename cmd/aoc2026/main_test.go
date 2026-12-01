package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/inputs"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

var errNoInput = errors.New("no input")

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

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		days       []puzzle.Day
		wantOut    string
		wantErr    string
		wantStderr string
	}{
		{
			name:    "all days",
			days:    testDays,
			wantOut: "Day 1\n  Part 1: 10\n  Part 2: 11\n\nDay 2\n  Part 1: abc\n",
		},
		{
			name:    "single day",
			args:    []string{"-day", "2"},
			days:    testDays,
			wantOut: "Day 2\n  Part 1: abc\n",
		},
		{
			name:    "unsolved day",
			args:    []string{"-day", "3"},
			days:    testDays,
			wantErr: "day 3 is not solved yet",
		},
		{
			name:    "unexpected positional arguments",
			args:    []string{"1"},
			days:    testDays,
			wantErr: `unexpected arguments: ["1"]`,
		},
		{
			name:       "invalid flag value",
			args:       []string{"-day", "one"},
			days:       testDays,
			wantErr:    `invalid value "one" for flag -day: parse error`,
			wantStderr: "Usage of aoc2026:",
		},
		{
			name:       "help",
			args:       []string{"-h"},
			days:       testDays,
			wantStderr: "Usage of aoc2026:",
		},
		{
			name:    "missing input",
			days:    []puzzle.Day{{Number: 5, Part1: constant(1)}},
			wantErr: "loading input of day 5: no input",
		},
		{
			name: "failing day",
			days: []puzzle.Day{{
				Number: 4,
				Part1:  func(string) (any, error) { return nil, errors.New("boom") },
			}},
			wantOut: "Day 4\n",
			wantErr: "day 4, part 1: boom",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			err := run(tt.args, tt.days, fakeInput, &stdout, &stderr)

			switch {
			case tt.wantErr == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr):
				t.Fatalf("error = %v, want %q", err, tt.wantErr)
			}
			if got := stdout.String(); got != tt.wantOut {
				t.Errorf("stdout = %q, want %q", got, tt.wantOut)
			}
			if got := stderr.String(); !strings.Contains(got, tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", got, tt.wantStderr)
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
	if err := run(nil, solvedDays, inputs.Input, &stdout, &stderr); err != nil {
		t.Fatalf("running all solved days: %v", err)
	}
}
