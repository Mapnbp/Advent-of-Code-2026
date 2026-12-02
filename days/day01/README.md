# Day 1: Dusty Shed

## Problem Summary

In a dusty shed on the outskirts of the North Pole complex, the elves are preparing a giant Christmas train to fetch supplies before December 12. The inventory records for the crates, tanks, boxes, and bins were lost, leaving only a list of numeric container IDs.

For Part 1, we need to find the three most common container IDs in the list and multiply them together.

## Approach and Complexity

1. **Zero-allocation byte scanning**: `countIDFrequencies` scans the raw `[]byte` input in a single pass, skipping whitespace and parsing signed integers directly without converting the input to a `string` or allocating a slice of tokens.
2. **Linear top-k selection**: `topKFrequentIDs` maintains a small ordered slice of size `k = 3` while iterating through the frequency map once. This avoids sorting all `U` unique IDs (`O(U log U)`) and breaks frequency ties deterministically by larger ID.

- **Time Complexity**: `O(N)` where `N` is the number of IDs in the input (since `k = 3` is constant).
- **Space Complexity**: `O(U)` where `U` is the number of distinct IDs.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) with ~10,500 IDs:

```text
BenchmarkPart1-8   4825   240980 ns/op   2474 B/op   7 allocs/op
```

## Running

```powershell
go test -v ./days/day01
go test -bench=BenchmarkPart1 -benchmem ./days/day01
go run ./cmd/aoc -day 1
```
