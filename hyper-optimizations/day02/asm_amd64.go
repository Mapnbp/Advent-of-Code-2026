//go:build amd64

package day02

//go:noescape
func part1Asm(buf *byte, n int, table *int8) (int64, int)

//go:noescape
func countColorsAVX2(buf *byte, n int, counts *[6]int) int
