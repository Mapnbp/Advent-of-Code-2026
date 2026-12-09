# Day 3: Foggy Forest

## Problem Summary

The Christmas train stops in a misty forest where the elves need to determine whether the area is a natural old-growth forest or an artificial plantation. Given a 2D grid of trees (`#`) and ground (`.`), Part 1 counts how many times four trees sit at the four corners of a grid-aligned square.

## Approach and Complexity

1. **Zero-copy grid metrics**: `gridMetrics` validates uniform row width and computes `(width, height, stride)` directly on `[]byte` without allocating a 2D grid.
2. **Heavy-light row decomposition (`O(R*C + T*sqrt(T))`)**:
   - Collect all `T` tree column indices into one flat `treeCols` slice indexed by `rowOffsets`.
   - Set `threshold = sqrt(T)`:
     - **Light rows** (`len(row) <= threshold`): enumerate column pairs `(c1, c2)` in that row and check `(r1 + side, c1)` and `(r1 + side, c2)` in `O(1)` directly on `input`, breaking early when `r1 + side >= height`. Total work across all light rows is `O(T * sqrt(T))`.
     - **Heavy rows** (`len(row) > threshold`): there are at most `sqrt(T)` such rows. For each heavy row `r1`, scan trees `c1` in each lower row `r2 > r1` (`side = r2 - r1`) and check the remaining 3 corners in `O(1)`, breaking early when `c1 + side >= width`. Total work across all heavy rows is `O(sqrt(T) * T) = O(T * sqrt(T))`.

- **Time Complexity**: `O(R * C + T * sqrt(T))` where `T` is the number of trees (`#`).
- **Space Complexity**: `O(R + T)` for `rowOffsets` and `treeCols`.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) on a `140x140` grid (~10% trees):

```text
BenchmarkPart1-8   29463   44596 ns/op   21636 B/op   3 allocs/op
```

## Running

```powershell
go test -v ./days/day03
go test "-bench=." -benchmem ./days/day03
go run ./cmd/aoc -day 3
```
