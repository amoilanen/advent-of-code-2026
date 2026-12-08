package day05

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

// Labels of the buttons, as written between the brackets.
const (
	octalLabel       = "oct"
	backspaceLabel   = "bksp"
	multiplyPrefix   = "*"
	dividePrefix     = "/"
	replaceSeparator = "->"
)

const (
	// initialDisplay is the value the screen shows before any button is pressed.
	initialDisplay = 0
	// maxDisplay is the largest value the four digit screen shows.
	maxDisplay = 9999
	// part1Presses is how many buttons the Elves are willing to press in part 1.
	part1Presses = 3
	// anyNumberOfPresses is how many buttons the Elves press in part 2.
	anyNumberOfPresses = math.MaxInt
	// unreachable marks the values no sequence of presses brings on the screen.
	unreachable = -1
	octalBase   = 8
	decimalBase = 10
)

var (
	errMalformedButton = errors.New("button not enclosed in brackets")
	errUnknownButton   = errors.New("unknown button")
	errInvalidNumber   = errors.New("invalid number")
	errDivisionByZero  = errors.New("division by zero")
)

// Button is a button of the microwave. Apply returns the value pressing it
// computes from the displayed value, which may have more digits than the
// screen shows; see press. Values are never negative.
type Button interface {
	Apply(display int) int
}

// appendDigits is the button [A]: it writes the digits A after the displayed
// value, or in place of it when the screen shows 0.
type appendDigits string

func (digits appendDigits) Apply(display int) int {
	if display == 0 {
		return decimalValue(string(digits))
	}
	return decimalValue(strconv.Itoa(display) + string(digits))
}

// multiplyBy is the button [*A].
type multiplyBy int

func (factor multiplyBy) Apply(display int) int {
	return display * int(factor)
}

// divideBy is the button [/A]: it divides rounding down, which integer
// division does for values that are never negative.
type divideBy int

func (divisor divideBy) Apply(display int) int {
	return display / int(divisor)
}

// replaceDigits is the button [A->B]: it replaces every A in the digits of the
// displayed value with B. Leading zeros the replacement may produce are not
// part of the value, so "[1->0]" turns 12 into 2.
type replaceDigits struct {
	from, to string
}

func (r replaceDigits) Apply(display int) int {
	return decimalValue(strings.ReplaceAll(strconv.Itoa(display), r.from, r.to))
}

// toOctal is the button [oct]: it reads the octal digits of the displayed value
// as a decimal number.
type toOctal struct{}

func (toOctal) Apply(display int) int {
	return decimalValue(strconv.FormatInt(int64(display), octalBase))
}

// backspace is the button [bksp]: it drops the last digit by dividing by ten,
// which also turns a single digit value into 0, as the button does.
type backspace struct{}

func (backspace) Apply(display int) int {
	return display / decimalBase
}

// press returns the value the screen shows after pressing the button. The
// screen shows at most four digits, so a press that would show more does
// nothing.
func press(button Button, display int) int {
	if shown := button.Apply(display); shown <= maxDisplay {
		return shown
	}
	return display
}

// Puzzle returns the solution of day 5.
func Puzzle() puzzle.Day {
	return puzzle.Day{
		Number: 5,
		Part1:  puzzle.Solve(Parse, puzzle.Infallible(Part1)),
		Part2:  puzzle.Solve(Parse, puzzle.Infallible(Part2)),
	}
}

// Parse reads the buttons of the microwave, separated by whitespace, such as
// "[9] [*9] [/2] [1->9] [oct] [bksp]".
func Parse(input string) ([]Button, error) {
	labels := strings.Fields(input)
	buttons := make([]Button, len(labels))
	for i, label := range labels {
		button, err := parseButton(label)
		if err != nil {
			return nil, fmt.Errorf("button %d %q: %w", i+1, label, err)
		}
		buttons[i] = button
	}
	return buttons, nil
}

func parseButton(bracketed string) (Button, error) {
	label, hasOpening := strings.CutPrefix(bracketed, "[")
	label, hasClosing := strings.CutSuffix(label, "]")
	if !hasOpening || !hasClosing {
		return nil, errMalformedButton
	}

	if label == octalLabel {
		return toOctal{}, nil
	}
	if label == backspaceLabel {
		return backspace{}, nil
	}
	if factor, ok := strings.CutPrefix(label, multiplyPrefix); ok {
		return parseMultiplyBy(factor)
	}
	if divisor, ok := strings.CutPrefix(label, dividePrefix); ok {
		return parseDivideBy(divisor)
	}
	if from, to, ok := strings.Cut(label, replaceSeparator); ok {
		if !isNumber(from) || !isNumber(to) {
			return nil, errInvalidNumber
		}
		return replaceDigits{from: from, to: to}, nil
	}
	if isNumber(label) {
		return appendDigits(label), nil
	}
	return nil, errUnknownButton
}

func parseMultiplyBy(text string) (Button, error) {
	factor, err := parseNumber(text)
	if err != nil {
		return nil, err
	}
	return multiplyBy(factor), nil
}

func parseDivideBy(text string) (Button, error) {
	divisor, err := parseNumber(text)
	if err != nil {
		return nil, err
	}
	if divisor == 0 {
		return nil, errDivisionByZero
	}
	return divideBy(divisor), nil
}

// parseNumber reads a non-negative decimal number, rejecting signs, which
// strconv.Atoi would accept.
func parseNumber(text string) (int, error) {
	if !isNumber(text) {
		return 0, errInvalidNumber
	}
	return strconv.Atoi(text)
}

// isNumber reports whether text is a non-empty run of decimal digits.
func isNumber(text string) bool {
	return text != "" && !strings.ContainsFunc(text, func(r rune) bool {
		return r < '0' || r > '9'
	})
}

// decimalValue returns the value of a run of decimal digits.
//
// Like multiplyBy, it assumes the value fits into an int, which values computed
// from the at most four digits on the screen do, unless a button holds a
// number of absurdly many digits.
func decimalValue(digits string) int {
	value := 0
	for _, digit := range digits {
		value = value*decimalBase + int(digit-'0')
	}
	return value
}

// Part1 returns the sum of all distinct values the screen can show after at
// most three button presses.
func Part1(buttons []Button) int {
	return sumReachableWithin(buttons, part1Presses)
}

// Part2 returns the sum of all distinct values the screen can show after any
// number of button presses.
func Part2(buttons []Button) int {
	return sumReachableWithin(buttons, anyNumberOfPresses)
}

// sumReachableWithin returns the sum of all distinct values the screen can
// show after at most maxPresses button presses.
func sumReachableWithin(buttons []Button, maxPresses int) int {
	sum := 0
	for value, presses := range fewestPresses(buttons) {
		if presses != unreachable && presses <= maxPresses {
			sum += value
		}
	}
	return sum
}

// fewestPresses returns, indexed by every value the screen can show, the
// fewest button presses that bring the value on the screen, starting from
// initialDisplay, or unreachable if no presses do.
//
// The values form a graph, with an edge from each value to the value every
// button turns it into, and the fewest presses are the shortest paths from
// initialDisplay. A breadth first search finds them: the queue holds the values
// in the order they were first reached, so in increasing order of presses, and
// a value is reached first along a shortest path. Only a newly reached value is
// queued, so the search visits each of the at most 10000 values of the screen
// once and ends when no unvisited value is reachable any more.
func fewestPresses(buttons []Button) []int {
	presses := slices.Repeat([]int{unreachable}, maxDisplay+1)
	presses[initialDisplay] = 0
	queue := []int{initialDisplay}
	for len(queue) > 0 {
		display := queue[0]
		queue = queue[1:]
		for _, button := range buttons {
			shown := press(button, display)
			if presses[shown] == unreachable {
				presses[shown] = presses[display] + 1
				queue = append(queue, shown)
			}
		}
	}
	return presses
}
