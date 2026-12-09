# Day 4: Perilous Pier — Hyper-Optimization

## Goal

Achieve **0 heap allocations (`0 B/op`, `0 allocs/op`)**, **L1d-cache residency**, **guaranteed $O(n \log n)$ theoretical worst-case complexity**, and maximum practical throughput for both Part 1 and Part 2 using custom x86-64 / AVX2 Plan 9 assembly.

## Architecture

### Part 1 (`part1Asm` — Branchless LUT + 1-Register SWAR + `POPCNT`)
- Scans the entire input buffer in a **single pass inside assembly** with zero Go call overhead per line.
- Eliminates all per-color branch mispredictions via a 256-byte L1d-resident shift lookup table (`part1ShiftLUT`) and a single `BTSQ` instruction per byte.
- For lines $\le 8$ bytes (100% of the real AoC input), packs all 6 color bitmasks (`r`, `o`, `y`, `g`, `b`, `v`) into **one 64-bit register `R8`** (1 byte per color, byte 7 as a branchless dummy slot for `'?'`).
- Unrolls period checks $p = 1 \dots 7$ using parallel 6-lane SWAR shift-folding and tests pairwise disjointness across all 6 colors simultaneously via **`POPCNTQ(m) == POPCNTQ(union6bytes(m))`** — zero stack traffic and zero per-color branches.
- Lines of length $9 \dots 64$ seamlessly spill into an 8-word (1 L1d cache line) stack buffer without leaving assembly; lines $> 64$ bytes fall back to the exact $O(n \log n)$ NTT solver.

### Part 2 (`stripWhitespaceAsm` + `part2AVX2` + Exact NTT Fallback)
- **L1d-resident buffer (`0 B/op`, `0 allocs/op`):** For inputs $\le 32\text{ KB}$ (the real AoC input is 24,057 raw bytes $\to$ 20,000 flat bytes = **19.5 KB**), `stripWhitespaceAsm` compacts and validates the barcode directly into a stack-allocated buffer that fits completely inside the **32 KB L1d cache** — zero heap allocations and zero DRAM traffic.
- **Branch-minimized validation:** Checks `'?'` and `'\n'` first (highest frequency) and validates all 6 color letters in 3 instructions using a single 64-bit register bitmask (`BTQ` against `0x01224042`).
- **Two-phase AVX2 period search (`part2AVX2`):**
  1. **Phase 1 (32-byte parallel AVX2 conflict filter):** Compares `flat[i..i+31]` against `flat[i+p..i+p+31]` using `VPCMPEQB` + `VPOR` + `VPMOVMSKB` (`(a == '?') | (b == '?') | (a == b)`). Rejects ~97% of invalid periods in a single 32-byte YMM load (~3 ns).
  2. **Phase 2 (exact residue-class verification):** Only executes when Phase 1 finds no direct distance-$p$ conflict; verifies every residue class $r \in [0, \min(p, n-p))$ with zero extra memory.
- **Guaranteed $O(n \log n)$ worst-case:** Enforces a strict $16n$ work budget inside `part2AVX2`. On adversarial inputs (e.g., 99.9% `'?'` with conflicts only at the ends), the kernel exits cleanly (`-2`) and falls back to exact **NTT mod $998244353$** + harmonic sieve in $O(n \log n)$ time.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`):

| Benchmark | Baseline (`days/day04`) | Hyper (`hyper-optimizations/day04`) | Speedup | Heap Allocs (Hyper) |
| --- | --- | --- | --- | --- |
| `Part1` (2,400 barcodes) | `86.8 µs/op` (`4 B`, `1 alloc`) | **`26.4 µs/op`** (`4 B`, `1 alloc`) | **3.28×** | `0 B/op`, `0 allocs/op` (`Part1Int64`: `27.2 µs/op`) |
| `Part2` (20k-char example) | `13,012 µs/op` (`2.38 MB`, `2 allocs`) | **`57.7 µs/op`** (`0 B`, `0 allocs`) | **225×** | **`0 B/op`, `0 allocs/op`** |
| Real Input — `Part1Int64` (4,057 lines) | `539 µs` | **`75.3 µs/op`** | **7.16×** | **`0 B/op`, `0 allocs/op`** |
| Real Input — `Part2Int64` (20,000 bytes) | `13,461 µs` (`2.38 MB`) | **`224.6 µs/op`** | **59.9×** | **`0 B/op`, `0 allocs/op`** |

## Running

```powershell
go test -v ./hyper-optimizations/day04
go test "-bench=." -benchmem ./hyper-optimizations/day04
```
