# Day 4: Perilous Pier

## Problem Summary

At the North Pole container port, damaged shipping-container barcodes use six colors (`r`, `o`, `y`, `g`, `b`, `v`) plus illegible positions (`?`). A barcode printer repeats a short instruction sequence of length $p$ until it reaches the full barcode length. We must find the minimum number of instructions required to reproduce all known colors:

- **Part 1**: Each line is an independent barcode; sum the minimum instruction length across all lines.
- **Part 2**: Strip all newlines/whitespace to form one single giant barcode and find its minimum instruction length.

## Approach and Complexity

A period $p$ ($1 \le p \le n$) is valid if and only if no two known positions $(i, j)$ with different colors satisfy $p \mid (j - i)$.

`minInstructions` uses a hybrid strategy combining the best practical and theoretical approaches:

1. **Fast-path (`n <= 64`) — `uint64` Bitmask Folding (`O(n)` memory-free):**
   - Maps each byte via a static 256-entry lookup table into up to 6 `uint64` color masks.
   - Immediately returns `1` if $\le 1$ distinct color appears.
   - For each candidate period $p$, folds each active color's bits modulo $p$ in $\lceil \log_2(n/p) \rceil$ shifts (`m |= m >> shift`) and verifies pairwise disjointness in the low $p$ bits. Zero heap allocations per barcode.
2. **Asymptotically optimal path (`n > 64`) — Exact NTT + Harmonic Sieve (`O(n log n)`):**
   - Uses Clifford–Clifford wildcard matching via an exact Number Theoretic Transform modulo $P = 998244353 = 119 \cdot 2^{23} + 1$ (primitive root $3$).
   - Encodes colors as $v \in \{1..6\}$ and wildcards as $w = 0$. Since $(v_i - v_j)^2 \le 25$, the conflict score $C(d) = \sum_{j-i=d} w_i w_j (v_i - v_j)^2 \le 25n < P$ never wraps modulo $P$, making the transform 100% exact with no floating-point error.
   - Exploits symmetry of $F_2 * R_0$ at indices $n-1-d$ and $n-1+d$ to compute all conflict scores in 6 transforms (4 forward, 2 inverse) inside a single contiguous slice allocation (including precomputed stage twiddle factors).
   - A division-free harmonic sieve checks multiples $d = p, 2p, \dots < n$ in $O(n \log n)$ total time.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`):

```text
BenchmarkPart1-8             13836      86775 ns/op         4 B/op   1 allocs/op
BenchmarkPart2-8                93   13012031 ns/op   2384039 B/op   2 allocs/op
BenchmarkPart1LargeNTT-8      1861     593613 ns/op    147457 B/op   1 allocs/op
```

## Running

```powershell
go test -v ./days/day04
go test "-bench=." -benchmem ./days/day04
go run ./cmd/aoc -day 4
```
