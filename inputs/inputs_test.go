package inputs

import (
	"errors"
	"io/fs"
	"regexp"
	"testing"
)

func TestInput(t *testing.T) {
	got, err := Input(1)
	if err != nil {
		t.Fatalf("Input(1) unexpected error: %v", err)
	}
	if got == "" {
		t.Error("Input(1) is empty")
	}
}

func TestExample(t *testing.T) {
	got, err := Example(1, 1)
	if err != nil {
		t.Fatalf("Example(1, 1) unexpected error: %v", err)
	}
	if got == "" {
		t.Error("Example(1, 1) is empty")
	}
}

func TestMissingFiles(t *testing.T) {
	if _, err := Input(99); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Input(99) error = %v, want %v", err, fs.ErrNotExist)
	}
	if _, err := Example(1, 99); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Example(1, 99) error = %v, want %v", err, fs.ErrNotExist)
	}
}

// TestFileNames guards against misnamed files, which would silently never be found.
func TestFileNames(t *testing.T) {
	valid := regexp.MustCompile(`^day\d{2}(_example\d+)?\.txt$`)
	entries, err := files.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !valid.MatchString(entry.Name()) {
			t.Errorf("file %q does not follow the dayNN.txt / dayNN_exampleN.txt naming", entry.Name())
		}
	}
}
