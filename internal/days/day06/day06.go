package day06

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/amoilanen/advent-of-code-2026/internal/parse"
	"github.com/amoilanen/advent-of-code-2026/internal/puzzle"
)

const (
	// idSeparator separates a light from the lights it is connected to, as in "5-7,6,2".
	idSeparator = "-"
	// connectionSeparator separates the lights a light is connected to.
	connectionSeparator = ","
	// cornerConnections is how many lights a corner of the grid is connected to:
	// every other light of a grid of side at least 3 has 3 or 4 connections.
	cornerConnections = 2
	cornersPerGrid    = 4
	// part2Light is the light whose coordinates part 2 asks for.
	part2Light LightID = 2026
)

// puzzleAnchors orient the grid in part 2.
var puzzleAnchors = [3]Anchor{
	{Light: 1, At: Point{X: 47, Y: 30}},
	{Light: 2, At: Point{X: 29, Y: 59}},
	{Light: 3, At: Point{X: 56, Y: 35}},
}

var (
	errMissingSeparator = errors.New("missing dash after the light ID")
	errInvalidID        = errors.New("invalid light ID")
	errSelfConnection   = errors.New("light connected to itself")
	errNotSquare        = errors.New("number of lights is not a square")
	errNotGrid          = errors.New("wiring is not a square grid")
	errNoMiddle         = errors.New("grid of even side has no middle light")
	errUnknownLight     = errors.New("unknown light")
	errNoOrientation    = errors.New("no orientation of the grid puts every anchor light at its point")
	errAmbiguousAnchors = errors.New("anchor lights fit several orientations of the grid")
)

// LightID identifies a light of the grid.
type LightID int

// Wiring maps every light to the lights it is connected to. Connections go
// both ways, so each one is listed under both of its lights.
type Wiring map[LightID][]LightID

// Point is a position on the plane. In the layout of a grid, X is the column
// and Y the row of a light, both counted from 0.
type Point struct{ X, Y int }

// String formats the point as the puzzle expects its answer, such as "12,22".
func (p Point) String() string {
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

func (p Point) add(q Point) Point {
	return Point{X: p.X + q.X, Y: p.Y + q.Y}
}

func (p Point) sub(q Point) Point {
	return Point{X: p.X - q.X, Y: p.Y - q.Y}
}

// Anchor puts a light at a point of the plane.
type Anchor struct {
	Light LightID
	At    Point
}

// Puzzle returns the solution of day 6.
func Puzzle() puzzle.Day {
	return puzzle.Day{
		Number: 6,
		Part1:  puzzle.Solve(Parse, Part1),
		Part2:  puzzle.Solve(Parse, Part2),
	}
}

// Parse reads the instruction manual: one line per light, such as "5-7,6,2",
// for light 5 connected to lights 7, 6 and 2.
func Parse(input string) (Wiring, error) {
	wiring := make(Wiring)
	for i, line := range parse.Lines(input) {
		light, connected, err := parseLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		for _, other := range connected {
			wiring.connect(light, other)
		}
	}
	return wiring, nil
}

func parseLine(line string) (LightID, []LightID, error) {
	lightText, connectedText, ok := strings.Cut(line, idSeparator)
	if !ok {
		return 0, nil, errMissingSeparator
	}
	light, err := parseID(lightText)
	if err != nil {
		return 0, nil, err
	}
	connectedTexts := strings.Split(connectedText, connectionSeparator)
	connected := make([]LightID, len(connectedTexts))
	for i, text := range connectedTexts {
		other, err := parseID(text)
		if err != nil {
			return 0, nil, err
		}
		if other == light {
			return 0, nil, fmt.Errorf("%w: %d", errSelfConnection, light)
		}
		connected[i] = other
	}
	return light, connected, nil
}

// parseID reads a light ID, a non-empty run of decimal digits. Signs, which
// strconv.Atoi would accept, are rejected.
func parseID(text string) (LightID, error) {
	if text == "" || strings.ContainsFunc(text, isNotDigit) {
		return 0, fmt.Errorf("%w %q", errInvalidID, text)
	}
	id, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%w %q: %w", errInvalidID, text, err)
	}
	return LightID(id), nil
}

func isNotDigit(r rune) bool {
	return r < '0' || r > '9'
}

// connect wires two lights together, unless the manual already did.
func (w Wiring) connect(a, b LightID) {
	if slices.Contains(w[a], b) {
		return
	}
	w[a] = append(w[a], b)
	w[b] = append(w[b], a)
}

// Part1 returns the ID of the light in the middle of the grid.
//
// In a grid of side n, the light in column x and row y is x+y wires away from
// the corner (0, 0) and (n-1-x)+y wires away from the corner (n-1, 0). Both
// distances equal n-1 only if x = y = (n-1)/2, so the middle light is the
// light n-1 wires away from every corner.
func Part1(w Wiring) (LightID, error) {
	g, err := w.grid()
	if err != nil {
		return 0, err
	}
	if g.side%2 == 0 {
		return 0, fmt.Errorf("%w: side %d", errNoMiddle, g.side)
	}
	for light := range w {
		if g.isAtDistanceFromEveryCorner(light, g.side-1) {
			return light, nil
		}
	}
	return 0, fmt.Errorf("%w: no light %d wires away from every corner", errNotGrid, g.side-1)
}

// Part2 returns the coordinates of light 2026 once the grid is flipped,
// rotated and moved to put the anchor lights of the puzzle at their points.
func Part2(w Wiring) (Point, error) {
	return w.placedPosition(part2Light, puzzleAnchors)
}

// placedPosition returns where the light goes once the grid is flipped,
// rotated and moved to put every anchor light at its point. Exactly one
// orientation of the grid must fit the anchors: anchors along a single row,
// for one, fit a flip across that row as well.
func (w Wiring) placedPosition(light LightID, anchors [3]Anchor) (Point, error) {
	g, err := w.grid()
	if err != nil {
		return Point{}, err
	}
	if _, known := w[light]; !known {
		return Point{}, fmt.Errorf("%w %d", errUnknownLight, light)
	}
	fits := 0
	var placed Point
	for _, o := range g.orientations() {
		positions := g.layout(o)
		if offset, ok := positions.offsetFitting(anchors); ok {
			fits++
			placed = positions[light].add(offset)
		}
	}
	switch fits {
	case 0:
		return Point{}, errNoOrientation
	case 1:
		return placed, nil
	default:
		return Point{}, fmt.Errorf("%w: %d orientations fit", errAmbiguousAnchors, fits)
	}
}

// grid is the wiring of a square grid with what both parts need to know
// about it: its side, its corners, and how far each light is from each corner.
type grid struct {
	side       int
	corners    []LightID
	fromCorner map[LightID]map[LightID]int
}

// grid trusts the wiring to be a square grid, as the puzzle promises, and
// checks only what keeps the solution meaningful: n² lights and four corners,
// the only lights with two connections.
func (w Wiring) grid() (grid, error) {
	side, err := w.side()
	if err != nil {
		return grid{}, err
	}
	corners := w.corners()
	if len(corners) != cornersPerGrid {
		return grid{}, fmt.Errorf("%w: %d corners, want %d", errNotGrid, len(corners), cornersPerGrid)
	}
	fromCorner := make(map[LightID]map[LightID]int, len(corners))
	for _, corner := range corners {
		fromCorner[corner] = w.distancesFrom(corner)
	}
	return grid{side: side, corners: corners, fromCorner: fromCorner}, nil
}

// isAtDistanceFromEveryCorner reports whether the light is the given number
// of wires away from each corner. A light a corner does not reach reads as 0
// wires away, which is never the distance asked for, n-1 with n at least 2.
func (g grid) isAtDistanceFromEveryCorner(light LightID, distance int) bool {
	for _, corner := range g.corners {
		if g.fromCorner[corner][light] != distance {
			return false
		}
	}
	return true
}

// orientation fixes how the grid lies: corner origin at (0, 0) and corner
// along, next to it along a side, at (n-1, 0).
type orientation struct {
	origin, along LightID
}

// orientations returns the eight ways to lay out the grid: any of its four
// corners at (0, 0), with either of the two corners n-1 wires away from it
// at (n-1, 0); the opposite corner is 2(n-1) wires away.
func (g grid) orientations() []orientation {
	var orientations []orientation
	for _, origin := range g.corners {
		for _, along := range g.corners {
			if g.fromCorner[origin][along] == g.side-1 {
				orientations = append(orientations, orientation{origin: origin, along: along})
			}
		}
	}
	return orientations
}

// layout is the column and row of every light, both counted from 0.
type layout map[LightID]Point

// layout returns the position of every light in the orientation: the light at
// (x, y) is x+y wires away from origin and (n-1-x)+y wires away from along.
func (g grid) layout(o orientation) layout {
	fromOrigin, fromAlong := g.fromCorner[o.origin], g.fromCorner[o.along]
	positions := make(layout, len(fromOrigin))
	for light, distance := range fromOrigin {
		y := (distance + fromAlong[light] - (g.side - 1)) / 2
		positions[light] = Point{X: distance - y, Y: y}
	}
	return positions
}

// offsetFitting returns the offset that moves every anchor light from its
// position in the layout to its point, and reports whether there is one.
func (l layout) offsetFitting(anchors [3]Anchor) (Point, bool) {
	offset := anchors[0].At.sub(l[anchors[0].Light])
	for _, anchor := range anchors {
		position, known := l[anchor.Light]
		if !known || position.add(offset) != anchor.At {
			return Point{}, false
		}
	}
	return offset, true
}

// side returns the number of lights on each side of the square grid.
func (w Wiring) side() (int, error) {
	side := int(math.Round(math.Sqrt(float64(len(w)))))
	if side*side != len(w) {
		return 0, fmt.Errorf("%w: %d lights", errNotSquare, len(w))
	}
	return side, nil
}

// corners returns the lights connected to exactly two other lights, in
// increasing order, so that the orientations always come in the same order.
func (w Wiring) corners() []LightID {
	var corners []LightID
	for light, connected := range w {
		if len(connected) == cornerConnections {
			corners = append(corners, light)
		}
	}
	slices.Sort(corners)
	return corners
}

// distancesFrom returns the fewest wires between start and every light it is
// connected to, directly or through other lights. A breadth first search
// reaches the lights in increasing order of distance, so each light is first
// reached along a shortest path.
func (w Wiring) distancesFrom(start LightID) map[LightID]int {
	distances := map[LightID]int{start: 0}
	queue := []LightID{start}
	for len(queue) > 0 {
		light := queue[0]
		queue = queue[1:]
		for _, next := range w[light] {
			if _, reached := distances[next]; !reached {
				distances[next] = distances[light] + 1
				queue = append(queue, next)
			}
		}
	}
	return distances
}
