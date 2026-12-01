package aoctest

import (
	"testing"

	"github.com/amoilanen/advent-of-code-2026/inputs"
)

func Input(tb testing.TB, day int) string {
	tb.Helper()
	text, err := inputs.Input(day)
	if err != nil {
		tb.Fatal(err)
	}
	return text
}

func Example(tb testing.TB, day, n int) string {
	tb.Helper()
	text, err := inputs.Example(day, n)
	if err != nil {
		tb.Fatal(err)
	}
	return text
}
