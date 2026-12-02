//go:build amd64

package day01

//go:noescape
func parseAndCountAsm(buf *byte, n int, counts *[smallIDLimit]int, unique *int, maxID *int) int
