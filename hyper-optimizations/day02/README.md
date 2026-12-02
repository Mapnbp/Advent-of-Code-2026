# Day 2 Hyper-Optimized Version (amd64 Assembly and AVX2 SIMD)

## What Was Done

This version implements hardware-level optimizations for both parts of Day 2 in `amd64` assembly (`asm_amd64.s`) with a portable `!amd64` fallback (`asm_generic.go`) and zero-allocation numeric entry points (`Part1Int64` and `Part2Int64`).

1. **Part 1 (`part1Asm`): 4-byte unrolled, branchless step calculation**:
   - Loads 4 instruction bytes at once via `MOVL` and decodes each byte through the 256-byte `colorIndex` table without bounds checks.
   - Computes `step = target - pos` (wrapping `<= 0` by `+6`) using `CMOVQLE` in registers with zero conditional branches on the step.
   - Falls back to Go if whitespace or an invalid byte is encountered mid-stream.

2. **Part 2 (`countColorsAVX2`): 32-byte AVX2 SIMD color counting**:
   - Broadcasts `'r'`, `'o'`, `'y'`, `'g'`, `'b'`, and `'v'` into `Y0..Y5` and processes 32 instructions per iteration with `VMOVDQU` + `VPCMPEQB` + `VPSUBB`.
   - Validates all 32 bytes simultaneously using `VPOR` + `VPMOVMSKB`.
   - Flushes 8-bit lane accumulators into 64-bit totals every 255 iterations via `VPSADBW` + `VEXTRACTI128`, followed by the `O(1)` 6-color greedy step in Go.

## Theoretical Limits

- **Time**: `O(N)` is the strict lower bound because every byte of the input can affect the final distance.
- **Space**: `O(1)` auxiliary space and `0 B/op` (`0 allocs/op`) on the heap via `Part1Int64` and `Part2Int64`.

## Benchmark Comparison

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) with `1,700` instructions:

| Implementation | Part 1 | Part 2 | Allocations |
| --- | --- | --- | --- |
| Clean pure Go (`days/day02`) | 3,841 ns/op | 2,621 ns/op | 4-5 B/op, 1 allocs/op |
| Hyper-optimized (`Part1` / `Part2`) | 2,399 ns/op | 258.1 ns/op | 4-5 B/op, 1 allocs/op |
| Hyper-optimized (`Part1Int64` / `Part2Int64`) | 2,552 ns/op | 176.0 ns/op | 0 B/op, 0 allocs/op |

On Part 2, the 32-byte AVX2 kernel reaches `176.0 ns` for `1,700` bytes (nearly 15x faster than pure Go, at ~9.6 GB/s) with zero heap allocations.

## Running

```powershell
go test -v ./hyper-optimizations/day02
go test "-bench=." -benchmem ./hyper-optimizations/day02
```
