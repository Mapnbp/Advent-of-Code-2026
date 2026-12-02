# Day 1 Hyper-Optimized Version (amd64 Assembly)

## What Was Done

This version replaces the Go parsing and counting hot loop with a Plan9 `amd64` assembly kernel (`parseAndCountAsm` in `asm_amd64.s`), while keeping a portable `!amd64` fallback (`asm_generic.go`) and automatic promotion to a pre-sized `map[int]int` for negative or large (`>= 4096`) IDs.

Key optimizations in `asm_amd64.s`:
1. **Zero bounds checks**: Direct pointer arithmetic over `input` (`SI` to `R8`) and direct indexed loads/stores into the stack-allocated `[4096]int` table (`(DI)(DX*8)`).
2. **Register-resident state**: `unique` (`R9`), `maxID` (`R10`), and the token accumulator (`DX`) stay in CPU registers for the entire pass, writing back to memory once on exit.
3. **Fast base-10 accumulation**: Uses `LEAQ (DX)(DX*4), DX` followed by `LEAQ (AX)(DX*2), DX` instead of `IMUL` to multiply by 10 and add the next digit.
4. **Zero-copy bailout**: If a negative, oversized, or invalid token is encountered, the kernel returns the exact byte offset of that token so Go can promote the partial counts to a pre-sized map and continue seamlessly.

## Benchmark Comparison

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) with ~10,500 IDs:

| Implementation | Part 1 | Part 2 | Allocations |
| --- | --- | --- | --- |
| Initial pure Go (`map[int]int`) | 240,980 ns/op | - | 2474 B/op, 7 allocs/op |
| Optimized pure Go (`days/day01`) | 76,813 ns/op | 79,504 ns/op | 8 B/op, 1 allocs/op |
| Hyper-optimized (`hyper-optimizations/day01`) | 38,748 ns/op | 38,887 ns/op | 8 B/op, 1 allocs/op |

## Running

```powershell
go test -v ./hyper-optimizations/day01
go test "-bench=." -benchmem ./hyper-optimizations/day01
```
