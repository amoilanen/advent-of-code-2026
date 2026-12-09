package day06

import (
	"maps"
	"slices"
	"testing"

	"github.com/amoilanen/advent-of-code-2026/internal/aoctest"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

// wire connects two lights.
type wire [2]LightID

// wiringOf connects the lights of every wire.
func wiringOf(wires ...wire) Wiring {
	w := make(Wiring)
	for _, wr := range wires {
		w.connect(wr[0], wr[1])
	}
	return w
}

// squareGrid returns the wiring of a grid of the given side, with the lights
// numbered from 1 row by row.
func squareGrid(side int) Wiring {
	w := make(Wiring)
	for light, position := range gridPositions(side) {
		if position.X+1 < side {
			w.connect(light, light+1)
		}
		if position.Y+1 < side {
			w.connect(light, light+LightID(side))
		}
	}
	return w
}

// gridPositions returns the positions of the lights of squareGrid(side).
func gridPositions(side int) map[LightID]Point {
	positions := make(map[LightID]Point, side*side)
	for i := range side * side {
		positions[LightID(i+1)] = Point{X: i % side, Y: i / side}
	}
	return positions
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
			wiring: wiringOf(wire{1, 2}, wire{2, 3}, wire{3, 4}, wire{4, 5}, wire{5, 1}),
			start:  1,
			want:   map[LightID]int{1: 0, 2: 1, 5: 1, 3: 2, 4: 2},
		},
		{
			name:   "unconnected lights are not reached",
			wiring: wiringOf(wire{1, 2}, wire{3, 4}),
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
		{name: "every light of a cycle", wiring: wiringOf(wire{9, 4}, wire{4, 7}, wire{7, 9}), want: []LightID{4, 7, 9}},
		{name: "no lights", wiring: Wiring{}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.wiring.corners(); !slices.Equal(got, tt.want) {
				t.Errorf("corners() = %v, want %v", got, tt.want)
			}
		})
	}
}

// pathOfNine wires lights 1 to 9 in a row: nine lights, but seven corners.
var pathOfNine = wiringOf(
	wire{1, 2}, wire{2, 3}, wire{3, 4}, wire{4, 5},
	wire{5, 6}, wire{6, 7}, wire{7, 8}, wire{8, 9},
)

func TestGrid(t *testing.T) {
	tests := []struct {
		name        string
		wiring      Wiring
		wantSide    int
		wantCorners []LightID
		wantErr     error
	}{
		{name: "grid of side 2", wiring: squareGrid(2), wantSide: 2, wantCorners: []LightID{1, 2, 3, 4}},
		{name: "grid of side 5", wiring: squareGrid(5), wantSide: 5, wantCorners: []LightID{1, 5, 21, 25}},
		{name: "number of lights not a square", wiring: wiringOf(wire{1, 2}, wire{2, 3}), wantErr: errNotSquare},
		{name: "too many corners", wiring: pathOfNine, wantErr: errNotGrid},
		{name: "single light", wiring: Wiring{5: nil}, wantErr: errNotGrid},
		{name: "no lights", wiring: Wiring{}, wantErr: errNotGrid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.wiring.grid()
			aoctest.CheckErr(t, err, tt.wantErr)
			if got.side != tt.wantSide || !slices.Equal(got.corners, tt.wantCorners) {
				t.Errorf("grid() = side %d, corners %v, want side %d, corners %v",
					got.side, got.corners, tt.wantSide, tt.wantCorners)
			}
			for _, corner := range got.corners {
				if want := tt.wiring.distancesFrom(corner); !maps.Equal(got.fromCorner[corner], want) {
					t.Errorf("grid() fromCorner[%d] = %v, want %v", corner, got.fromCorner[corner], want)
				}
			}
		})
	}
}

func TestOrientations(t *testing.T) {
	// orientationsPerGrid is how many ways a square fits its place when
	// rotated and flipped.
	const orientationsPerGrid = 8
	example, err := Parse(aoctest.Example(t, 6, 1))
	aoctest.CheckErr(t, err, nil)
	tests := []struct {
		name   string
		wiring Wiring
		// wantFirst is the first layout, which puts the corner of the
		// smallest ID at (0, 0) and the next corner along a side at (n-1, 0).
		wantFirst layout
	}{
		{name: "grid of side 2", wiring: squareGrid(2), wantFirst: gridPositions(2)},
		{name: "grid of side 4", wiring: squareGrid(4), wantFirst: gridPositions(4)},
		{
			// Corner 2 goes at (0, 0) and corner 4, along the top side, at
			// (2, 0), which mirrors the picture of the puzzle.
			name:   "example",
			wiring: example,
			wantFirst: layout{
				2: {X: 0, Y: 0}, 9: {X: 1, Y: 0}, 4: {X: 2, Y: 0},
				5: {X: 0, Y: 1}, 6: {X: 1, Y: 1}, 1: {X: 2, Y: 1},
				7: {X: 0, Y: 2}, 8: {X: 1, Y: 2}, 3: {X: 2, Y: 2},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, err := tt.wiring.grid()
			aoctest.CheckErr(t, err, nil)
			orientations := g.orientations()
			if len(orientations) != orientationsPerGrid {
				t.Fatalf("orientations() = %v, want %d of them", orientations, orientationsPerGrid)
			}
			layouts := make([]layout, len(orientations))
			for i, o := range orientations {
				layouts[i] = g.layout(o)
				for j := range i {
					if maps.Equal(layouts[i], layouts[j]) {
						t.Errorf("orientations %v and %v give the same layout", orientations[j], o)
					}
				}
			}
			if !maps.Equal(layouts[0], tt.wantFirst) {
				t.Errorf("layout(%v) = %v, want %v", orientations[0], layouts[0], tt.wantFirst)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name    string
		wiring  Wiring
		want    LightID
		wantErr error
	}{
		{name: "grid of side 3", wiring: squareGrid(3), want: 5},
		{name: "grid of side 5", wiring: squareGrid(5), want: 13},
		{name: "grid of side 41", wiring: squareGrid(41), want: 841},
		{name: "grid of even side", wiring: squareGrid(4), wantErr: errNoMiddle},
		{name: "number of lights not a square", wiring: wiringOf(wire{1, 2}, wire{2, 3}), wantErr: errNotSquare},
		{name: "too many corners", wiring: pathOfNine, wantErr: errNotGrid},
		{
			// Four corners on a cycle, apart from a star of five other lights.
			name: "no light equally far from every corner",
			wiring: wiringOf(
				wire{1, 2}, wire{2, 3}, wire{3, 4}, wire{4, 1},
				wire{5, 6}, wire{5, 7}, wire{5, 8}, wire{5, 9},
			),
			wantErr: errNotGrid,
		},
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

func TestPlacedPosition(t *testing.T) {
	example, err := Parse(aoctest.Example(t, 6, 1))
	aoctest.CheckErr(t, err, nil)
	exampleAnchors := [3]Anchor{
		{Light: 1, At: Point{X: 11, Y: 20}},
		{Light: 2, At: Point{X: 10, Y: 22}},
		{Light: 3, At: Point{X: 12, Y: 20}},
	}
	// Lights 1, 2 and 4 of a grid of side 3 are at (0, 0), (1, 0) and (0, 1).
	gridAnchors := func(at1, at2, at4 Point) [3]Anchor {
		return [3]Anchor{{Light: 1, At: at1}, {Light: 2, At: at2}, {Light: 4, At: at4}}
	}
	asItIs := gridAnchors(Point{X: 0, Y: 0}, Point{X: 1, Y: 0}, Point{X: 0, Y: 1})
	tests := []struct {
		name    string
		wiring  Wiring
		light   LightID
		anchors [3]Anchor
		want    Point
		wantErr error
	}{
		{name: "example", wiring: example, light: 7, anchors: exampleAnchors, want: Point{X: 12, Y: 22}},
		{name: "example anchor", wiring: example, light: 2, anchors: exampleAnchors, want: Point{X: 10, Y: 22}},
		{name: "layout as it is", wiring: squareGrid(3), light: 9, anchors: asItIs, want: Point{X: 2, Y: 2}},
		{
			name:    "moved",
			wiring:  squareGrid(3),
			light:   9,
			anchors: gridAnchors(Point{X: -5, Y: 7}, Point{X: -4, Y: 7}, Point{X: -5, Y: 8}),
			want:    Point{X: -3, Y: 9},
		},
		{
			name:    "rotated a quarter",
			wiring:  squareGrid(3),
			light:   3,
			anchors: gridAnchors(Point{X: 0, Y: 0}, Point{X: 0, Y: 1}, Point{X: -1, Y: 0}),
			want:    Point{X: 0, Y: 2},
		},
		{
			name:    "rotated a half",
			wiring:  squareGrid(3),
			light:   6,
			anchors: gridAnchors(Point{X: 0, Y: 0}, Point{X: -1, Y: 0}, Point{X: 0, Y: -1}),
			want:    Point{X: -2, Y: -1},
		},
		{
			name:    "flipped",
			wiring:  squareGrid(3),
			light:   9,
			anchors: gridAnchors(Point{X: 0, Y: 0}, Point{X: 1, Y: 0}, Point{X: 0, Y: -1}),
			want:    Point{X: 2, Y: -2},
		},
		{
			name:    "flipped across the diagonal",
			wiring:  squareGrid(3),
			light:   3,
			anchors: gridAnchors(Point{X: 0, Y: 0}, Point{X: 0, Y: 1}, Point{X: 1, Y: 0}),
			want:    Point{X: 0, Y: 2},
		},
		{name: "not a grid", wiring: pathOfNine, light: 1, anchors: asItIs, wantErr: errNotGrid},
		{name: "unknown light", wiring: squareGrid(3), light: 10, anchors: asItIs, wantErr: errUnknownLight},
		{
			name:    "unknown anchor light",
			wiring:  squareGrid(3),
			light:   1,
			anchors: [3]Anchor{{Light: 1}, {Light: 2, At: Point{X: 1}}, {Light: 10, At: Point{Y: 1}}},
			wantErr: errNoOrientation,
		},
		{
			name:    "scaled",
			wiring:  squareGrid(3),
			light:   1,
			anchors: gridAnchors(Point{X: 0, Y: 0}, Point{X: 2, Y: 0}, Point{X: 0, Y: 2}),
			wantErr: errNoOrientation,
		},
		{
			name:    "rotated by 45 degrees",
			wiring:  squareGrid(3),
			light:   1,
			anchors: gridAnchors(Point{X: 0, Y: 0}, Point{X: 1, Y: 1}, Point{X: -1, Y: 1}),
			wantErr: errNoOrientation,
		},
		{
			// A flip across the top row keeps lights 1, 2 and 3 in place
			// but moves light 9.
			name:    "anchors on one row",
			wiring:  squareGrid(3),
			light:   9,
			anchors: [3]Anchor{{Light: 1}, {Light: 2, At: Point{X: 1}}, {Light: 3, At: Point{X: 2}}},
			wantErr: errAmbiguousAnchors,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.wiring.placedPosition(tt.light, tt.anchors)
			aoctest.CheckErr(t, err, tt.wantErr)
			if got != tt.want {
				t.Errorf("placedPosition(%d) = %v, want %v", tt.light, got, tt.want)
			}
		})
	}
}

func TestPointString(t *testing.T) {
	tests := []struct {
		name  string
		point Point
		want  string
	}{
		{name: "positive", point: Point{X: 12, Y: 22}, want: "12,22"},
		{name: "negative", point: Point{X: -3, Y: 0}, want: "-3,0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.point.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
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
		want  any
	}{
		{name: "part 1 example", part: day.Part1, input: aoctest.Example(t, 6, 1), want: LightID(6)},
		{name: "part 1", part: day.Part1, input: aoctest.Input(t, 6), want: LightID(1500)},
		{name: "part 2", part: day.Part2, input: aoctest.Input(t, 6), want: Point{X: 27, Y: 44}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, nil)
			if got != tt.want {
				t.Errorf("answer = %v, want %v", got, tt.want)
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
		{name: "part 2: missing dash", part: day.Part2, input: "1-2\n3", wantErr: errMissingSeparator},
		{name: "part 2: no light 2026", part: day.Part2, input: aoctest.Example(t, 6, 1), wantErr: errUnknownLight},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.part(tt.input)
			aoctest.CheckErr(t, err, tt.wantErr)
		})
	}
}

func BenchmarkParts(b *testing.B) {
	wiring, err := Parse(aoctest.Input(b, 6))
	aoctest.CheckErr(b, err, nil)
	parts := []struct {
		name string
		part func(Wiring) (any, error)
	}{
		{name: "part 1", part: func(w Wiring) (any, error) { return Part1(w) }},
		{name: "part 2", part: func(w Wiring) (any, error) { return Part2(w) }},
	}
	for _, p := range parts {
		b.Run(p.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := p.part(wiring); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
