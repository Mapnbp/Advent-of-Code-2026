package day03

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"runtime"
	"strconv"
	"sync"
)

const (
	maxRowBuf     = 256
	lightRowLimit = 32
)

var treesPool = sync.Pool{
	New: func() any {
		s := make([]uint64, 0, 2048)
		return &s
	},
}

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

// Part2Int64 counts grid-aligned and rotated squares using a 1 KB stack row buffer,
// pooled 64-bit coordinate storage, and strided amd64 assembly workers.
func Part2Int64(input []byte) (int64, error) {
	width, height, stride, err := gridMetrics(input)
	if err != nil {
		return 0, err
	}
	if width < 2 || height < 2 {
		return 0, nil
	}

	bufPtr := treesPool.Get().(*[]uint64)
	trees := (*bufPtr)[:0]
	defer func() {
		*bufPtr = trees
		treesPool.Put(bufPtr)
	}()

	var stackRow [maxRowBuf]int32
	var rowBuf []int32
	if width <= maxRowBuf {
		rowBuf = stackRow[:]
	} else {
		rowBuf = make([]int32, width)
	}

	for r := range height {
		rowStart := r * stride
		cnt := extractRowColsAVX2(&input[rowStart], width, &rowBuf[0])
		if cnt < 0 {
			cnt = 0
			for c := range width {
				if input[rowStart+c] == '#' {
					rowBuf[cnt] = int32(c)
					cnt++
				}
			}
		}
		hi := uint64(r) << 32
		for _, c := range rowBuf[:cnt] {
			trees = append(trees, hi|uint64(uint32(c)))
		}
	}

	n := len(trees)
	if n < 4 {
		return 0, nil
	}

	runRange := func(start, step int) int64 {
		res := part2RangeAsm(&input[0], stride, height, &trees[0], n, start, step)
		if res >= 0 {
			return res
		}
		return part2RangeFallback(input, stride, height, trees, n, start, step)
	}

	workers := runtime.GOMAXPROCS(0)
	if n < 512 || workers <= 1 {
		return runRange(0, 1), nil
	}

	var partials [64]int64
	if workers > len(partials) {
		workers = len(partials)
	}
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(id int) {
			partials[id] = runRange(id, workers)
			wg.Done()
		}(w)
	}
	wg.Wait()

	var total int64
	for w := range workers {
		total += partials[w]
	}
	return total, nil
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

func part2RangeFallback(input []byte, stride, height int, trees []uint64, n, start, step int) int64 {
	var sub int64
	for i := start; i < n; i += step {
		p1 := trees[i]
		r1 := int(p1 >> 32)
		c1 := int(uint32(p1))
		maxR2 := min(height-1, r1+c1)
		for j := i + 1; j < n; j++ {
			p2 := trees[j]
			r2 := int(p2 >> 32)
			if r2 > maxR2 {
				break
			}
			c2 := int(uint32(p2))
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
