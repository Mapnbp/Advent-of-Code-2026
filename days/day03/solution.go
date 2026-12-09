package day03

import (
	"bytes"
	"errors"
	"fmt"
	"math/bits"
	"strconv"

	"github.com/Mapnbp/Advent-of-Code-2026/pkg/aoc"
)

func init() {
	aoc.Register(3, Solver{})
}

// Solver implements the Advent of Code 2026 Day 3 solution.
type Solver struct{}

// Part1 counts grid-aligned squares whose four corners are trees ('#')
// using 64-bit word-packed bitsets and hardware POPCNT.
func (Solver) Part1(input []byte) (string, error) {
	width, height, stride, err := gridMetrics(input)
	if err != nil {
		return "", err
	}
	if width < 2 || height < 2 {
		return "0", nil
	}

	wordsPerRow := (width + 63) / 64
	rows := make([]uint64, height*wordsPerRow)

	for r := range height {
		rowStart := r * stride
		base := r * wordsPerRow
		for c := range width {
			if input[rowStart+c] == '#' {
				rows[base+c/64] |= 1 << (uint(c) & 63)
			}
		}
	}

	var total int64
	for r1 := range height - 1 {
		row1 := rows[r1*wordsPerRow : (r1+1)*wordsPerRow]
		maxSide := min(height-1-r1, width-1)

		for side := 1; side <= maxSide; side++ {
			r2 := r1 + side
			row2 := rows[r2*wordsPerRow : (r2+1)*wordsPerRow]
			wordShift := side >> 6
			bitShift := uint(side) & 63
			limit := wordsPerRow - wordShift

			for w := range limit {
				c1 := row1[w] & row2[w]
				if c1 == 0 {
					continue
				}
				lo := row1[w+wordShift] & row2[w+wordShift]
				shifted := lo >> bitShift
				if bitShift != 0 && w+wordShift+1 < wordsPerRow {
					hi := row1[w+wordShift+1] & row2[w+wordShift+1]
					shifted |= hi << (64 - bitShift)
				}
				total += int64(bits.OnesCount64(c1 & shifted))
			}
		}
	}

	return strconv.FormatInt(total, 10), nil
}

// Part2 is a placeholder until Day 3 Part 2 is unlocked.
func (Solver) Part2(input []byte) (string, error) {
	return "", errors.New("part 2 not implemented yet")
}

func gridMetrics(input []byte) (width, height, stride int, err error) {
	b := aoc.TrimTrailingNewlines(input)
	if len(b) == 0 {
		return 0, 0, 0, errors.New("empty grid")
	}

	nl := bytes.IndexByte(b, '\n')
	if nl < 0 {
		return len(b), 1, len(b), nil
	}

	stride = nl + 1
	width = nl
	if width > 0 && b[width-1] == '\r' {
		width--
	}
	if width == 0 {
		return 0, 0, 0, errors.New("empty row in grid")
	}

	height = (len(b) + stride - 1) / stride
	if (height-1)*stride+width != len(b) {
		return 0, 0, 0, fmt.Errorf("inconsistent row width in grid")
	}
	return width, height, stride, nil
}
