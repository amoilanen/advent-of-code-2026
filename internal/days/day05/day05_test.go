package day05

import (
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

func TestPress(t *testing.T) {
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.button.Press(tt.display); got != tt.want {
				t.Errorf("%#v.Press(%d) = %d, want %d", tt.button, tt.display, got, tt.want)
			}
		})
	}
}

func TestReachable(t *testing.T) {
	example := []Button{
		appendDigits("9"), multiplyBy(9), divideBy(2),
		replaceDigits{from: "1", to: "9"}, toOctal{}, backspace{},
	}
	tests := []struct {
		name    string
		buttons []Button
		presses int
		want    []int
	}{
		{name: "no presses", buttons: example, presses: 0, want: []int{0}},
		{name: "no buttons", buttons: nil, presses: 3, want: []int{0}},
		{name: "one press", buttons: example, presses: 1, want: []int{0, 9}},
		{name: "two presses", buttons: example, presses: 2, want: []int{0, 4, 9, 11, 81, 99}},
		{
			name:    "three presses",
			buttons: example,
			presses: 3,
			want: []int{
				0, 1, 2, 4, 5, 8, 9, 11, 13, 36, 40,
				49, 81, 89, 99, 119, 121, 143, 729, 819, 891, 999,
			},
		},
		{
			name:    "value reached again with fewer presses left",
			buttons: []Button{appendDigits("1"), backspace{}},
			presses: 3,
			want:    []int{0, 1, 11, 111},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := reachable(tt.buttons, tt.presses); !slices.Equal(got, tt.want) {
				t.Errorf("reachable(%v, %d) = %v, want %v", tt.buttons, tt.presses, got, tt.want)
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
		})
	}
}
