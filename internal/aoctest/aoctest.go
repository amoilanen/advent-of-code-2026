package aoctest

import (
	"errors"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/inputs"
)

func Input(tb testing.TB, day int) string {
	tb.Helper()
	text, err := inputs.Input(day)
	CheckErr(tb, err, nil)
	return text
}

func Example(tb testing.TB, day, n int) string {
	tb.Helper()
	text, err := inputs.Example(day, n)
	CheckErr(tb, err, nil)
	return text
}

// CheckErr stops the test unless errors.Is(err, want): a nil want expects no error.
func CheckErr(tb testing.TB, err, want error) {
	tb.Helper()
	if !errors.Is(err, want) {
		tb.Fatalf("error = %v, want %v", err, want)
	}
}
