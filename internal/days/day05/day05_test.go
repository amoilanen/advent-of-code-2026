package day05

import (
	"maps"
	"slices"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []Button
		wantErr error
	}{
		{
			name:  "every kind of button",
			input: "[9] [*9] [/2] [1->9] [oct] [bksp]\n",
			want: []Button{
				appendDigits("9"), multiplyBy(9), divideBy(2),
				replaceDigits{from: "1", to: "9"}, toOctal{}, backspace{},
			},
		},
		{
			name:  "numbers with several digits",
			input: "[12] [*11] [/07] [10->0]",
			want: []Button{
				appendDigits("12"), multiplyBy(11), divideBy(7),
				replaceDigits{from: "10", to: "0"},
			},
		},
		{
			name:  "buttons on several lines",
			input: "[oct]\r\n[bksp]\r\n",
			want:  []Button{toOctal{}, backspace{}},
		},
		{name: "empty input", input: "", want: []Button{}},
		{name: "multiply by zero", input: "[*0]", want: []Button{multiplyBy(0)}},
		{name: "missing brackets", input: "9", wantErr: errMalformedButton},
		{name: "missing closing bracket", input: "[9", wantErr: errMalformedButton},
		{name: "missing opening bracket", input: "oct]", wantErr: errMalformedButton},
		{name: "unknown button", input: "[hex]", wantErr: errUnknownButton},
		{name: "empty button", input: "[]", wantErr: errUnknownButton},
		{name: "negative number", input: "[-3]", wantErr: errUnknownButton},
		{name: "multiply without factor", input: "[*]", wantErr: errInvalidNumber},
		{name: "multiply by negative", input: "[*-2]", wantErr: errInvalidNumber},
		{name: "divide by signed number", input: "[/+2]", wantErr: errInvalidNumber},
		{name: "divide by zero", input: "[/0]", wantErr: errDivisionByZero},
		{name: "replace without digits", input: "[->9]", wantErr: errInvalidNumber},
		{name: "replace with letters", input: "[1->x]", wantErr: errInvalidNumber},
		{name: "error after valid buttons", input: "[9] [oct] [/0]", wantErr: errDivisionByZero},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestApply(t *testing.T) {
	tests := []struct {
		name    string
		button  Button
		display int
		want    int
	}{
		{name: "append to zero replaces it", button: appendDigits("3"), display: 0, want: 3},
		{name: "append to a value", button: appendDigits("3"), display: 3, want: 33},
		{name: "append several digits", button: appendDigits("45"), display: 12, want: 1245},
		{name: "append zero to zero", button: appendDigits("0"), display: 0, want: 0},
		{name: "append zero", button: appendDigits("0"), display: 7, want: 70},
		{name: "multiply zero", button: multiplyBy(11), display: 0, want: 0},
		{name: "multiply", button: multiplyBy(11), display: 123, want: 1353},
		{name: "divide rounds down", button: divideBy(7), display: 118, want: 16},
		{name: "divide again", button: divideBy(7), display: 16, want: 2},
		{name: "divide to zero", button: divideBy(7), display: 6, want: 0},
		{name: "replace every occurrence", button: replaceDigits{from: "1", to: "8"}, display: 101, want: 808},
		{name: "replace zero", button: replaceDigits{from: "0", to: "8"}, display: 0, want: 8},
		{name: "replace absent digit", button: replaceDigits{from: "5", to: "8"}, display: 101, want: 101},
		{name: "replace drops leading zeros", button: replaceDigits{from: "1", to: "0"}, display: 12, want: 2},
		{name: "replace to all zeros", button: replaceDigits{from: "1", to: "0"}, display: 11, want: 0},
		{name: "replace several digits", button: replaceDigits{from: "12", to: "3"}, display: 1212, want: 33},
		{name: "octal", button: toOctal{}, display: 123, want: 173},
		{name: "octal again", button: toOctal{}, display: 173, want: 255},
		{name: "octal of zero", button: toOctal{}, display: 0, want: 0},
		{name: "octal of a single octal digit", button: toOctal{}, display: 7, want: 7},
		{name: "backspace", button: backspace{}, display: 26, want: 2},
		{name: "backspace single digit", button: backspace{}, display: 2, want: 0},
		{name: "backspace zero", button: backspace{}, display: 0, want: 0},
		{name: "result beyond four digits", button: multiplyBy(2), display: 8192, want: 16384},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.button.Apply(tt.display); got != tt.want {
				t.Errorf("%#v.Apply(%d) = %d, want %d", tt.button, tt.display, got, tt.want)
			}
		})
	}
}

func TestPress(t *testing.T) {
	tests := []struct {
		name    string
		button  Button
		display int
		want    int
	}{
		{name: "result with four digits", button: multiplyBy(2), display: 4096, want: 8192},
		{name: "result with five digits does nothing", button: multiplyBy(2), display: 8192, want: 8192},
		{name: "append up to the largest value", button: appendDigits("9"), display: 999, want: 9999},
		{name: "append beyond four digits does nothing", button: appendDigits("9"), display: 1000, want: 1000},
		{name: "replace beyond four digits does nothing", button: replaceDigits{from: "1", to: "99"}, display: 1111, want: 1111},
		{name: "octal beyond four digits does nothing", button: toOctal{}, display: 9999, want: 9999},
		{name: "backspace on four digits", button: backspace{}, display: 9999, want: 999},
		{name: "small values unaffected", button: divideBy(2), display: 9, want: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := press(tt.button, tt.display); got != tt.want {
				t.Errorf("press(%#v, %d) = %d, want %d", tt.button, tt.display, got, tt.want)
			}
		})
	}
}

func TestFewestPresses(t *testing.T) {
	tests := []struct {
		name    string
		buttons []Button
		// want maps every reachable value to its fewest presses; all other
		// values must be unreachable.
		want map[int]int
	}{
		{name: "no buttons", buttons: nil, want: map[int]int{0: 0}},
		{
			name:    "buttons that never leave zero",
			buttons: []Button{multiplyBy(5), backspace{}, toOctal{}},
			want:    map[int]int{0: 0},
		},
		{
			name:    "search ends at the four digit limit",
			buttons: []Button{appendDigits("1"), backspace{}},
			want:    map[int]int{0: 0, 1: 1, 11: 2, 111: 3, 1111: 4},
		},
		{
			name:    "shorter path through another button",
			buttons: []Button{appendDigits("3"), appendDigits("33")},
			want:    map[int]int{0: 0, 3: 1, 33: 1, 333: 2, 3333: 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fewestPresses(tt.buttons)
			if len(got) != maxDisplay+1 {
				t.Fatalf("fewestPresses(%v) has %d values, want %d", tt.buttons, len(got), maxDisplay+1)
			}
			reached := make(map[int]int)
			for value, presses := range got {
				if presses != unreachable {
					reached[value] = presses
				}
			}
			if !maps.Equal(reached, tt.want) {
				t.Errorf("fewestPresses(%v) reaches %v, want %v", tt.buttons, reached, tt.want)
			}
		})
	}
}

func TestSumReachableWithin(t *testing.T) {
	example := []Button{
		appendDigits("9"), multiplyBy(9), divideBy(2),
		replaceDigits{from: "1", to: "9"}, toOctal{}, backspace{},
	}
	tests := []struct {
		name       string
		buttons    []Button
		maxPresses int
		want       int
	}{
		{name: "no buttons", buttons: nil, maxPresses: anyNumberOfPresses, want: 0},
		{name: "no presses", buttons: example, maxPresses: 0, want: 0},
		{name: "one press", buttons: example, maxPresses: 1, want: 9},
		{name: "two presses", buttons: example, maxPresses: 2, want: 0 + 4 + 9 + 11 + 81 + 99},
		{
			name:       "three presses",
			buttons:    example,
			maxPresses: 3,
			want: 0 + 1 + 2 + 4 + 5 + 8 + 9 + 11 + 13 + 36 + 40 +
				49 + 81 + 89 + 99 + 119 + 121 + 143 + 729 + 819 + 891 + 999,
		},
		{name: "any number of presses", buttons: example, maxPresses: anyNumberOfPresses, want: 35332647},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sumReachableWithin(tt.buttons, tt.maxPresses); got != tt.want {
				t.Errorf("sumReachableWithin(%v, %d) = %d, want %d", tt.buttons, tt.maxPresses, got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name    string
		buttons []Button
		want    int
	}{
		{name: "no buttons", buttons: nil, want: 0},
		{name: "single append", buttons: []Button{appendDigits("2")}, want: 2 + 22 + 222},
		{name: "buttons that never leave zero", buttons: []Button{multiplyBy(5), backspace{}, toOctal{}}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part1(tt.buttons); got != tt.want {
				t.Errorf("Part1(%v) = %d, want %d", tt.buttons, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name    string
		buttons []Button
		want    int
	}{
		{name: "no buttons", buttons: nil, want: 0},
		{name: "single append", buttons: []Button{appendDigits("2")}, want: 2 + 22 + 222 + 2222},
		{
			// [1] and [*10] append a 1 or a 0, so they reach every number of
			// up to four digits made of ones and zeros, besides the initial 0.
			name:    "ones and zeros",
			buttons: []Button{appendDigits("1"), multiplyBy(10)},
			want: 1 +
				10 + 11 +
				100 + 101 + 110 + 111 +
				1000 + 1001 + 1010 + 1011 + 1100 + 1101 + 1110 + 1111,
		},
		{name: "buttons that never leave zero", buttons: []Button{multiplyBy(5), backspace{}, toOctal{}}, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Part2(tt.buttons); got != tt.want {
				t.Errorf("Part2(%v) = %d, want %d", tt.buttons, got, tt.want)
			}
		})
	}
}

func TestAnswers(t *testing.T) {
	day := Puzzle()
	tests := []struct {
		name  string
		part  puzzle.Part
		input string
		want  int
	}{
		{name: "part 1 example", part: day.Part1, input: aoctest.Example(t, 5, 1), want: 4268},
		{name: "part 1", part: day.Part1, input: aoctest.Input(t, 5), want: 22644},
		{name: "part 2 example", part: day.Part2, input: aoctest.Example(t, 5, 1), want: 35332647},
		{name: "part 2", part: day.Part2, input: aoctest.Input(t, 5), want: 39659180},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, nil)
			if got != tt.want {
				t.Errorf("answer = %v, want %d", got, tt.want)
			}
		})
	}
}

func TestPuzzle(t *testing.T) {
	day := Puzzle()
	if day.Number != 5 {
		t.Errorf("Number = %d, want 5", day.Number)
	}
	tests := []struct {
		name    string
		part    puzzle.Part
		input   string
		wantErr error
	}{
		{name: "part 1: malformed button", part: day.Part1, input: "[9] oct", wantErr: errMalformedButton},
		{name: "part 1: division by zero", part: day.Part1, input: "[/0]", wantErr: errDivisionByZero},
		{name: "part 2: malformed button", part: day.Part2, input: "[9] oct", wantErr: errMalformedButton},
		{name: "part 2: division by zero", part: day.Part2, input: "[/0]", wantErr: errDivisionByZero},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
		})
	}
}

func BenchmarkParts(b *testing.B) {
	buttons, err := Parse(aoctest.Input(b, 5))
	aoctest.CheckErr(b, err, nil)
	parts := []struct {
		name string
		part func([]Button) int
	}{
		{name: "part 1", part: Part1},
		{name: "part 2", part: Part2},
	}
	for _, p := range parts {
		b.Run(p.name, func(b *testing.B) {
			for b.Loop() {
				p.part(buttons)
			}
		})
	}
}
