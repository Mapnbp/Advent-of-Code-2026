package day04

import (
	"errors"
	"fmt"
	"math/bits"
	"strconv"

	"github.com/Mapnbp/Advent-of-Code-2026/pkg/aoc"
)

func init() {
	aoc.Register(4, Solver{})
}

// Solver implements the Advent of Code 2026 Day 4 solution.
type Solver struct{}

// colorLUT maps valid barcode characters to compact 1-based color IDs (1..6),
// '?' to 0, and any unrecognized byte to invalidColor.
const invalidColor = 0xFF

var colorLUT = [256]uint8{
	'?': 0,
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func init() {
	for i := range colorLUT {
		switch byte(i) {
		case '?', 'r', 'o', 'y', 'g', 'b', 'v':
		default:
			colorLUT[i] = invalidColor
		}
	}
}

// Part1 computes the sum of the minimum number of printer instructions
// needed to reproduce each damaged barcode.
func (Solver) Part1(input []byte) (string, error) {
	b := aoc.TrimTrailingNewlines(input)
	if len(b) == 0 {
		return "", errors.New("empty input")
	}

	var total int64
	err := aoc.ForEachLine(b, func(line []byte) error {
		if len(line) == 0 {
			return errors.New("empty barcode line")
		}
		p, err := minInstructions(line)
		if err != nil {
			return err
		}
		total += int64(p)
		return nil
	})
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(total, 10), nil
}

// Part2 concatenates the entire input by stripping all whitespace/newlines into a
// single giant barcode and computes the minimum number of printer instructions.
func (Solver) Part2(input []byte) (string, error) {
	flat := make([]byte, 0, len(input))
	for _, c := range input {
		if c == '\n' || c == '\r' || c == ' ' || c == '\t' {
			continue
		}
		flat = append(flat, c)
	}
	if len(flat) == 0 {
		return "", errors.New("empty input")
	}

	p, err := minInstructions(flat)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(p), nil
}

// minInstructions returns the shortest repeating instruction length p (1 <= p <= len(barcode))
// that reproduces barcode while matching all known (non-'?') colors.
//
// Strategy:
//   - For n <= 64: zero-allocation uint64 bitmask folding per color.
//   - For n > 64: exact O(n log n) Clifford-Clifford convolution via NTT mod 998244353
//     followed by a harmonic sieve over forbidden conflict distances.
func minInstructions(barcode []byte) (int, error) {
	if len(barcode) <= 64 {
		return minInstructionsBitmask(barcode)
	}
	return minInstructionsNTT(barcode)
}

// minInstructionsBitmask solves barcodes of length n <= 64 with zero heap allocations
// using 64-bit bitmasks and log2(n/p) shift-folding per active color.
func minInstructionsBitmask(barcode []byte) (int, error) {
	n := len(barcode)
	var masks [6]uint64
	for i, c := range barcode {
		col := colorLUT[c]
		if col == 0 {
			continue
		}
		if col == invalidColor {
			return 0, fmt.Errorf("invalid barcode character %q", c)
		}
		masks[col-1] |= uint64(1) << uint(i)
	}

	// Compact active color masks. If 0 or 1 distinct color appears, period 1 always suffices.
	var active [6]uint64
	numColors := 0
	for _, m := range masks {
		if m != 0 {
			active[numColors] = m
			numColors++
		}
	}
	if numColors <= 1 {
		return 1, nil
	}

	// Period 1 is impossible since numColors >= 2; test p = 2..n-1.
	for p := 2; p < n; p++ {
		pMask := (uint64(1) << uint(p)) - 1
		var used uint64
		valid := true
		for c := range numColors {
			m := active[c]
			for shift := p; shift < n; shift <<= 1 {
				m |= m >> uint(shift)
			}
			m &= pMask
			if used&m != 0 {
				valid = false
				break
			}
			used |= m
		}
		if valid {
			return p, nil
		}
	}
	return n, nil
}

// NTT parameters: P = 119 * 2^23 + 1 = 998244353, primitive root G = 3.
// Since color values are in 1..6, (v_i - v_j)^2 <= 25, so the conflict sum C(d) <= 25*n < P
// for every n supported by 2^23-point NTT (up to 4,194,304), making NTT 100% exact.
const (
	nttMod  uint64 = 998244353
	nttRoot uint64 = 3
)

// minInstructionsNTT solves barcodes of arbitrary length in O(n log n) time using
// exact Number Theoretic Transform (Clifford-Clifford wildcard matching) and a harmonic sieve.
func minInstructionsNTT(barcode []byte) (int, error) {
	n := len(barcode)

	// Single pass to validate, encode, and fast-exit if <= 1 distinct color exists.
	var firstCol uint8
	multiColor := false
	size := 1 << bits.Len(uint(2*n-2))

	// Single contiguous allocation for all four NTT buffers plus the twiddle table.
	buf := make([]uint64, 4*size+(size>>1))
	f1 := buf[0:size]
	f2 := buf[size : 2*size]
	r0 := buf[2*size : 3*size]
	r1 := buf[3*size : 4*size]
	roots := buf[4*size:]

	for i, c := range barcode {
		col := colorLUT[c]
		if col == 0 {
			continue
		}
		if col == invalidColor {
			return 0, fmt.Errorf("invalid barcode character %q", c)
		}
		if firstCol == 0 {
			firstCol = col
		} else if col != firstCol {
			multiColor = true
		}
		v := uint64(col)
		rev := n - 1 - i
		f1[i] = v
		f2[i] = v * v
		r0[rev] = 1
		r1[rev] = v
	}

	if !multiColor {
		return 1, nil
	}

	// Compute convolutions:
	//   conv20 = f2 * r0  =>  conv20[n-1-d] + conv20[n-1+d] = sum w_i w_{i+d} (v_i^2 + v_{i+d}^2)
	//   conv11 = f1 * r1  =>  conv11[n-1-d]                 = sum w_i w_{i+d} (v_i * v_{i+d})
	// Conflict score at distance d:
	//   C(d) = conv20[n-1-d] + conv20[n-1+d] - 2 * conv11[n-1-d] = sum w_i w_{i+d} (v_i - v_{i+d})^2.
	// C(d) != 0 (mod P) iff there is at least one color mismatch at distance d.
	ntt(f2, roots, false)
	ntt(r0, roots, false)
	for i := range size {
		f2[i] = (f2[i] * r0[i]) % nttMod
	}
	ntt(f2, roots, true)

	ntt(f1, roots, false)
	ntt(r1, roots, false)
	for i := range size {
		f1[i] = (f1[i] * r1[i]) % nttMod
	}
	ntt(f1, roots, true)

	// Harmonic sieve: period p is valid iff no multiple d = k*p (< n) has a conflict.
	// C(d) == 0 (mod P) iff (f2[n-1-d] + f2[n-1+d]) == 2*f1[n-1-d] (mod P).
	for p := 2; p < n; p++ {
		valid := true
		for d := p; d < n; d += p {
			lhs := f2[n-1-d] + f2[n-1+d]
			if lhs >= nttMod {
				lhs -= nttMod
			}
			rhs := f1[n-1-d] << 1
			if rhs >= nttMod {
				rhs -= nttMod
			}
			if lhs != rhs {
				valid = false
				break
			}
		}
		if valid {
			return p, nil
		}
	}
	return n, nil
}

func ntt(a, roots []uint64, invert bool) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}

	for length := 2; length <= n; length <<= 1 {
		wlen := modPow(nttRoot, (nttMod-1)/uint64(length))
		if invert {
			wlen = modPow(wlen, nttMod-2)
		}
		half := length >> 1
		roots[0] = 1
		for j := 1; j < half; j++ {
			roots[j] = (roots[j-1] * wlen) % nttMod
		}
		for i := 0; i < n; i += length {
			for j := range half {
				u := a[i+j]
				v := (a[i+j+half] * roots[j]) % nttMod
				s := u + v
				if s >= nttMod {
					s -= nttMod
				}
				d := u + nttMod - v
				if d >= nttMod {
					d -= nttMod
				}
				a[i+j] = s
				a[i+j+half] = d
			}
		}
	}

	if invert {
		invN := modPow(uint64(n), nttMod-2)
		for i := range n {
			a[i] = (a[i] * invN) % nttMod
		}
	}
}

func modPow(base, exp uint64) uint64 {
	var res uint64 = 1
	base %= nttMod
	for exp > 0 {
		if exp&1 != 0 {
			res = (res * base) % nttMod
		}
		base = (base * base) % nttMod
		exp >>= 1
	}
	return res
}
