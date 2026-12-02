# Day 1 Hyper-Optimized Version (amd64 Assembly)

## What Was Done

This version replaces the Go parsing and counting hot loop with a Plan9 `amd64` assembly kernel (`parseAndCountAsm` in `asm_amd64.s`), while keeping a portable `!amd64` fallback (`asm_generic.go`) and automatic promotion to a pre-sized `map[int]int` for negative or large (`>= 1024`) IDs.

It also exposes `Part1Int64` and `Part2Int64` so callers that consume numeric answers avoid the 8-byte `string` allocation from `strconv.FormatInt`, achieving `0 B/op` and `0 allocs/op`.

Key optimizations in `asm_amd64.s`:
1. **8 KB stack table (`[1024]int`)**: Cuts stack zeroing (`memclr`) by 4x compared to `[4096]int` while keeping the entire frequency table inside L1 data cache.
2. **Unrolled 1 to 3 digit parsing**: Digits 1, 2, and 3 are unrolled without checking `< 1024` (since 3-digit numbers are at most `999`), entering `digit_loop` only on 4+ digit tokens.
3. **Zero bounds checks and register-resident state**: Direct pointer arithmetic over `input` (`SI` to `R8`) and direct indexed loads/stores into `counts`, keeping `unique` (`R9`), `maxID` (`R10`), and the accumulator (`DX`) in registers.
4. **Fast base-10 accumulation**: Uses `LEAQ (DX)(DX*4), DX` followed by `LEAQ (AX)(DX*2), DX` instead of `IMUL`.
5. **Zero-copy bailout**: If a negative, oversized, or invalid token is encountered, the kernel returns the exact byte offset of that token so Go can promote the partial counts to a pre-sized map and continue seamlessly.

## Why Scalar Assembly Beat AVX2 Here

We also benchmarked an AVX2 32-byte whitespace-skipping variant (`VMOVDQU` + `VPCMPGTB` + `VPMOVMSKB` + `TZCNTL`) with branchless `CMOV`/`SETEQ` updates. On this workload, it ran in `~61.8 us/op` versus `~34.7-35.5 us/op` for the unrolled scalar loop. Because whitespace separators are only 1 byte wide between short 2-digit numbers, issuing a 32-byte vector load and bitmask extraction on every single separator costs more than a branch-predicted `CMPB`, and a 99.94%-predicted `JNZ` on `unique` beats executing `SETEQ` + `CMOV` on every iteration.

## Optimization Limits (Operations, Memory, and Time)

At `~34.7-35.5 us` for `10,500` IDs (`31,500` bytes) and `0 B/op` (`0 allocs/op`) in `Part1Int64`/`Part2Int64`, this implementation sits at the practical limit for unordered variable-width ASCII integers on x86-64 without AVX-512:

1. **Asymptotic operations**: Every byte of the `O(N)` input must be parsed once, and Part 2 requires a final `O(U)` pass over distinct counters because an ID seen once early in the file can reappear at the end.
2. **Memory vs. time**: Each of the `N` occurrences must increment its counter. Keeping `[1024]int` (`8 KB`) on the stack fits the entire table inside L1 data cache with zero heap allocations.
3. **Batch/SIMD boundary**: Variable-length tokens (1 to 3 digits) and random-index `counts[val]++` updates cannot be scatter-added in AVX2, making unrolled scalar assembly faster than 32-byte vectorization here.

## Benchmark Comparison

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) with ~10,500 IDs:

| Implementation | Part 1 | Part 2 | Allocations |
| --- | --- | --- | --- |
| Initial pure Go (`map[int]int`) | 240,980 ns/op | - | 2474 B/op, 7 allocs/op |
| Optimized pure Go (`days/day01`) | 76,813 ns/op | 79,504 ns/op | 8 B/op, 1 allocs/op |
| Hyper-optimized (`Part1` / `Part2`) | 35,315 ns/op | 35,554 ns/op | 8 B/op, 1 allocs/op |
| Hyper-optimized (`Part1Int64` / `Part2Int64`) | 35,458 ns/op | 34,723 ns/op | 0 B/op, 0 allocs/op |

## Running

```powershell
go test -v ./hyper-optimizations/day01
go test "-bench=." -benchmem ./hyper-optimizations/day01
```
