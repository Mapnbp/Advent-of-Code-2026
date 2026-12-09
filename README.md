# Advent of Code 2026 in Go

Optimal Go solutions for Advent of Code 2026, written with clean architecture, zero-allocation parsing where practical, unit tests, benchmarks, and notes on the story as it unfolds.

## Repository Structure

- [`days/`](days/) contains one directory per day (`day01`, `day02`, and so on) with the solution, tests, benchmarks, and a short technical write-up.
- [`hyper-optimizations/`](hyper-optimizations/) explores architecture-specific assembly kernels and low-level optimizations compared against the clean Go baseline.
- [`story/`](story/) holds the [edition narrative](story/README.md) and [chronological timeline](story/timeline.md) connecting each puzzle to the North Pole storyline.
- [`docs/`](docs/) covers [standard workflows](docs/workflows.md) and [Go patterns and optimization notes](docs/go-patterns.md).
- [`pkg/aoc/`](pkg/aoc/) provides shared byte-level parsing utilities and the day registry.
- [`cmd/aoc/`](cmd/aoc/) is a small CLI runner to execute and time any registered day.

## Running Solutions

```powershell
# Run all unit tests
go test ./...

# Run benchmarks with memory allocation stats
go test -bench=. -benchmem ./...

# Run a specific day (reads days/day01/input.txt by default)
go run ./cmd/aoc -day 1

# Run all registered days
go run ./cmd/aoc -all
```

## Progress

| Day | Title | Part 1 | Part 2 | Complexity | Solution Time (10.5k IDs) | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| [01](days/day01/) | Dusty Shed | Done | Done | O(N) time, O(U) space | ~0.077 ms (Go) / ~0.035 ms (asm, 0 allocs) | [Day 1](days/day01/README.md) / [Hyper](hyper-optimizations/day01/README.md) |
| [02](days/day02/) | Fulminating Farmland | Done | Done | O(N) time, O(1) space | ~0.004 ms (Go) / ~0.00017 ms (AVX2, 0 allocs) | [Day 2](days/day02/README.md) / [Hyper](hyper-optimizations/day02/README.md) |
| [03](days/day03/) | Foggy Forest | Done | Done | O(R*C + T*sqrt(T)) / O(T^2) | ~0.039 ms P1 / ~0.93 ms P2 (Go), ~0.016 ms P1 / ~1.07 ms P2 (AVX2, 0 allocs) | [Day 3](days/day03/README.md) / [Hyper](hyper-optimizations/day03/README.md) |
| [04](days/day04/) | Perilous Pier | Done | Done | O(n log n) worst-case (NTT) / O(n) L1d AVX2 | ~0.087 ms P1 / ~13.0 ms P2 (Go), ~0.026 ms P1 / ~0.058 ms P2 (SWAR+AVX2, 0 allocs) | [Day 4](days/day04/README.md) / [Hyper](hyper-optimizations/day04/README.md) |

### Day 1 Optimization Notes

For Day 1 (`10,500` IDs, `31,500` bytes in benchmark; `1,961` IDs, `7,844` bytes in `input.txt`), the `amd64` assembly version reaches the practical limit on x86-64 (`~34.7 us`, `0 B/op`, `0 allocs/op` via `Part1Int64`/`Part2Int64`). An `8 KB` stack array keeps all `N` counter increments inside L1 data cache, unrolled 1 to 3 digit parsing avoids loop and bounds checks, and scalar assembly outperforms AVX2 batching because variable-length tokens and random-index increments cannot be scatter-added in AVX2.
