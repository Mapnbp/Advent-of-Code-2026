package day02

import (
	"bytes"
	"testing"
)

func TestDay02(t *testing.T) {
	tests := []struct {
		name    string
		part2   bool
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "part 1 obbvb example",
			input: "obbvb",
			want:  "16",
		},
		{
			name:  "part 1 roygbv example",
			input: "roygbv",
			want:  "11",
		},
		{
			name:  "part 1 vbgyor example",
			input: "vbgyor",
			want:  "30",
		},
		{
			name:  "part 1 vvvvvv example",
			input: "vvvvvv",
			want:  "35",
		},
		{
			name:  "part 1 trailing newline",
			input: "obbvb\r\n",
			want:  "16",
		},
		{
			name:    "part 1 invalid instruction",
			input:   "obx",
			wantErr: true,
		},
		{
			name:  "part 2 rybryb example",
			part2: true,
			input: "rybryb",
			want:  "32",
		},
		{
			name:  "part 2 vrvbvg example",
			part2: true,
			input: "vrvbvg",
			want:  "33",
		},
		{
			name:  "part 2 groovyyoyo example",
			part2: true,
			input: "groovyyoyo",
			want:  "55",
		},
		{
			name:  "part 2 roygbvroygbvroygbv example",
			part2: true,
			input: "roygbvroygbvroygbv",
			want:  "103",
		},
		{
			name:    "part 2 invalid instruction",
			part2:   true,
			input:   "ryb?",
			wantErr: true,
		},
	}

	solver := Solver{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fn := solver.Part1
			if tc.part2 {
				fn = solver.Part2
			}
			got, err := fn([]byte(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (answer %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	benchmarkSolve(b, Solver{}.Part1)
}

func BenchmarkPart2(b *testing.B) {
	benchmarkSolve(b, Solver{}.Part2)
}

func benchmarkSolve(b *testing.B, fn func([]byte) (string, error)) {
	input := bytes.Repeat([]byte("roygbvvbgyorobbvb"), 100)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := fn(input); err != nil {
			b.Fatal(err)
		}
	}
}
