# Day 3: Foggy Forest

## Problem Summary

The Christmas train stops in a misty forest where the elves need to determine whether the area is a natural old-growth forest or an artificial plantation. Given a 2D grid of trees (`#`) and ground (`.`), we count squares formed by four trees at their corners:

- **Part 1**: Count only grid-aligned squares.
- **Part 2**: Count squares at any rotation.

## Approach and Complexity

1. **Zero-copy grid metrics**: `gridMetrics` validates uniform row width and computes `(width, height, stride)` directly on `[]byte` without allocating a 2D grid.
2. **Part 1 (`O(R*C + T*sqrt(T))` heavy-light decomposition)**: Collects all `T` tree column indices into one flat `treeCols` slice indexed by `rowOffsets`. Light rows (`<= sqrt(T)`) enumerate intra-row pairs, while heavy rows (`> sqrt(T)`) scan lower rows, guaranteeing `O(T * sqrt(T))` worst-case work.
3. **Part 2 (`O(R*C + T^2 / P)` parallel strided enumeration)**: Every square at any rotation has a unique directed edge `AB` with `dr = r2 - r1 >= 0` and `dc = c2 - c1 > 0`. Given `A = (r1, c1)` and `B = (r2, c2)` in row-major order, the remaining two corners are uniquely `(r1 + dc, c1 - dr)` and `(r2 + dc, c2 - dr)`. Bounds simplify to `r2 <= r1 + c1` (enabling early `break`) and `r2 + dc < height`. For `T >= 512`, work is distributed in strided fashion across `GOMAXPROCS` goroutines to balance the triangular loop evenly across CPU cores.

- **Space Complexity**: `O(R + T)` for Part 1, `O(T)` for Part 2.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) on a `140x140` grid (~10% trees):

```text
BenchmarkPart1-8   30462     46145 ns/op   21636 B/op    3 allocs/op
BenchmarkPart2-8    1155   1044058 ns/op   41973 B/op   21 allocs/op
```

## Running

```powershell
go test -v ./days/day03
go test "-bench=." -benchmem ./days/day03
go run ./cmd/aoc -day 3
```
