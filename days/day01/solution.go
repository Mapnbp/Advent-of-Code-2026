package day01

import (
	"fmt"
	"math"
	"strconv"

	"github.com/Mapnbp/Advent-of-Code-2026/pkg/aoc"
)

const smallIDLimit = 4096

func init() {
	aoc.Register(1, Solver{})
}

// Solver implements the Advent of Code 2026 Day 1 solution.
type Solver struct{}

type idFreq struct {
	id, freq int
}

// Part1 returns the product of the three most common container IDs.
func (Solver) Part1(input []byte) (string, error) {
	return solve(input, true)
}

// Part2 returns the product of the three least common container IDs.
func (Solver) Part2(input []byte) (string, error) {
	return solve(input, false)
}

func solve(input []byte, mostCommon bool) (string, error) {
	// Fast path: stack-allocated direct table for IDs in [0, smallIDLimit).
	// Falls back to a pre-sized map if any ID falls outside that range.
	var small [smallIDLimit]int
	var counts map[int]int
	maxSmallID := -1
	unique := 0

	for i := 0; i < len(input); {
		for i < len(input) && input[i] <= ' ' {
			i++
		}
		if i == len(input) {
			break
		}

		val, next, err := parseIntToken(input, i)
		if err != nil {
			return "", err
		}
		i = next

		if counts == nil && val >= 0 && val < smallIDLimit {
			if small[val] == 0 {
				unique++
				if val > maxSmallID {
					maxSmallID = val
				}
			}
			small[val]++
			continue
		}

		if counts == nil {
			counts = promoteToMap(small[:maxSmallID+1], len(input))
		}
		if counts[val] == 0 {
			unique++
		}
		counts[val]++
	}

	if unique < 3 {
		return "", fmt.Errorf("need at least 3 unique IDs, got %d", unique)
	}

	var top [3]idFreq
	if !mostCommon {
		top = [3]idFreq{{freq: math.MaxInt}, {freq: math.MaxInt}, {freq: math.MaxInt}}
	}

	if counts == nil {
		for id, freq := range small[:maxSmallID+1] {
			if freq > 0 {
				insertTop3(&top, id, freq, mostCommon)
			}
		}
	} else {
		for id, freq := range counts {
			insertTop3(&top, id, freq, mostCommon)
		}
	}

	prod := int64(top[0].id) * int64(top[1].id) * int64(top[2].id)
	return strconv.FormatInt(prod, 10), nil
}

func parseIntToken(b []byte, i int) (int, int, error) {
	neg := false
	if b[i] == '-' || b[i] == '+' {
		neg = b[i] == '-'
		i++
	}
	if i == len(b) || b[i] < '0' || b[i] > '9' {
		return 0, i, fmt.Errorf("invalid integer at byte %d", i)
	}
	val := 0
	for i < len(b) && b[i] > ' ' {
		c := b[i]
		if c < '0' || c > '9' {
			return 0, i, fmt.Errorf("unexpected byte %q at offset %d", c, i)
		}
		val = val*10 + int(c-'0')
		i++
	}
	if neg {
		val = -val
	}
	return val, i, nil
}

func promoteToMap(small []int, inputLen int) map[int]int {
	// Estimate unique count from input size (capped) to avoid repeated map rehashes.
	capHint := min(max(inputLen/8, 64), 16384)
	counts := make(map[int]int, capHint)
	for id, freq := range small {
		if freq > 0 {
			counts[id] = freq
		}
	}
	return counts
}

func insertTop3(top *[3]idFreq, id, freq int, mostCommon bool) {
	for j := range 3 {
		better := freq > top[j].freq || (freq == top[j].freq && id > top[j].id)
		if !mostCommon {
			better = freq < top[j].freq || (freq == top[j].freq && id < top[j].id)
		}
		if better {
			copy(top[j+1:], top[j:])
			top[j] = idFreq{id: id, freq: freq}
			return
		}
	}
}
