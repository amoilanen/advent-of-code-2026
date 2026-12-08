package day06

import (
	"maps"
	"slices"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

// squareGrid returns the wiring of a grid of the given side, with the lights
// numbered from 1 row by row.
func squareGrid(side int) Wiring {
	id := func(row, col int) LightID { return LightID(row*side + col + 1) }
	w := make(Wiring)
	for row := range side {
		for col := range side {
			if col+1 < side {
				w.connect(id(row, col), id(row, col+1))
			}
			if row+1 < side {
				w.connect(id(row, col), id(row+1, col))
			}
		}
	}
	return w
}

// wiringOf connects every pair of lights given.
func wiringOf(pairs ...[2]LightID) Wiring {
	w := make(Wiring)
	for _, p := range pairs {
		w.connect(p[0], p[1])
	}
	return w
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Wiring
		wantErr error
	}{
		{
			name:  "connections go both ways",
			input: "5-7,6\n7-8\n",
			want:  Wiring{5: {7, 6}, 7: {5, 8}, 6: {5}, 8: {7}},
		},
		{
			name:  "connection listed under both lights",
			input: "1-2\n2-1,3",
			want:  Wiring{1: {2}, 2: {1, 3}, 3: {2}},
		},
		{
			name:  "light listed on several lines",
			input: "1-2\n1-3",
			want:  Wiring{1: {2, 3}, 2: {1}, 3: {1}},
		},
		{name: "windows line endings", input: "1-2\r\n3-1\r\n", want: Wiring{1: {2, 3}, 2: {1}, 3: {1}}},
		{name: "IDs with leading zeros", input: "01-002", want: Wiring{1: {2}, 2: {1}}},
		{name: "empty input", input: "", want: Wiring{}},
		{name: "missing dash", input: "1-2\n12", wantErr: errMissingSeparator},
		{name: "missing light ID", input: "-2", wantErr: errInvalidID},
		{name: "no connections", input: "1-", wantErr: errInvalidID},
		{name: "empty connection", input: "1-2,,3", wantErr: errInvalidID},
		{name: "trailing comma", input: "1-2,", wantErr: errInvalidID},
		{name: "letters", input: "1-a", wantErr: errInvalidID},
		{name: "negative connection", input: "1--2", wantErr: errInvalidID},
		{name: "signed light ID", input: "+1-2", wantErr: errInvalidID},
		{name: "spaces", input: "1 - 2", wantErr: errInvalidID},
		{name: "ID out of range", input: "1-99999999999999999999", wantErr: errInvalidID},
		{name: "light connected to itself", input: "1-2,1", wantErr: errSelfConnection},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
			if !maps.EqualFunc(got, tt.want, slices.Equal) {
				t.Errorf("Parse(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestDistancesFrom(t *testing.T) {
	tests := []struct {
		name   string
		wiring Wiring
		start  LightID
		want   map[LightID]int
	}{
		{
			name:   "corner of a grid",
			wiring: squareGrid(3),
			start:  1,
			want:   map[LightID]int{1: 0, 2: 1, 4: 1, 3: 2, 5: 2, 7: 2, 6: 3, 8: 3, 9: 4},
		},
		{
			name:   "shortest way around a cycle",
			wiring: wiringOf([2]LightID{1, 2}, [2]LightID{2, 3}, [2]LightID{3, 4}, [2]LightID{4, 5}, [2]LightID{5, 1}),
			start:  1,
			want:   map[LightID]int{1: 0, 2: 1, 5: 1, 3: 2, 4: 2},
		},
		{
			name:   "unconnected lights are not reached",
			wiring: wiringOf([2]LightID{1, 2}, [2]LightID{3, 4}),
			start:  1,
			want:   map[LightID]int{1: 0, 2: 1},
		},
		{name: "light without connections", wiring: Wiring{}, start: 7, want: map[LightID]int{7: 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.wiring.distancesFrom(tt.start); !maps.Equal(got, tt.want) {
				t.Errorf("distancesFrom(%d) = %v, want %v", tt.start, got, tt.want)
			}
		})
	}
}

func TestCorners(t *testing.T) {
	tests := []struct {
		name   string
		wiring Wiring
		want   []LightID
	}{
		{name: "grid of side 3", wiring: squareGrid(3), want: []LightID{1, 3, 7, 9}},
		{name: "grid of side 6", wiring: squareGrid(6), want: []LightID{1, 6, 31, 36}},
		{name: "no lights", wiring: Wiring{}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.wiring.corners()
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("corners() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	// Four corners 1-4, each wired to both hubs 5 and 6, which also hold the
	// leaves 7, 8 and 9: every leaf is two wires away from every corner.
	ambiguous := wiringOf(
		[2]LightID{1, 5}, [2]LightID{2, 5}, [2]LightID{3, 5}, [2]LightID{4, 5},
		[2]LightID{1, 6}, [2]LightID{2, 6}, [2]LightID{3, 6}, [2]LightID{4, 6},
		[2]LightID{5, 7}, [2]LightID{5, 8}, [2]LightID{6, 9},
	)
	// Four corners on a cycle, apart from a star of five other lights.
	disconnected := wiringOf(
		[2]LightID{1, 2}, [2]LightID{2, 3}, [2]LightID{3, 4}, [2]LightID{4, 1},
		[2]LightID{5, 6}, [2]LightID{5, 7}, [2]LightID{5, 8}, [2]LightID{5, 9},
	)
	tests := []struct {
		name    string
		wiring  Wiring
		want    LightID
		wantErr error
	}{
		{name: "grid of side 3", wiring: squareGrid(3), want: 5},
		{name: "grid of side 5", wiring: squareGrid(5), want: 13},
		{name: "grid of side 41", wiring: squareGrid(41), want: 841},
		{name: "no lights", wiring: Wiring{}, wantErr: errNoMiddle},
		{name: "grid of even side", wiring: squareGrid(4), wantErr: errNoMiddle},
		{name: "number of lights not a square", wiring: wiringOf([2]LightID{1, 2}, [2]LightID{2, 3}), wantErr: errNotSquare},
		{
			name: "too many corners",
			wiring: wiringOf(
				[2]LightID{1, 2}, [2]LightID{2, 3}, [2]LightID{3, 4}, [2]LightID{4, 5},
				[2]LightID{5, 6}, [2]LightID{6, 7}, [2]LightID{7, 8}, [2]LightID{8, 9},
			),
			wantErr: errNotGrid,
		},
		{name: "several lights equally far from the corners", wiring: ambiguous, wantErr: errNotGrid},
		{name: "no light reaches every corner", wiring: disconnected, wantErr: errNotGrid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Part1(tt.wiring)
			aoctest.CheckErr(t, err, tt.wantErr)
			if got != tt.want {
				t.Errorf("Part1() = %d, want %d", got, tt.want)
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
		want  LightID
	}{
		{name: "part 1 example", part: day.Part1, input: aoctest.Example(t, 6, 1), want: 6},
		{name: "part 1", part: day.Part1, input: aoctest.Input(t, 6), want: 1500},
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
	if day.Number != 6 {
		t.Errorf("Number = %d, want 6", day.Number)
	}
	tests := []struct {
		name    string
		part    puzzle.Part
		input   string
		wantErr error
	}{
		{name: "part 1: missing dash", part: day.Part1, input: "1-2\n3", wantErr: errMissingSeparator},
		{name: "part 1: not a square", part: day.Part1, input: "1-2,3", wantErr: errNotSquare},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	wiring, err := Parse(aoctest.Input(b, 6))
	aoctest.CheckErr(b, err, nil)
	for b.Loop() {
		if _, err := Part1(wiring); err != nil {
			b.Fatal(err)
		}
	}
}
