# Day 2: Fulminating Farmland

## Problem Summary

At the first stop of the Christmas train, a large farm collects thunder from passing storms while tending crops with an automated waypoint robot. Waypoints repeat in a 6-color cycle (`r`, `o`, `y`, `g`, `b`, `v`), starting at `r`.

- **Part 1**: Compute the total distance traveled following the instructions in order.
- **Part 2**: Rearrange the instructions so that each step picks the remaining color that travels the furthest, and compute the resulting total distance.

## Approach and Complexity

1. **Direct 256-byte lookup table**: `colorIndex` maps each ASCII color byte directly to `0..5` (or `-1` for invalid bytes) in `O(1)` without branching.
2. **Part 1**: Single pass over the input summing `step = target - pos` (adding `6` when `step <= 0`).
3. **Part 2**: Single pass to tally color frequencies into a stack-allocated `[6]int`. Because staying on the current color always yields the maximum step (`6`), all remaining copies of `pos` are consumed in bulk (`counts[pos] * 6`), and the loop only searches `d = 5..1` at most 6 times total to transition to the furthest available color.

- **Time Complexity**: `O(N)` for both parts (`O(N + 36)` for Part 2).
- **Space Complexity**: `O(1)` auxiliary space.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) with `1,700` instructions:

```text
BenchmarkPart1-8   376268   3924 ns/op   4 B/op   1 allocs/op
BenchmarkPart2-8   447351   3021 ns/op   5 B/op   1 allocs/op
```

## Running

```powershell
go test -v ./days/day02
go test "-bench=." -benchmem ./days/day02
go run ./cmd/aoc -day 2
```
