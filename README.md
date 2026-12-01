# Advent of Code 2026

Solutions to [Advent of Code 2026](https://adventofcode.com/2026) in Go.

## Usage

```bash
go run ./cmd/aoc2026          # answers for all solved days
go run ./cmd/aoc2026 -day 1   # answers for a single day

make test    # run the tests (with the race detector)
make cover   # per-function test coverage
make lint    # gofmt, go vet and staticcheck
```

## Layout

```text
cmd/aoc2026/          command line entry point and the list of solved days
inputs/               puzzle inputs and examples of all days, embedded with go:embed
    day01.txt         puzzle input of day 1
    day01_example1.txt  examples from the puzzle description of day 1
internal/days/dayNN/  solution of day NN and its tests
internal/puzzle/      common shape of a day's solution and how it is run
internal/parse/       helpers for reading puzzle inputs
internal/aoctest/     test helpers, e.g. loading inputs and examples in tests
```

## Adding a day

1. Save the puzzle input as `inputs/dayNN.txt` and the examples as
   `inputs/dayNN_example1.txt`, `inputs/dayNN_example2.txt`, ...
2. Create `internal/days/dayNN/dayNN.go` exposing `Parse`, `Part1`, `Part2` and a
   `Puzzle()` function that wires them together with `puzzle.Solve`, plus
   `dayNN_test.go` using `aoctest.Example` and `aoctest.Input`.
3. Register `dayNN.Puzzle()` in `cmd/aoc2026/days.go`.

## License

MIT License - see [LICENSE](LICENSE).
