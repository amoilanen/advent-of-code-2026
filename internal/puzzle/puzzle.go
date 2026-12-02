package puzzle

import (
	"fmt"
	"io"
)

type Part func(input string) (any, error)

type Day struct {
	Number int
	Part1  Part
	Part2  Part // nil until the second part is solved
}

func Solve[T, R any](parse func(string) (T, error), solve func(T) (R, error)) Part {
	return func(input string) (any, error) {
		parsed, err := parse(input)
		if err != nil {
			return nil, fmt.Errorf("parsing input: %w", err)
		}
		answer, err := solve(parsed)
		if err != nil {
			return nil, err
		}
		return answer, nil
	}
}

// Infallible adapts a solution that cannot fail to the signature expected by
// Solve, so that it need not return an error that is always nil.
func Infallible[T, R any](solve func(T) R) func(T) (R, error) {
	return func(parsed T) (R, error) {
		return solve(parsed), nil
	}
}

func (d Day) Run(w io.Writer, input string) error {
	if _, err := fmt.Fprintf(w, "Day %d\n", d.Number); err != nil {
		return err
	}
	for i, part := range []Part{d.Part1, d.Part2} {
		if part == nil {
			continue
		}
		answer, err := part(input)
		if err != nil {
			return fmt.Errorf("day %d, part %d: %w", d.Number, i+1, err)
		}
		if _, err := fmt.Fprintf(w, "  Part %d: %v\n", i+1, answer); err != nil {
			return err
		}
	}
	return nil
}
