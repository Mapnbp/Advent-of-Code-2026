//go:build amd64

package day03

//go:noescape
func extractRowColsAVX2(row *byte, width int, out *int32) int

//go:noescape
func countLightRowAsm(input *byte, r1 int, row1 *int32, rowLen int, height int, stride int) int64

//go:noescape
func packRowBitsAVX2(row *byte, width int, bitsOut *uint64) int

//go:noescape
func part2BitmaskAsm(gridBits *uint64, input *byte, stride int, height int, width int) int64
