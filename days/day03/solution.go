package day03

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"

	"github.com/Mapnbp/Advent-of-Code-2026/pkg/aoc"
)

func init() {
	aoc.Register(3, Solver{})
}

// Solver implements the Advent of Code 2026 Day 3 solution.
type Solver struct{}

// Part1 counts grid-aligned squares whose four corners are trees ('#').
func (Solver) Part1(input []byte) (string, error) {
	width, height, stride, err := gridMetrics(input)
	if err != nil {
		return "", err
	}
	if width < 2 || height < 2 {
		return "0", nil
	}

	rowCols := make([]int, 0, width)
	var total int64

	for r := range height - 1 {
		rowStart := r * stride
		rowCols = rowCols[:0]
		for c := range width {
			if input[rowStart+c] == '#' {
				rowCols = append(rowCols, c)
			}
		}

		for i := range len(rowCols) {
			c1 := rowCols[i]
			for j := i + 1; j < len(rowCols); j++ {
				c2 := rowCols[j]
				side := c2 - c1
				if r+side >= height {
					break
				}
				bottom := (r + side) * stride
				if input[bottom+c1] == '#' && input[bottom+c2] == '#' {
					total++
				}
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
