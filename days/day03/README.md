# Day 3: Foggy Forest

## Problem Summary

The Christmas train stops in a misty forest where the elves need to determine whether the area is a natural old-growth forest or an artificial plantation. Given a 2D grid of trees (`#`) and ground (`.`), Part 1 counts how many times four trees sit at the four corners of a grid-aligned square.

## Approach and Complexity

1. **Zero-copy grid metrics**: `gridMetrics` validates uniform row width and computes `(width, height, stride)` directly on `[]byte` without allocating a 2D slice.
2. **64-bit word-packed bitset + hardware `POPCNT`**: Each row is packed into `ceil(width / 64)` `uint64` words. For every pair of rows `(r1, r1 + side)`, `c1 = row1[w] & row2[w]` finds all columns with trees in both rows across 64 columns at once. Shifting `row1 & row2` right by `side` bits and intersecting with `c1` via `bits.OnesCount64` counts all squares of side `side` between those two rows in parallel, skipping words where `c1 == 0`.

- **Time Complexity**: `O(R * C + R * min(R, C) * (C / 64))` worst-case (a 64x reduction over `O(R * C * min(R, C))` on dense grids).
- **Space Complexity**: `O(R * (C / 64))` (`~3.4 KB` for a `140x140` grid).

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) on a `140x140` grid:

```text
BenchmarkPart1-8   9992   135801 ns/op   3460 B/op   2 allocs/op
```

## Running

```powershell
go test -v ./days/day03
go test "-bench=." -benchmem ./days/day03
go run ./cmd/aoc -day 3
```
