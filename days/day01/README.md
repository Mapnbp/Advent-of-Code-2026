# Day 1: Dusty Shed

## Problem Summary

In a dusty shed on the outskirts of the North Pole complex, the elves are preparing a giant Christmas train to fetch supplies before December 12. The inventory records for the crates, tanks, boxes, and bins were lost, leaving only a list of numeric container IDs.

- **Part 1**: Find the three most common container IDs and multiply them together.
- **Part 2**: Find the three least common container IDs and multiply them together.

## Approach and Complexity

1. **Zero-allocation byte scanning**: `countIDs` scans the raw `[]byte` input in a single pass, skipping ASCII whitespace and parsing signed integers directly without converting the input to a `string` or allocating a slice of tokens.
2. **Stack-allocated top-3 selection**: `solve` shares the same linear pass for both parts, maintaining a fixed `[3]struct{ id, freq int }` array on the stack while iterating through the frequency map once. This avoids sorting all `U` unique IDs (`O(U log U)`), avoids heap allocations, and breaks frequency ties deterministically.

- **Time Complexity**: `O(N)` where `N` is the number of IDs in the input.
- **Space Complexity**: `O(U)` where `U` is the number of distinct IDs.

## Benchmarks

Measured on `Intel(R) Core(TM) i5-9300H CPU @ 2.40GHz` (`windows/amd64`) with ~10,500 IDs:

```text
BenchmarkPart1-8   8569   141542 ns/op   2400 B/op   5 allocs/op
BenchmarkPart2-8   7752   140607 ns/op   2400 B/op   5 allocs/op
```

## Running

```powershell
go test -v ./days/day01
go test "-bench=." -benchmem ./days/day01
go run ./cmd/aoc -day 1
```
