package day02

import (
	"fmt"
	"strconv"
)

var colorIndex = [256]int8{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func init() {
	for i := range colorIndex {
		if i != 'r' && i != 'o' && i != 'y' && i != 'g' && i != 'b' && i != 'v' {
			colorIndex[i] = -1
		}
	}
}

// Part1 computes the total distance traveled by the waypoint robot.
func Part1(input []byte) (string, error) {
	total, err := Part1Int64(input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(total, 10), nil
}

// Part2 rearranges the program greedily to maximize distance at every step.
func Part2(input []byte) (string, error) {
	total, err := Part2Int64(input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(total, 10), nil
}

// Part1Int64 computes Part 1 with zero heap allocations.
func Part1Int64(input []byte) (int64, error) {
	n := trimTrailingWS(input)
	if n == 0 {
		return 0, nil
	}

	total, bailOff := part1Asm(&input[0], n, &colorIndex[0])
	if bailOff < 0 {
		return total, nil
	}

	var pos int8
	total = 0
	for i := 0; i < n; i++ {
		b := input[i]
		if b <= ' ' {
			continue
		}
		target := colorIndex[b]
		if target < 0 {
			return 0, fmt.Errorf("invalid waypoint color %q at byte %d", b, i)
		}
		step := target - pos
		if step <= 0 {
			step += 6
		}
		total += int64(step)
		pos = target
	}
	return total, nil
}

// Part2Int64 computes Part 2 using AVX2 32-byte color counting with zero heap allocations.
func Part2Int64(input []byte) (int64, error) {
	n := trimTrailingWS(input)
	var counts [6]int

	if n > 0 {
		consumed := countColorsAVX2(&input[0], n, &counts)
		for i := consumed; i < n; i++ {
			b := input[i]
			if b <= ' ' {
				continue
			}
			c := colorIndex[b]
			if c < 0 {
				return 0, fmt.Errorf("invalid waypoint color %q at byte %d", b, i)
			}
			counts[c]++
		}
	}

	pos := 0
	var total int64
	for {
		if counts[pos] > 0 {
			total += int64(counts[pos]) * 6
			counts[pos] = 0
		}

		moved := false
		for d := 5; d >= 1; d-- {
			next := (pos + d) % 6
			if counts[next] > 0 {
				total += int64(d)
				counts[next]--
				pos = next
				moved = true
				break
			}
		}
		if !moved {
			break
		}
	}

	return total, nil
}

func trimTrailingWS(b []byte) int {
	n := len(b)
	for n > 0 && b[n-1] <= ' ' {
		n--
	}
	return n
}
