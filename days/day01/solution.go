package day01

import (
	"fmt"
	"math"
	"strconv"

	"github.com/Mapnbp/Advent-of-Code-2026/pkg/aoc"
)

func init() {
	aoc.Register(1, Solver{})
}

// Solver implements the Advent of Code 2026 Day 1 solution.
type Solver struct{}

// Part1 returns the product of the three most common container IDs.
func (Solver) Part1(input []byte) (string, error) {
	return solve(input, true)
}

// Part2 returns the product of the three least common container IDs.
func (Solver) Part2(input []byte) (string, error) {
	return solve(input, false)
}

func solve(input []byte, mostCommon bool) (string, error) {
	counts, err := countIDs(input)
	if err != nil {
		return "", err
	}
	if len(counts) < 3 {
		return "", fmt.Errorf("need at least 3 unique IDs, got %d", len(counts))
	}

	var top [3]struct{ id, freq int }
	if !mostCommon {
		top = [3]struct{ id, freq int }{{freq: math.MaxInt}, {freq: math.MaxInt}, {freq: math.MaxInt}}
	}

	for id, freq := range counts {
		for j := range 3 {
			better := freq > top[j].freq || (freq == top[j].freq && id > top[j].id)
			if !mostCommon {
				better = freq < top[j].freq || (freq == top[j].freq && id < top[j].id)
			}
			if better {
				copy(top[j+1:], top[j:])
				top[j].id, top[j].freq = id, freq
				break
			}
		}
	}

	prod := int64(top[0].id) * int64(top[1].id) * int64(top[2].id)
	return strconv.FormatInt(prod, 10), nil
}

func countIDs(b []byte) (map[int]int, error) {
	counts := make(map[int]int, 64)
	for i := 0; i < len(b); {
		for i < len(b) && b[i] <= ' ' {
			i++
		}
		if i == len(b) {
			break
		}

		neg := false
		if b[i] == '-' || b[i] == '+' {
			neg = b[i] == '-'
			i++
		}
		if i == len(b) || b[i] < '0' || b[i] > '9' {
			return nil, fmt.Errorf("invalid integer at byte %d", i)
		}

		val := 0
		for i < len(b) && b[i] > ' ' {
			c := b[i]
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
