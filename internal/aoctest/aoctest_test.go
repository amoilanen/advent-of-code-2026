package aoctest

import "testing"

// recorder is a testing.TB that records failures instead of stopping the test.
type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Helper()           {}
func (r *recorder) Fatal(args ...any) { r.failed = true }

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
