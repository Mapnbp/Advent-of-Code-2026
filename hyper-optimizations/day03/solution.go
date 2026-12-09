package day03

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strconv"
)

const (
	maxRowBuf     = 256
	lightRowLimit = 32
)

// Part1 counts grid-aligned squares whose four corners are trees ('#').
func Part1(input []byte) (string, error) {
	n, err := Part1Int64(input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(n, 10), nil
}

// Part2 counts grid-aligned and rotated squares whose four corners are trees ('#').
func Part2(input []byte) (string, error) {
	n, err := Part2Int64(input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(n, 10), nil
}

// Part1Int64 counts grid-aligned squares in a single pass over rows using a 1 KB
// stack buffer and AVX2 extraction, achieving 0 heap allocations on sparse grids.
func Part1Int64(input []byte) (int64, error) {
	width, height, stride, err := gridMetrics(input)
	if err != nil {
		return 0, err
	}
	if width < 2 || height < 2 {
		return 0, nil
	}

	if width <= maxRowBuf {
		var rowBuf [maxRowBuf]int32
		var total int64
		for r1 := range height - 1 {
			cnt := extractRowColsAVX2(&input[r1*stride], width, &rowBuf[0])
			if cnt < 0 || cnt > lightRowLimit {
				return part1Fallback(input, width, height, stride), nil
			}
			if cnt < 2 {
				continue
			}
			res := countLightRowAsm(&input[0], r1, &rowBuf[0], cnt, height, stride)
			if res < 0 {
				return part1Fallback(input, width, height, stride), nil
			}
			total += res
		}
		return total, nil
	}

	return part1Fallback(input, width, height, stride), nil
}

// Part2Int64 counts grid-aligned and rotated squares with zero heap allocations
// on grids up to 256x256 using AVX2 bit-packing and bitmask-filtered assembly.
func Part2Int64(input []byte) (int64, error) {
	width, height, stride, err := gridMetrics(input)
	if err != nil {
		return 0, err
	}
	if width < 2 || height < 2 {
		return 0, nil
	}

	if width <= maxRowBuf && height <= maxRowBuf {
		var gridBits [maxRowBuf][4]uint64
		ok := true
		for r := range height {
			if packRowBitsAVX2(&input[r*stride], width, &gridBits[r][0]) < 0 {
				ok = false
				break
			}
		}
		if ok {
			res := part2BitmaskAsm(&gridBits[0][0], &input[0], stride, height, width)
			if res >= 0 {
				return res, nil
			}
		}
	}

	return part2Fallback(input, width, height, stride), nil
}

func part1Fallback(input []byte, width, height, stride int) int64 {
	rowOffsets := make([]int, height+1)
	treeCols := make([]int32, 0, (width*height)/8)
	for r := range height {
		rowStart := r * stride
		for c := range width {
			if input[rowStart+c] == '#' {
				treeCols = append(treeCols, int32(c))
			}
		}
		rowOffsets[r+1] = len(treeCols)
	}
	totalTrees := len(treeCols)
	if totalTrees < 4 {
		return 0
	}
	threshold := max(int(math.Sqrt(float64(totalTrees))), 8)
	var total int64
	for r1 := range height - 1 {
		start, end := rowOffsets[r1], rowOffsets[r1+1]
		if end-start < 2 {
			continue
		}
		if end-start <= threshold {
			row1 := treeCols[start:end]
			for i := range len(row1) {
				c1 := int(row1[i])
				for j := i + 1; j < len(row1); j++ {
					c2 := int(row1[j])
					side := c2 - c1
					if r1+side >= height {
						break
					}
					bottom := (r1 + side) * stride
					if input[bottom+c1] == '#' && input[bottom+c2] == '#' {
						total++
					}
				}
			}
		} else {
			total += countHeavyRow(input, r1, treeCols, rowOffsets, width, height, stride)
		}
	}
	return total
}

func countHeavyRow(input []byte, r1 int, treeCols []int32, rowOffsets []int, width, height, stride int) int64 {
	var count int64
	top := r1 * stride
	maxR2 := min(height, r1+width)

	for r2 := r1 + 1; r2 < maxR2; r2++ {
		side := r2 - r1
		row2 := treeCols[rowOffsets[r2]:rowOffsets[r2+1]]
		bottom := r2 * stride
		for _, c := range row2 {
			c1 := int(c)
			c2 := c1 + side
			if c2 >= width {
				break
			}
			if input[top+c1] == '#' && input[top+c2] == '#' && input[bottom+c2] == '#' {
				count++
			}
		}
	}
	return count
}

func part2Fallback(input []byte, width, height, stride int) int64 {
	type point struct{ r, c int }
	trees := make([]point, 0, (width*height)/8)
	for r := range height {
		rowStart := r * stride
		for c := range width {
			if input[rowStart+c] == '#' {
				trees = append(trees, point{r: r, c: c})
			}
		}
	}
	n := len(trees)
	var total int64
	for i := range n {
		r1, c1 := trees[i].r, trees[i].c
		maxR2 := min(height-1, r1+c1)
		for j := i + 1; j < n; j++ {
			r2, c2 := trees[j].r, trees[j].c
			if r2 > maxR2 {
				break
			}
			dc := c2 - c1
			if dc <= 0 || r2+dc >= height {
				continue
			}
			dr := r2 - r1
			if input[(r1+dc)*stride+(c1-dr)] == '#' && input[(r2+dc)*stride+(c2-dr)] == '#' {
				total++
			}
		}
	}
	return total
}

func gridMetrics(input []byte) (width, height, stride int, err error) {
	b := input
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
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
