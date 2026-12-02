# Standard Workflows

This guide describes the standard workflow for solving, testing, benchmarking, and documenting each day of Advent of Code 2026.

## Per-Day Layout

Each day lives in `days/dayXX/` (for example, `days/day01/`) and contains:

- `solution.go`: Clean, separated parsing and domain logic implementing `aoc.Solver`, registered in `init()`.
- `solution_test.go`: Table-driven unit tests covering official examples and edge cases, plus `BenchmarkPart1` and `BenchmarkPart2`.
- `README.md`: Problem summary, complexity analysis, Go implementation notes, and observed benchmark numbers.
- `input.txt` (ignored by Git): Personal puzzle input.
- `example.txt` (optional): Public example input for reproducible tests.

## Adding a New Day

1. Create `days/dayXX/` with `solution.go`, `solution_test.go`, and `README.md`.
2. Register the package with a blank import in `cmd/aoc/main.go`.
3. Write failing tests from the puzzle examples first, then implement the solution.
4. Verify correctness and static checks:
   ```powershell
   go test -v ./days/dayXX/...
   go vet ./...
   ```
5. Run against your personal input:
   ```powershell
   go run ./cmd/aoc -day XX
   ```
6. Measure speed and allocations:
   ```powershell
   go test -bench=. -benchmem ./days/dayXX/...
   ```
7. Profile bottlenecks when needed:
   ```powershell
   go test -bench=BenchmarkPart2 -cpuprofile=cpu.out -memprofile=mem.out ./days/dayXX/...
   go tool pprof -top cpu.out
   ```
8. Update `days/dayXX/README.md`, `story/README.md`, `story/timeline.md`, and the root `README.md`, committing each logical milestone with Conventional Commits.
