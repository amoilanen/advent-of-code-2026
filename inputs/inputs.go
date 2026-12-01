// Package inputs embeds the files of this directory, named after their day:
//
//	day01.txt           puzzle input of day 1
//	day01_example1.txt  first example from the description of day 1
//	day01_example2.txt  second example, if the day has several
package inputs

import (
	"embed"
	"fmt"
)

//go:embed *.txt
var files embed.FS

func Input(day int) (string, error) {
	return read(fmt.Sprintf("day%02d.txt", day))
}

// Example returns the n-th example of the day, counting from 1.
func Example(day, n int) (string, error) {
	return read(fmt.Sprintf("day%02d_example%d.txt", day, n))
}

func read(name string) (string, error) {
	data, err := files.ReadFile(name)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
