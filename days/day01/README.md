# Day 1: Dusty Shed

## Problem Summary

In a dusty shed on the outskirts of the North Pole complex, the elves are preparing a giant Christmas train to fetch supplies before December 12. The inventory records for the crates, tanks, boxes, and bins were lost, leaving only a list of numeric container IDs.

- **Part 1**: Find the three most common container IDs and multiply them together.
- **Part 2**: Find the three least common container IDs and multiply them together.

## Approach, Optimizations, and Design Considerations

1. **Zero-allocation byte scanning (`parseIntToken`)**:
   Scans the raw `[]byte` input in a single pass, skipping ASCII whitespace (`b <= ' '`) and parsing signed integers directly without converting the input to a `string` or allocating a slice of tokens.

2. **Hybrid stack-array fast path with pre-sized map fallback (`solve` and `promoteToMap`)**:
   - **What was done**: Counting starts in a fixed stack-allocated array `[4096]int` while tracking `maxSmallID`. If any ID is negative or `>= 4096`, `promoteToMap` migrates the active counts into a `map[int]int` pre-sized from the input byte length (`min(max(inputLen/8, 64), 16384)`) and continues in general mode.
   - **Why**: Typical puzzle inputs use small non-negative IDs (for example, `100..997`). Direct indexing into a stack array removes hashing overhead, eliminates heap allocations for the frequency table, and stays cache-friendly in L1. Iterating only `small[:maxSmallID+1]` avoids scanning unused tail slots.
   - **Considerations**: Fixed-size arrays alone would fail on negative or large IDs, so the automatic promotion to a pre-sized `map[int]int` preserves correctness for arbitrary integers while avoiding repeated map rehashes on large inputs.

3. **Stack-allocated top-3 selection (`insertTop3`)**:
   Maintains a fixed `[3]idFreq` array on the stack in a single pass over the distinct counts, avoiding an `O(U log U)` sort and breaking frequency ties deterministically.

- **Time Complexity**: `O(N)` where `N` is the number of IDs in the input.
- **Space Complexity**: `O(1)` stack space on the fast path, or `O(U)` on the map fallback where `U` is the number of distinct IDs.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) with ~10,500 IDs:

```text
BenchmarkPart1-8   15736   77801 ns/op   8 B/op   1 allocs/op
BenchmarkPart2-8   14236   84104 ns/op   8 B/op   1 allocs/op
```

Only the 8-byte formatted answer string is allocated on the heap.

## Running

```powershell
go test -v ./days/day01
go test "-bench=." -benchmem ./days/day01
go run ./cmd/aoc -day 1
```
