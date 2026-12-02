package puzzle

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
)

var errSolve = errors.New("no solution")

func parseInt(input string) (int, error) { return strconv.Atoi(input) }

func double(n int) (int, error) { return 2 * n, nil }

func increment(n int) (int, error) { return n + 1, nil }

func fail(int) (int, error) { return 0, errSolve }

func square(n int) int { return n * n }

func TestSolve(t *testing.T) {
	tests := []struct {
		name    string
		part    Part
		input   string
		want    any
		wantErr error
	}{
		{name: "parses and solves", part: Solve(parseInt, double), input: "21", want: 42},
		{name: "parse error", part: Solve(parseInt, double), input: "x", wantErr: strconv.ErrSyntax},
		{name: "solve error", part: Solve(parseInt, fail), input: "1", wantErr: errSolve},
		{name: "infallible solution", part: Solve(parseInt, Infallible(square)), input: "7", want: 49},
		{name: "infallible solution, parse error", part: Solve(parseInt, Infallible(square)), input: "x", wantErr: strconv.ErrSyntax},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
			if got != tt.want {
				t.Errorf("answer = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDayRun(t *testing.T) {
	tests := []struct {
		name    string
		day     Day
		input   string
		want    string
		wantErr error
	}{
		{
			name:  "both parts",
			day:   Day{Number: 3, Part1: Solve(parseInt, double), Part2: Solve(parseInt, increment)},
			input: "21",
			want:  "Day 3\n  Part 1: 42\n  Part 2: 22\n",
		},
		{
			name:  "only first part solved",
			day:   Day{Number: 1, Part1: Solve(parseInt, double)},
			input: "5",
			want:  "Day 1\n  Part 1: 10\n",
		},
		{
			name:    "failing part",
			day:     Day{Number: 2, Part1: Solve(parseInt, double), Part2: Solve(parseInt, fail)},
			input:   "5",
			want:    "Day 2\n  Part 1: 10\n",
			wantErr: errSolve,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			err := tt.day.Run(&out, tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
			if got := out.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDayRunReportsWriteErrors(t *testing.T) {
	day := Day{Number: 1, Part1: Solve(parseInt, double)}
	for _, failAfter := range []int{0, 1} {
		t.Run(fmt.Sprintf("failing after %d writes", failAfter), func(t *testing.T) {
			err := day.Run(&failingWriter{writesLeft: failAfter}, "1")
			aoctest.CheckErr(t, err, errWrite)
		})
	}
}

var errWrite = errors.New("write failed")

type failingWriter struct{ writesLeft int }

func (w *failingWriter) Write(p []byte) (int, error) {
	if w.writesLeft == 0 {
		return 0, errWrite
	}
	w.writesLeft--
	return len(p), nil
}
