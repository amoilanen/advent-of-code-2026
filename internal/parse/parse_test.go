package parse

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
)

func TestLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{name: "empty input", input: "", want: nil},
		{name: "only newlines", input: "\n\n", want: nil},
		{name: "single line without newline", input: "abc", want: []string{"abc"}},
		{name: "trailing newline is dropped", input: "a\nb\n", want: []string{"a", "b"}},
		{name: "windows line endings", input: "a\r\nb\r\n", want: []string{"a", "b"}},
		{name: "inner blank lines are kept", input: "a\n\nb", want: []string{"a", "", "b"}},
		{name: "leading whitespace is kept", input: "  a\n b", want: []string{"  a", " b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Lines(tt.input); !slices.Equal(got, tt.want) {
				t.Errorf("Lines(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestIntLines(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []int
		wantErr error
	}{
		{name: "empty input", input: "", want: []int{}},
		{name: "one number per line", input: "1\n-2\n30\n", want: []int{1, -2, 30}},
		{name: "surrounding spaces", input: " 7 \n8", want: []int{7, 8}},
		{name: "not a number", input: "1\nx\n3", wantErr: strconv.ErrSyntax},
		{name: "blank line", input: "1\n\n3", wantErr: strconv.ErrSyntax},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IntLines(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
			if !slices.Equal(got, tt.want) {
				t.Errorf("IntLines(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIntLinesReportsLineNumber(t *testing.T) {
	_, err := IntLines("1\nx\n3")
	if want := "line 2: "; err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("error = %v, want it to start with %q", err, want)
	}
}
