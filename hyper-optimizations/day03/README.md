# Day 3 Hyper-Optimized Version (Zero-Allocation AVX2 and amd64 Assembly)

## What Was Done

Both Part 1 and Part 2 now run in `amd64` assembly (`asm_amd64.s`) with **zero heap allocations (`0 B/op`, `0 allocs/op`)** in `Part1Int64` and `Part2Int64`, keeping portable `!amd64` fallbacks (`asm_generic.go`):

1. **Zero-heap single-pass Part 1 (`Part1Int64`, `0 B/op`, `0 allocs/op`)**:
   - Uses a single 1 KB stack buffer (`[256]int32`) per row, avoiding `treeCols`/`rowOffsets` heap allocations and copies.
   - Extracts tree columns with 32-byte AVX2 (`extractRowColsAVX2`) and counts squares immediately via `countLightRowAsm` (`CMPB` directly on L1-resident `input`). Falls back to `part1Fallback` (`O(T * sqrt(T))`) if any row exceeds `32` trees or `256` columns.
2. **Zero-heap bitmask-filtered Part 2 (`Part2Int64`, `0 B/op`, `0 allocs/op`)**:
   - Packs all `#` positions into a stack-allocated `[256][4]uint64` bitset (`8 KB`) using 32-byte AVX2 (`packRowBitsAVX2`) without extracting intermediate slices or spawning goroutines.
   - `part2BitmaskAsm` masks each lower row `r2` to the exact valid column interval `(c1, min(width-1, c1 + height - 1 - r2)]` and iterates only over valid set bits via `BSFQ` + `x & (x - 1)`, eliminating wasted checks on `c2 <= c1` and `r2 + dc >= height`.

## Benchmark Comparison

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) on a `140x140` grid (~10% trees):

| Implementation | Part 1 | Part 2 | Memory |
| --- | --- | --- | --- |
| Initial sparse Go | 98,145 ns/op | 2,022,216 ns/op | 1.1 KB P1 / 40.9 KB P2 |
| 64-bit bitset Go | 135,801 ns/op | - | 3.4 KB P1 |
| Optimized Go (`days/day03`) | 39,347 ns/op | 927,110 ns/op | 21.6 KB P1 / 41.9 KB P2 |
| Hyper-optimized (`Part1` / `Part2`) | 16,607 ns/op | 1,189,372 ns/op | 4-5 B/op, 1 allocs/op |
| Hyper-optimized (`Part1Int64` / `Part2Int64`) | 15,830 ns/op | 1,070,141 ns/op | 0 B/op, 0 allocs/op |

## Running

```powershell
go test -v ./hyper-optimizations/day03
go test "-bench=." -benchmem ./hyper-optimizations/day03
```
