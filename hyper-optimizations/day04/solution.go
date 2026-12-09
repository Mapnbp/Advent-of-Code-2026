package day04

import (
	"errors"
	"fmt"
	"math/bits"
	"strconv"
)

const (
	// maxL1Flat fits comfortably inside a 32 KB L1d cache (e.g. Intel i5-9300H),
	// allowing Part 2 inputs up to 32 KB to run with 0 heap allocations.
	maxL1Flat = 32768

	// nttMod = 119 * 2^23 + 1 = 998244353, primitive root = 3.
	nttMod  uint64 = 998244353
	nttRoot uint64 = 3

	invalidColor = 0xFF
)

var colorLUT = [256]uint8{
	'?': 0,
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

// part1ShiftLUT maps each byte to its bit-shift offset inside the 64-bit SWAR
// register R8 (6 bytes for colors r,o,y,g,b,v; byte 7 = 56 as dummy slot for '?'),
// or sentinel values: 64 = '\n', 65 = '\r', 0xFF = invalid.
var part1ShiftLUT = [256]uint8{
	'r':  0,
	'o':  8,
	'y':  16,
	'g':  24,
	'b':  32,
	'v':  40,
	'?':  56,
	'\n': 64,
	'\r': 65,
}

func init() {
	for i := range colorLUT {
		switch byte(i) {
		case '?', 'r', 'o', 'y', 'g', 'b', 'v':
		default:
			colorLUT[i] = invalidColor
		}
	}
	for i := range part1ShiftLUT {
		switch byte(i) {
		case '?', 'r', 'o', 'y', 'g', 'b', 'v', '\n', '\r':
		default:
			part1ShiftLUT[i] = invalidColor
		}
	}
}

// Part1 computes the sum of minimum printer instructions across all damaged barcodes.
func Part1(input []byte) (string, error) {
	n, err := Part1Int64(input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(n, 10), nil
}

// Part2 strips all newlines/whitespace and computes the minimum printer instructions
// for the single concatenated barcode.
func Part2(input []byte) (string, error) {
	n, err := Part2Int64(input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(n, 10), nil
}

// Part1Int64 runs a single-pass register-only x86-64 assembly kernel with 0 heap
// allocations and 1 L1d cache line of stack state for lines <= 64 bytes, falling
// back to exact O(n log n) NTT if any line exceeds 64 bytes.
func Part1Int64(input []byte) (int64, error) {
	b := trimTrailingNewlines(input)
	if len(b) == 0 {
		return 0, errors.New("empty input")
	}

	if res := part1Asm(&b[0], len(b), &part1ShiftLUT[0]); res >= 0 {
		return res, nil
	}
	return part1Fallback(b)
}

// Part2Int64 strips whitespace into an L1-resident 32 KB stack buffer (0 heap
// allocations for inputs <= 32 KB) and runs an AVX2 32-byte parallel period
// filter + exact residue verification under a strict O(n) work budget.
// On adversarial inputs that exhaust the budget, it transparently falls back to
// exact O(n log n) NTT mod 998244353, guaranteeing O(n log n) worst-case time.
func Part2Int64(input []byte) (int64, error) {
	if len(input) == 0 {
		return 0, errors.New("empty input")
	}

	var flat []byte
	if len(input) <= maxL1Flat {
		var stackBuf [maxL1Flat]byte
		n := stripWhitespaceAsm(&input[0], len(input), &stackBuf[0])
		if n < 0 {
			return part2StripFallback(input)
		}
		if n == 0 {
			return 0, errors.New("empty input")
		}
		flat = stackBuf[:n]
	} else {
		buf := make([]byte, len(input))
		n := stripWhitespaceAsm(&input[0], len(input), &buf[0])
		if n < 0 {
			return part2StripFallback(input)
		}
		if n == 0 {
			return 0, errors.New("empty input")
		}
		flat = buf[:n]
	}

	return solveSingleBarcode(flat)
}

func solveSingleBarcode(flat []byte) (int64, error) {
	n := len(flat)
	if n <= 64 {
		p, err := minInstructionsBitmask(flat)
		return int64(p), err
	}

	// Budget of 16*n work units guarantees O(n) fast-path on realistic inputs
	// while bounding overhead before switching to O(n log n) NTT on adversarial inputs.
	budget := int64(n) * 16
	if res := part2AVX2(&flat[0], n, budget); res >= 1 {
		return res, nil
	}

	p, err := minInstructionsNTT(flat)
	return int64(p), err
}

func part2StripFallback(input []byte) (int64, error) {
	flat := make([]byte, 0, len(input))
	for _, c := range input {
		if c == '\n' || c == '\r' || c == ' ' || c == '\t' {
			continue
		}
		if colorLUT[c] == invalidColor {
			return 0, fmt.Errorf("invalid barcode character %q", c)
		}
		flat = append(flat, c)
	}
	if len(flat) == 0 {
		return 0, errors.New("empty input")
	}
	return solveSingleBarcode(flat)
}

func part1Fallback(b []byte) (int64, error) {
	var total int64
	for len(b) > 0 {
		idx := 0
		for idx < len(b) && b[idx] != '\n' {
			idx++
		}
		line := b[:idx]
		if idx < len(b) {
			b = b[idx+1:]
		} else {
			b = nil
		}
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		if len(line) == 0 {
			return 0, errors.New("empty barcode line")
		}
		var (
			p   int
			err error
		)
		if len(line) <= 64 {
			p, err = minInstructionsBitmask(line)
		} else {
			p, err = minInstructionsNTT(line)
		}
		if err != nil {
			return 0, err
		}
		total += int64(p)
	}
	return total, nil
}

func trimTrailingNewlines(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}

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

func minInstructionsNTT(barcode []byte) (int, error) {
	n := len(barcode)
	var firstCol uint8
	multiColor := false
	size := 1 << bits.Len(uint(2*n-2))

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
