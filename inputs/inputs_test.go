package inputs_test

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/inputs"
	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
)

func TestInput(t *testing.T) {
	got, err := inputs.Input(1)
	aoctest.CheckErr(t, err, nil)
	if got == "" {
		t.Error("Input(1) is empty")
	}
}

func TestExample(t *testing.T) {
	got, err := inputs.Example(1, 1)
	aoctest.CheckErr(t, err, nil)
	if got == "" {
		t.Error("Example(1, 1) is empty")
	}
}

func TestMissingFiles(t *testing.T) {
	_, err := inputs.Input(99)
	aoctest.CheckErr(t, err, fs.ErrNotExist)
	_, err = inputs.Example(1, 99)
	aoctest.CheckErr(t, err, fs.ErrNotExist)
}

// TestFileNames guards against misnamed files, which would silently never be found.
func TestFileNames(t *testing.T) {
	valid := regexp.MustCompile(`^day\d{2}(_example\d+)?\.txt$`)
	names, err := filepath.Glob("*.txt")
	aoctest.CheckErr(t, err, nil)
	for _, name := range names {
		if !valid.MatchString(name) {
			t.Errorf("file %q does not follow the dayNN.txt / dayNN_exampleN.txt naming", name)
		}
	}
}
