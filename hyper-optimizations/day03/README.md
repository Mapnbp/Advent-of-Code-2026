# Day 3 Hyper-Optimized Version (AVX2 and amd64 Assembly)

## What Was Done

This version moves the three hottest stages of Day 3 into `amd64` assembly (`asm_amd64.s`), keeping a portable `!amd64` fallback (`asm_generic.go`) and `Part1Int64`/`Part2Int64` entry points:

1. **32-byte AVX2 tree extraction (`extractRowColsAVX2`)**:
   - Loads 32 grid bytes at once via `VMOVDQU`, compares against `'#'` with `VPCMPEQB`, and extracts a 32-bit bitmask via `VPMOVMSKB`.
   - Empty 32-byte chunks (over 90% of a sparse forest) are skipped in one branch, while matching bits are extracted with `BSFL` and `x & (x - 1)` directly into `int32` column indices.
2. **Bounds-check-free Part 1 kernel (`countLightRowAsm`)**:
   - Processes light rows in `O(T * sqrt(T))` using `int32` column arrays, direct pointer arithmetic (`input + rBottom*stride`), and early exit when `r1 + side >= height`.
3. **Packed 64-bit coordinates + strided Part 2 kernel (`part2RangeAsm`)**:
   - Packs `(r << 32) | c` into a single `uint64`, halving memory footprint and cache traffic compared to 16-byte `int` pairs.
   - Loads both coordinates in one `MOVQ`, prunes on `r2 > r1 + c1` and `r2 + dc >= height`, and checks the remaining two corners directly against `input` without Go bounds checks across `GOMAXPROCS` strided workers.

## Benchmark Comparison

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) on a `140x140` grid (~10% trees):

| Implementation | Part 1 | Part 2 | Memory |
| --- | --- | --- | --- |
| Initial sparse Go | 98,145 ns/op | 2,022,216 ns/op | 1.1 KB P1 / 40.9 KB P2 |
| 64-bit bitset Go | 135,801 ns/op | - | 3.4 KB P1 |
| Optimized Go (`days/day03`) | 39,347 ns/op | 927,110 ns/op | 21.6 KB P1 / 41.9 KB P2 |
| Hyper-optimized (`Part1` / `Part2`) | 19,239 ns/op | 775,894 ns/op | 11.9 KB P1 / 22.0 KB P2 |
| Hyper-optimized (`Part1Int64` / `Part2Int64`) | 19,613 ns/op | 843,363 ns/op | 11.9 KB P1 / 21.9 KB P2 |

## Running

```powershell
go test -v ./hyper-optimizations/day03
go test "-bench=." -benchmem ./hyper-optimizations/day03
```
