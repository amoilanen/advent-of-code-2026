package puzzle

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

var errSolve = errors.New("no solution")

func parseInt(input string) (int, error) { return strconv.Atoi(input) }

func double(n int) (int, error) { return 2 * n, nil }

func increment(n int) (int, error) { return n + 1, nil }

func fail(int) (int, error) { return 0, errSolve }

func TestSolve(t *testing.T) {
	tests := []struct {
		name    string
		part    Part
		input   string
		want    any
		wantErr bool
	}{
		{name: "parses and solves", part: Solve(parseInt, double), input: "21", want: 42},
		{name: "reports parse errors", part: Solve(parseInt, double), input: "x", wantErr: true},
		{name: "reports solve errors", part: Solve(parseInt, fail), input: "1", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.part(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("answer = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSolveWrapsSolveError(t *testing.T) {
	_, err := Solve(parseInt, fail)("1")
	if !errors.Is(err, errSolve) {
		t.Errorf("error = %v, want it to wrap %v", err, errSolve)
	}
}

func TestDayRun(t *testing.T) {
	tests := []struct {
		name    string
		day     Day
		input   string
		want    string
		wantErr string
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
			wantErr: "day 2, part 2: no solution",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			err := tt.day.Run(&out, tt.input)
			if tt.wantErr == "" && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantErr != "" && (err == nil || err.Error() != tt.wantErr) {
				t.Fatalf("error = %v, want %q", err, tt.wantErr)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDayRunReportsWriteErrors(t *testing.T) {
	day := Day{Number: 1, Part1: Solve(parseInt, double)}
	for _, failAfter := range []int{0, 1} {
		w := &failingWriter{writesLeft: failAfter}
		if err := day.Run(w, "1"); !errors.Is(err, errWrite) {
			t.Errorf("failing after %d writes: error = %v, want %v", failAfter, err, errWrite)
		}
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
