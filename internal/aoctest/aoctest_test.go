package aoctest

import (
	"errors"
	"fmt"
	"testing"
)

// recorder is a testing.TB that records failures instead of stopping the test.
type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Helper()                        {}
func (r *recorder) Fatalf(format string, _ ...any) { r.failed = true }

func TestInput(t *testing.T) {
	if got := Input(t, 1); got == "" {
		t.Error("Input(t, 1) is empty")
	}
}

func TestExample(t *testing.T) {
	if got := Example(t, 1, 1); got == "" {
		t.Error("Example(t, 1, 1) is empty")
	}
}

func TestMissingFilesFail(t *testing.T) {
	for name, load := range map[string]func(testing.TB){
		"input":   func(tb testing.TB) { Input(tb, 99) },
		"example": func(tb testing.TB) { Example(tb, 1, 99) },
	} {
		r := &recorder{TB: t}
		load(r)
		if !r.failed {
			t.Errorf("missing %s did not fail the test", name)
		}
	}
}

func TestCheckErr(t *testing.T) {
	errWant := errors.New("want")
	tests := []struct {
		name     string
		err      error
		want     error
		wantFail bool
	}{
		{name: "no error expected and none returned", err: nil, want: nil},
		{name: "expected error returned", err: errWant, want: errWant},
		{name: "expected error returned wrapped", err: fmt.Errorf("context: %w", errWant), want: errWant},
		{name: "unexpected error", err: errWant, want: nil, wantFail: true},
		{name: "expected error missing", err: nil, want: errWant, wantFail: true},
		{name: "different error", err: errors.New("other"), want: errWant, wantFail: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &recorder{TB: t}
			CheckErr(r, tt.err, tt.want)
			if r.failed != tt.wantFail {
				t.Errorf("CheckErr(%v, %v) failed = %t, want %t", tt.err, tt.want, r.failed, tt.wantFail)
			}
		})
	}
}
