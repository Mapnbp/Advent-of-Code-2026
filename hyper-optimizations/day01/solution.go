package day01

import (
	"fmt"
	"math"
	"strconv"
)

const smallIDLimit = 1024

type idFreq struct {
	id, freq int
}

// Part1 returns the product of the three most common container IDs.
func Part1(input []byte) (string, error) {
	prod, err := solve(input, true)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(prod, 10), nil
}

// Part2 returns the product of the three least common container IDs.
func Part2(input []byte) (string, error) {
	prod, err := solve(input, false)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(prod, 10), nil
}

// Part1Int64 returns the Part 1 product with zero heap allocations on the fast path.
func Part1Int64(input []byte) (int64, error) {
	return solve(input, true)
}

// Part2Int64 returns the Part 2 product with zero heap allocations on the fast path.
func Part2Int64(input []byte) (int64, error) {
	return solve(input, false)
}

func solve(input []byte, mostCommon bool) (int64, error) {
	var small [smallIDLimit]int
	var counts map[int]int
	maxSmallID := -1
	unique := 0

	if len(input) > 0 {
		bailOffset := parseAndCountAsm(&input[0], len(input), &small, &unique, &maxSmallID)
		if bailOffset >= 0 {
			counts = promoteToMap(small[:maxSmallID+1], len(input))
			for i := bailOffset; i < len(input); {
				for i < len(input) && input[i] <= ' ' {
					i++
				}
				if i == len(input) {
					break
				}
				val, next, err := parseIntToken(input, i)
				if err != nil {
					return 0, err
				}
				i = next
				if counts[val] == 0 {
					unique++
				}
				counts[val]++
			}
		}
	}

	if unique < 3 {
		return 0, fmt.Errorf("need at least 3 unique IDs, got %d", unique)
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

	return int64(top[0].id) * int64(top[1].id) * int64(top[2].id), nil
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
