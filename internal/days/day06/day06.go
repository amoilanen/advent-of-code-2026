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
)

var (
	errMissingSeparator = errors.New("missing dash after the light ID")
	errInvalidID        = errors.New("invalid light ID")
	errSelfConnection   = errors.New("light connected to itself")
	errNotSquare        = errors.New("number of lights is not a square")
	errNoMiddle         = errors.New("grid of even side has no middle light")
	errNotGrid          = errors.New("wiring is not a square grid")
)

// LightID identifies a light of the grid.
type LightID int

// Wiring maps every light to the lights it is connected to. Connections go
// both ways, so each one is listed under both of its lights.
type Wiring map[LightID][]LightID

// Puzzle returns the solution of day 6.
func Puzzle() puzzle.Day {
	return puzzle.Day{
		Number: 6,
		Part1:  puzzle.Solve(Parse, Part1),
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
// In a grid of side n, with rows and columns numbered from 0, the light in row
// r and column c is r+c wires away from the corner (0, 0) and r+(n-1-c) wires
// away from the corner (0, n-1). Both distances equal n-1 only if c = (n-1)/2
// and r = (n-1)/2, so the middle light is the single light n-1 wires away from
// every corner. The corners are the only lights with two connections, and
// breadth first searches from them find the distances, so neither the layout
// nor the orientation of the grid needs to be reconstructed.
func Part1(w Wiring) (LightID, error) {
	side, err := w.side()
	if err != nil {
		return 0, err
	}
	if side%2 == 0 {
		return 0, fmt.Errorf("%w: side %d", errNoMiddle, side)
	}
	corners := w.corners()
	if len(corners) != cornersPerGrid {
		return 0, fmt.Errorf("%w: %d corners, want %d", errNotGrid, len(corners), cornersPerGrid)
	}
	return w.lightAtDistanceFromAll(corners, side-1)
}

// side returns the number of lights on each side of the square grid.
func (w Wiring) side() (int, error) {
	side := int(math.Round(math.Sqrt(float64(len(w)))))
	if side*side != len(w) {
		return 0, fmt.Errorf("%w: %d lights", errNotSquare, len(w))
	}
	return side, nil
}

// corners returns the lights connected to exactly two other lights.
func (w Wiring) corners() []LightID {
	var corners []LightID
	for light, connected := range w {
		if len(connected) == cornerConnections {
			corners = append(corners, light)
		}
	}
	return corners
}

// lightAtDistanceFromAll returns the single light that is the given number of
// wires away from each of the sources.
func (w Wiring) lightAtDistanceFromAll(sources []LightID, distance int) (LightID, error) {
	distancesFromSources := make([]map[LightID]int, len(sources))
	for i, source := range sources {
		distancesFromSources[i] = w.distancesFrom(source)
	}
	var found []LightID
	for light := range w {
		if isAtDistanceFromAll(light, distance, distancesFromSources) {
			found = append(found, light)
		}
	}
	if len(found) != 1 {
		return 0, fmt.Errorf("%w: %d lights at distance %d from every corner, want 1", errNotGrid, len(found), distance)
	}
	return found[0], nil
}

func isAtDistanceFromAll(light LightID, distance int, distancesFromSources []map[LightID]int) bool {
	for _, distances := range distancesFromSources {
		if d, reached := distances[light]; !reached || d != distance {
			return false
		}
	}
	return true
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
