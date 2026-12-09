package day03

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"runtime"
	"strconv"
	"sync"

	"github.com/Mapnbp/Advent-of-Code-2026/pkg/aoc"
)

func init() {
	aoc.Register(3, Solver{})
}

// Solver implements the Advent of Code 2026 Day 3 solution.
type Solver struct{}

// Part1 counts grid-aligned squares whose four corners are trees ('#')
// using a heavy-light row decomposition in O(R*C + T*sqrt(T)) time.
func (Solver) Part1(input []byte) (string, error) {
	width, height, stride, err := gridMetrics(input)
	if err != nil {
		return "", err
	}
	if width < 2 || height < 2 {
		return "0", nil
	}

	treeCols, rowOffsets := collectTrees(input, width, height, stride)
	totalTrees := len(treeCols)
	if totalTrees < 4 {
		return "0", nil
	}

	threshold := max(int(math.Sqrt(float64(totalTrees))), 8)
	var total int64

	for r1 := range height - 1 {
		row1 := treeCols[rowOffsets[r1]:rowOffsets[r1+1]]
		if len(row1) < 2 {
			continue
		}

		if len(row1) <= threshold {
			total += countLightRow(input, r1, row1, height, stride)
		} else {
			total += countHeavyRow(input, r1, treeCols, rowOffsets, width, height, stride)
		}
	}

	return strconv.FormatInt(total, 10), nil
}

// Part2 counts grid-aligned and rotated squares whose four corners are trees ('#').
// Uses canonical directed edges (dr >= 0, dc > 0) over a flat tree list with
// strided multi-core execution for large inputs.
func (Solver) Part2(input []byte) (string, error) {
	width, height, stride, err := gridMetrics(input)
	if err != nil {
		return "", err
	}
	if width < 2 || height < 2 {
		return "0", nil
	}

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
	if n < 4 {
		return "0", nil
	}

	countRange := func(start, step int) int64 {
		var sub int64
		for i := start; i < n; i += step {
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
					sub++
				}
			}
		}
		return sub
	}

	workers := runtime.GOMAXPROCS(0)
	if n < 512 || workers <= 1 {
		return strconv.FormatInt(countRange(0, 1), 10), nil
	}

	var wg sync.WaitGroup
	partials := make([]int64, workers)
	wg.Add(workers)
	for w := range workers {
		go func(id int) {
			partials[id] = countRange(id, workers)
			wg.Done()
		}(w)
	}
	wg.Wait()

	var total int64
	for _, p := range partials {
		total += p
	}
	return strconv.FormatInt(total, 10), nil
}

func collectTrees(input []byte, width, height, stride int) (treeCols, rowOffsets []int) {
	rowOffsets = make([]int, height+1)
	treeCols = make([]int, 0, (width*height)/8)
	for r := range height {
		rowStart := r * stride
		for c := range width {
			if input[rowStart+c] == '#' {
				treeCols = append(treeCols, c)
			}
		}
		rowOffsets[r+1] = len(treeCols)
	}
	return treeCols, rowOffsets
}

func countLightRow(input []byte, r1 int, row1 []int, height, stride int) int64 {
	var count int64
	for i := range len(row1) {
		c1 := row1[i]
		for j := i + 1; j < len(row1); j++ {
			c2 := row1[j]
			side := c2 - c1
			if r1+side >= height {
				break
			}
			bottom := (r1 + side) * stride
			if input[bottom+c1] == '#' && input[bottom+c2] == '#' {
				count++
			}
		}
	}
	return count
}

func countHeavyRow(input []byte, r1 int, treeCols, rowOffsets []int, width, height, stride int) int64 {
	var count int64
	top := r1 * stride
	maxR2 := min(height, r1+width)

	for r2 := r1 + 1; r2 < maxR2; r2++ {
		side := r2 - r1
		row2 := treeCols[rowOffsets[r2]:rowOffsets[r2+1]]
		bottom := r2 * stride
		for _, c1 := range row2 {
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
