# Day 3 Hyper-Optimized Version (AVX2 and amd64 Assembly)

## What Was Done

This version moves the hottest stages of Day 3 into `amd64` assembly (`asm_amd64.s`), keeping a portable `!amd64` fallback (`asm_generic.go`) and `Part1Int64`/`Part2Int64` entry points:

1. **Zero-heap single-pass Part 1 (`Part1Int64`, `0 B/op`, `0 allocs/op`)**:
   - Uses a single 1 KB stack buffer (`[256]int32`) per row, avoiding `treeCols`/`rowOffsets` heap allocations and copies.
   - Extracts tree columns with 32-byte AVX2 (`extractRowColsAVX2`) and counts squares immediately via `countLightRowAsm` (`CMPB` directly on L1-resident `input`). Falls back to `part1Fallback` (`O(T * sqrt(T))`) if any row exceeds `32` trees or `256` columns.
2. **Pooled Part 2 (`Part2Int64`, `~1.2 KB/op`)**:
   - Reuses the 1 KB stack row buffer during AVX2 extraction and pools the packed `uint64` (`(r<<32)|c`) slice via `sync.Pool`, cutting heap traffic by ~95%.
   - Runs `part2RangeAsm` across `GOMAXPROCS` strided workers without Go bounds checks.

## Benchmark Comparison

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) on a `140x140` grid (~10% trees):

| Implementation | Part 1 | Part 2 | Memory |
| --- | --- | --- | --- |
| Initial sparse Go | 98,145 ns/op | 2,022,216 ns/op | 1.1 KB P1 / 40.9 KB P2 |
| 64-bit bitset Go | 135,801 ns/op | - | 3.4 KB P1 |
| Optimized Go (`days/day03`) | 39,347 ns/op | 927,110 ns/op | 21.6 KB P1 / 41.9 KB P2 |
| Hyper-optimized (`Part1` / `Part2`) | 19,245 ns/op | 809,218 ns/op | 4 B P1 / 1.3 KB P2 |
| Hyper-optimized (`Part1Int64` / `Part2Int64`) | 16,848 ns/op | 733,278 ns/op | 0 B P1 (0 allocs) / 1.2 KB P2 |

## Running

```powershell
go test -v ./hyper-optimizations/day03
go test "-bench=." -benchmem ./hyper-optimizations/day03
```
