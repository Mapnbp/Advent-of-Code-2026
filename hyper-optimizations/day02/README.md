# Day 2 Hyper-Optimized Version (AVX2 SIMD for Both Parts)

## What Was Done

This version eliminates the loop-carried dependency of Part 1 and vectorizes both Part 1 and Part 2 into 32-byte AVX2 SIMD pipelines in `asm_amd64.s`, with a portable `!amd64` fallback (`asm_generic.go`) and zero-allocation numeric entry points (`Part1Int64` and `Part2Int64`).

1. **Part 1 (`part1Asm`): Dependency-broken 32-byte AVX2 pipeline**:
   - **Key insight**: In Part 1, `pos` at step `i` is always `input[i-1]` (or `'r'` for `i = 0`). There is no true loop-carried dependency across distant steps, so all 32 transitions `(input[i-1], input[i])` in a 32-byte window are independent.
   - **Zero-memory register LUT**: The ASCII bytes `b, g, o, r, v, y` have unique bit triples `(b >> 2) & 7`, allowing `VPSRLW` + `VPAND` + `VPSHUFB` to both validate all 32 bytes (`VPCMPEQB` + `VPMOVMSKB`) and map them to `0..5` in registers without touching the 256-byte memory table inside the vector loop.
   - **Branchless SIMD step**: `VPSUBB` + `VPCMPGTB` + `VPANDN` + `VPADDB` computes all 32 distances (`1..6`) in parallel, summed via `VPSADBW` + `VPADDQ`.

2. **Part 2 (`countColorsAVX2`): 32-byte AVX2 SIMD color counting**:
   - Broadcasts `'r'`, `'o'`, `'y'`, `'g'`, `'b'`, and `'v'` into `Y0..Y5` and processes 32 instructions per iteration with `VMOVDQU` + `VPCMPEQB` + `VPSUBB`.
   - Validates all 32 bytes simultaneously using `VPOR` + `VPMOVMSKB` and reduces 8-bit lane accumulators into 64-bit totals every 255 iterations via `VPSADBW` + `VEXTRACTI128`, followed by the `O(1)` 6-color greedy step in Go.

## Theoretical Limits

- **Time**: `O(N)` is the strict lower bound because every byte of the input can affect the final distance. Breaking Part 1's dependency chain lets AVX2 process 32 transitions per vector iteration, cutting Part 1 latency by ~14x compared to scalar assembly and ~22x compared to pure Go.
- **Space**: `O(1)` auxiliary space and `0 B/op` (`0 allocs/op`) on the heap via `Part1Int64` and `Part2Int64`.

## Benchmark Comparison

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) with `1,700` instructions:

| Implementation | Part 1 | Part 2 | Allocations |
| --- | --- | --- | --- |
| Clean pure Go (`days/day02`) | 3,841 ns/op | 2,621 ns/op | 4-5 B/op, 1 allocs/op |
| Scalar `amd64` assembly (prior) | 2,399 ns/op | - | 4 B/op, 1 allocs/op |
| AVX2 SIMD (`Part1` / `Part2`) | 191.9 ns/op | 224.3 ns/op | 4-5 B/op, 1 allocs/op |
| AVX2 SIMD (`Part1Int64` / `Part2Int64`) | 175.3 ns/op | 167.5 ns/op | 0 B/op, 0 allocs/op |

Both Part 1 and Part 2 process `1,700` bytes in `~175 ns` (~9.7 GB/s) with zero heap allocations.

## Running

```powershell
go test -v ./hyper-optimizations/day02
go test "-bench=." -benchmem ./hyper-optimizations/day02
```
