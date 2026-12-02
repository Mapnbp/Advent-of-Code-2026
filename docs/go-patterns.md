# Go Patterns and Optimization Notes

Practical patterns used in this repository to keep solutions both readable and fast.

## Zero-Allocation Byte Parsing

Avoid `strings.Split(string(input), "\n")` or `strings.Fields(string(input))` on large inputs. Converting `[]byte` to `string` and allocating a slice of substrings creates unnecessary garbage. Scanning `[]byte` directly with `bytes.IndexByte` or `aoc.ForEachLine` and `aoc.ParseInt` keeps parsing fast and allocation-free.

## Pre-Allocation

When the approximate size of a slice or map is known up front, initialize it with `make([]T, 0, cap)` or `make(map[K]V, cap)` to avoid repeated growth reallocations and map rehashes.

## Choosing the Right Data Structure

- **Dense integer sets**: Prefer `[]bool` or bitsets (`[]uint64`) over `map[int]struct{}` for O(1) cache-friendly lookups without hashing overhead.
- **2D grids**: Store cells in a flat 1D slice (`grid[y*width + x]`) instead of `[][]byte` to improve memory locality and reduce pointer indirection.
- **BFS queues**: Use a pre-allocated slice with a read index (`head++`) or a ring buffer rather than `container/list`.

## Clean Separation of Concerns

Keep input parsing separate from the core algorithm, and keep functions small with early returns. Shared logic between Part 1 and Part 2 belongs in a focused helper rather than duplicated code.

## Continuous Verification

Every day must pass `go test ./...` and `go vet ./...`, and benchmarks should always include `-benchmem` to track both latency (`ns/op`) and memory (`B/op`, `allocs/op`).
