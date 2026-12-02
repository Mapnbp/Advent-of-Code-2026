package day02

import (
	"fmt"
	"strconv"

	"github.com/Mapnbp/Advent-of-Code-2026/pkg/aoc"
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
	aoc.Register(2, Solver{})
}

// Solver implements the Advent of Code 2026 Day 2 solution.
type Solver struct{}

// Part1 computes the total distance traveled by the waypoint robot.
func (Solver) Part1(input []byte) (string, error) {
	var pos int8
	var total int64

	for i, b := range input {
		if b <= ' ' {
			continue
		}
		target := colorIndex[b]
		if target < 0 {
			return "", fmt.Errorf("invalid waypoint color %q at byte %d", b, i)
		}
		step := target - pos
		if step <= 0 {
			step += 6
		}
		total += int64(step)
		pos = target
	}

	return strconv.FormatInt(total, 10), nil
}

// Part2 rearranges the program greedily to maximize distance at every step.
func (Solver) Part2(input []byte) (string, error) {
	var counts [6]int
	for i, b := range input {
		if b <= ' ' {
			continue
		}
		c := colorIndex[b]
		if c < 0 {
			return "", fmt.Errorf("invalid waypoint color %q at byte %d", b, i)
		}
		counts[c]++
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

	return strconv.FormatInt(total, 10), nil
}
