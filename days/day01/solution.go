package day01

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/Mapnbp/Advent-of-Code-2026/pkg/aoc"
)

func init() {
	aoc.Register(1, Solver{})
}

// Solver implements the Advent of Code 2026 Day 1 solution.
type Solver struct{}

type idFreq struct {
	id   int
	freq int
}

// Part1 finds the three most common container IDs and returns their product.
func (Solver) Part1(input []byte) (string, error) {
	counts, err := countIDFrequencies(input)
	if err != nil {
		return "", err
	}
	topIDs, err := topKFrequentIDs(counts, 3)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(productOf(topIDs), 10), nil
}

// Part2 is a placeholder until Day 1 Part 2 is unlocked.
func (Solver) Part2(input []byte) (string, error) {
	return "", errors.New("part 2 not implemented yet")
}

// countIDFrequencies scans whitespace-separated integer IDs directly from input
// without allocating intermediate strings or slices.
func countIDFrequencies(input []byte) (map[int]int, error) {
	counts := make(map[int]int, 64)
	i := 0
	n := len(input)

	for i < n {
		for i < n && isWhitespace(input[i]) {
			i++
		}
		if i >= n {
			break
		}

		neg := false
		if input[i] == '-' {
			neg = true
			i++
		} else if input[i] == '+' {
			i++
		}
		if i >= n || input[i] < '0' || input[i] > '9' {
			return nil, fmt.Errorf("invalid integer token at byte offset %d", i)
		}

		val := 0
		for i < n && !isWhitespace(input[i]) {
			c := input[i]
			if c < '0' || c > '9' {
				return nil, fmt.Errorf("unexpected byte %q at offset %d", c, i)
			}
			val = val*10 + int(c-'0')
			i++
		}
		if neg {
			val = -val
		}
		counts[val]++
	}

	return counts, nil
}

// topKFrequentIDs selects the k most frequent IDs in O(U * k) time without
// sorting the full set of unique IDs. Ties are broken by larger ID for determinism.
func topKFrequentIDs(counts map[int]int, k int) ([]int, error) {
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive, got %d", k)
	}
	if len(counts) < k {
		return nil, fmt.Errorf("need at least %d unique IDs, got %d", k, len(counts))
	}

	top := make([]idFreq, 0, k)
	for id, freq := range counts {
		candidate := idFreq{id: id, freq: freq}
		pos := len(top)
		for pos > 0 && higherRank(candidate, top[pos-1]) {
			pos--
		}
		if pos == k {
			continue
		}
		if len(top) < k {
			top = append(top, idFreq{})
		}
		copy(top[pos+1:], top[pos:])
		top[pos] = candidate
	}

	ids := make([]int, k)
	for i, item := range top {
		ids[i] = item.id
	}
	return ids, nil
}

func higherRank(a, b idFreq) bool {
	if a.freq != b.freq {
		return a.freq > b.freq
	}
	return a.id > b.id
}

func productOf(ids []int) int64 {
	var prod int64 = 1
	for _, id := range ids {
		prod *= int64(id)
	}
	return prod
}

func isWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}
