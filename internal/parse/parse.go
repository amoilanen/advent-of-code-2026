package parse

import (
	"fmt"
	"strconv"
	"strings"
)

// Lines ignores trailing newlines and Windows line endings but keeps blank
// lines inside the input, as they often separate sections of a puzzle input.
func Lines(input string) []string {
	input = strings.TrimRight(input, "\r\n")
	if input == "" {
		return nil
	}
	lines := strings.Split(input, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines
}

func IntLines(input string) ([]int, error) {
	lines := Lines(input)
	nums := make([]int, 0, len(lines))
	for i, line := range lines {
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
