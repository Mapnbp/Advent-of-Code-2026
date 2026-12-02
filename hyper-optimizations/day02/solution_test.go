package day02

import (
	"bytes"
	"testing"
)

func TestHyperDay02(t *testing.T) {
	longProgram := bytes.Repeat([]byte("roygbvvbgyorobbvb"), 100) // 1,700 bytes, exercises 32-byte AVX2 loop
	tests := []struct {
		name    string
		part2   bool
		input   []byte
		want    int64
		wantErr bool
	}{
		{name: "part 1 obbvb", input: []byte("obbvb"), want: 16},
		{name: "part 1 roygbv", input: []byte("roygbv"), want: 11},
		{name: "part 1 vbgyor", input: []byte("vbgyor"), want: 30},
		{name: "part 1 vvvvvv", input: []byte("vvvvvv"), want: 35},
		{name: "part 1 trailing newline", input: []byte("obbvb\r\n"), want: 16},
		{name: "part 1 mid whitespace fallback", input: []byte("ob bvb"), want: 16},
		{name: "part 1 avx2 multi-block", input: longProgram, want: 5404},
		{name: "part 1 avx2 invalid byte", input: append(bytes.Clone(longProgram), 'x'), wantErr: true},
		{name: "part 1 invalid instruction", input: []byte("obx"), wantErr: true},
		{name: "part 2 rybryb", part2: true, input: []byte("rybryb"), want: 32},
		{name: "part 2 vrvbvg", part2: true, input: []byte("vrvbvg"), want: 33},
		{name: "part 2 groovyyoyo", part2: true, input: []byte("groovyyoyo"), want: 55},
		{name: "part 2 roygbvroygbvroygbv", part2: true, input: []byte("roygbvroygbvroygbv"), want: 103},
		{name: "part 2 avx2 multi-block", part2: true, input: longProgram, want: 10195},
		{name: "part 2 avx2 >255 chunks", part2: true, input: bytes.Repeat([]byte("roygbv"), 1500), want: 53995},
		{name: "part 2 avx2 invalid byte", part2: true, input: append(bytes.Clone(longProgram), 'x'), wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fn := Part1Int64
			if tc.part2 {
				fn = Part2Int64
			}
			got, err := fn(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (answer %d)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func BenchmarkHyperPart1(b *testing.B) {
	benchmarkStr(b, Part1)
}

func BenchmarkHyperPart2(b *testing.B) {
	benchmarkStr(b, Part2)
}

func BenchmarkHyperPart1Int64(b *testing.B) {
	benchmarkInt64(b, Part1Int64)
}

func BenchmarkHyperPart2Int64(b *testing.B) {
	benchmarkInt64(b, Part2Int64)
}

func benchmarkStr(b *testing.B, fn func([]byte) (string, error)) {
	input := bytes.Repeat([]byte("roygbvvbgyorobbvb"), 100)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := fn(input); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkInt64(b *testing.B, fn func([]byte) (int64, error)) {
	input := bytes.Repeat([]byte("roygbvvbgyorobbvb"), 100)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := fn(input); err != nil {
			b.Fatal(err)
		}
	}
}
