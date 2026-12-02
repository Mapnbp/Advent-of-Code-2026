# Day 2: Fulminating Farmland

## Problem Summary

At the first stop of the Christmas train, a large farm collects thunder from passing storms while tending crops with an automated waypoint robot. Waypoints repeat in a 6-color cycle (`r`, `o`, `y`, `g`, `b`, `v`), starting at `r`.

For Part 1, each instruction moves the robot forward to the next waypoint matching the target color, and we compute the total distance traveled.

## Approach and Complexity

1. **Direct 256-byte lookup table**: `colorIndex` maps each ASCII color byte directly to `0..5` (or `-1` for invalid bytes) in `O(1)` without branching.
2. **Branchless-style modular step**: For each instruction, `step = target - pos` (adding `6` when `step <= 0` so staying on the same color advances a full 6-step cycle).
3. **Zero working allocations**: Operates directly on `[]byte` in a single pass.

- **Time Complexity**: `O(N)` where `N` is the number of instructions.
- **Space Complexity**: `O(1)` auxiliary space.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) with `1,700` instructions:

```text
BenchmarkPart1-8   212728   5869 ns/op   4 B/op   1 allocs/op
```

## Running

```powershell
go test -v ./days/day02
go test "-bench=." -benchmem ./days/day02
go run ./cmd/aoc -day 2
```
