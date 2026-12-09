//go:build amd64

package day04

//go:noescape
func part1Asm(input *byte, inputLen int, lut *uint8) int64

//go:noescape
func stripWhitespaceAsm(src *byte, srcLen int, dst *byte) int

//go:noescape
func part2AVX2(flat *byte, n int, budget int64) int64
