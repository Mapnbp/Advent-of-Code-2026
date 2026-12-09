# Day 3: Foggy Forest

## Problem Summary

The Christmas train stops in a misty forest where the elves need to determine whether the area is a natural old-growth forest or an artificial plantation. Given a 2D grid of trees (`#`) and ground (`.`), Part 1 counts how many times four trees sit at the four corners of a grid-aligned square.

## Approach and Complexity

1. **Zero-copy grid indexing**: `gridMetrics` validates uniform row width and computes `(width, height, stride)` directly on the raw `[]byte` input without allocating a 2D slice.
2. **Sparse row-pair scan with early break**: For each row `r`, a single reusable slice `rowCols` collects the column indices of `'#'`. For each sorted pair `(c1, c2)` on row `r`, `side = c2 - c1`. If `r + side >= height`, the inner loop breaks immediately because subsequent `c2` values are even further right. Otherwise it checks `input[(r+side)*stride+c1] == '#'` and `input[(r+side)*stride+c2] == '#'`.

- **Time Complexity**: `O(R * C + sum_r(k_r^2))` where `k_r` is the number of trees in row `r` (far faster than `O(R * C * min(R, C))` on sparse grids).
- **Space Complexity**: `O(C)` for the single reusable `rowCols` buffer.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) on a `140x140` sparse grid (~10% trees):

```text
BenchmarkPart1-8   26702   98145 ns/op   1156 B/op   2 allocs/op
```

## Running

```powershell
go test -v ./days/day03
go test "-bench=." -benchmem ./days/day03
go run ./cmd/aoc -day 3
```
