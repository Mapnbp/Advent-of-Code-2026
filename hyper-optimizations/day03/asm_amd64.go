//go:build amd64

package day03

//go:noescape
func extractRowColsAVX2(row *byte, width int, out *int32) int

//go:noescape
func countLightRowAsm(input *byte, r1 int, row1 *int32, rowLen int, height int, stride int) int64

//go:noescape
func part2RangeAsm(input *byte, stride int, height int, trees *uint64, n int, start int, step int) int64
